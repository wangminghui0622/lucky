package ws

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/olahol/melody"
	"github.com/redis/go-redis/v9"
)

// Principal 是 WebSocket 握手时由 gateway 鉴权得到的主体。
// RequestID 必须由服务端根据订单归属校验后写入，不能信任客户端 query。
type Principal struct {
	UserID    int64
	RequestID string
}

// Config 是 Hub 的安全配置。
type Config struct {
	// AllowedOrigins 是浏览器 Origin 白名单。
	// 空表示只允许无 Origin 的非浏览器客户端；生产必须显式配置。
	AllowedOrigins []string
	// Authorize 在升级前执行：校验短时 WS ticket、订单归属、租户等。
	// 返回 error 时握手直接 401，不建立连接。
	Authorize func(r *http.Request) (Principal, error)
}

// Event 是后端推给客户端的结果事件。
// 只放通知字段，不放完整奖品/余额/手机号等敏感数据。
type Event struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"`
	RequestID string          `json:"requestId"`
	Status    string          `json:"status,omitempty"`
	Payload   json.RawMessage `json:"payload,omitempty"`
	Timestamp int64           `json:"ts"`
}

// Hub 封装 Melody + Redis pub/sub。
// 每个 gateway 副本一个 Hub；所有副本订阅同一频道，只推给本机持有的 session。
//
// 注意：Redis Pub/Sub 是 at-most-once、不持久化，仅用于低延迟通知。
// 抽奖结果必须先落 MySQL，客户端断线/重连必须按 requestId 查订单；
// 支付回调、发奖、退款等关键事件必须走 MySQL outbox，不能只依赖本 Hub。
type Hub struct {
	m       *melody.Melody
	rdb     *redis.Client
	channel string
	cfg     Config

	ctx    context.Context
	cancel context.CancelFunc
	pubsub *redis.PubSub
}

func NewHub(rdb *redis.Client, channel string, cfg Config) *Hub {
	ctx, cancel := context.WithCancel(context.Background())
	m := melody.New()
	m.Config.WriteWait = 10 * time.Second
	m.Config.PongWait = 60 * time.Second
	m.Config.PingPeriod = 54 * time.Second
	m.Config.MaxMessageSize = 4096
	m.Config.MessageBufferSize = 256

	m.Upgrader.CheckOrigin = func(r *http.Request) bool {
		origin := r.Header.Get("Origin")
		if origin == "" {
			// 非浏览器客户端（小程序/native）通常无 Origin，鉴权仍由 Authorize 负责。
			return true
		}
		for _, allowed := range cfg.AllowedOrigins {
			if allowed == "*" || allowed == origin {
				return true
			}
		}
		return false
	}

	h := &Hub{
		m:       m,
		rdb:     rdb,
		channel: channel,
		cfg:     cfg,
		ctx:     ctx,
		cancel:  cancel,
	}

	m.HandleConnect(func(s *melody.Session) {
		log.Printf("ws connected: remote=%s requestId=%v userId=%v",
			s.RemoteAddr(), mustGet(s, "requestId"), mustGet(s, "userId"))
	})
	m.HandleDisconnect(func(s *melody.Session) {
		log.Printf("ws disconnected: remote=%s requestId=%v", s.RemoteAddr(), mustGet(s, "requestId"))
	})
	m.HandleMessage(func(s *melody.Session, msg []byte) {
		// 客户端只能 ping；订阅关系在握手时由服务端绑定，禁止任意 subscribe。
		var cmd struct {
			Type string `json:"type"`
		}
		if err := json.Unmarshal(msg, &cmd); err != nil {
			return
		}
		if cmd.Type == "ping" {
			_ = s.Write([]byte(`{"type":"pong"}`))
		}
	})
	return h
}

// Start 订阅 Redis 频道。ctx 取消时退出。
func (h *Hub) Start() {
	h.pubsub = h.rdb.Subscribe(h.ctx, h.channel)
	ch := h.pubsub.Channel()
	go func() {
		for {
			select {
			case <-h.ctx.Done():
				return
			case msg, ok := <-ch:
				if !ok {
					return
				}
				h.deliver([]byte(msg.Payload))
			}
		}
	}()
}

// Handler 处理 /ws 升级。必须配置 Authorize；禁止信任 query 中的 userId/requestId。
func (h *Hub) Handler(w http.ResponseWriter, r *http.Request) {
	if h.cfg.Authorize == nil {
		http.Error(w, "ws authorize not configured", http.StatusServiceUnavailable)
		return
	}
	p, err := h.cfg.Authorize(r)
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if p.RequestID == "" {
		http.Error(w, "requestId required", http.StatusBadRequest)
		return
	}
	keys := map[string]any{
		"userId":    p.UserID,
		"requestId": p.RequestID,
	}
	if err := h.m.HandleRequestWithKeys(w, r, keys); err != nil {
		log.Printf("ws upgrade failed: %v", err)
	}
}

// Push 把事件发到 Redis，所有 gateway 副本都会收到。
// RequestID 必填；空 RequestID 会被拒绝，避免全局广播泄露。
func (h *Hub) Push(ctx context.Context, ev Event) error {
	if ev.RequestID == "" {
		return errEmptyRequestID
	}
	if ev.ID == "" {
		return errEmptyEventID
	}
	if ev.Timestamp == 0 {
		ev.Timestamp = time.Now().UnixMilli()
	}
	b, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	return h.rdb.Publish(ctx, h.channel, b).Err()
}

func (h *Hub) deliver(raw []byte) {
	var ev Event
	if err := json.Unmarshal(raw, &ev); err != nil {
		log.Printf("ws event decode failed: %v", err)
		return
	}
	if ev.RequestID == "" {
		log.Printf("ws event dropped: empty requestId")
		return
	}
	_ = h.m.BroadcastFilter(raw, func(s *melody.Session) bool {
		v, ok := s.Get("requestId")
		return ok && v == ev.RequestID
	})
}

func (h *Hub) Len() int {
	return h.m.Len()
}

func (h *Hub) Close() {
	h.cancel()
	if h.pubsub != nil {
		_ = h.pubsub.Close()
	}
	_ = h.m.Close()
}

func mustGet(s *melody.Session, key string) any {
	v, _ := s.Get(key)
	return v
}

var (
	errEmptyRequestID = wsError("ws event requestId required")
	errEmptyEventID   = wsError("ws event id required")
)

type wsError string

func (e wsError) Error() string { return string(e) }
