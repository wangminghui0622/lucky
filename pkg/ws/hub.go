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

// Event 是后端推给客户端的结果事件。
// RequestID 为空表示广播；否则只推给订阅了该 requestId 的 session。
type Event struct {
	Type      string          `json:"type"`
	RequestID string          `json:"requestId,omitempty"`
	Payload   json.RawMessage `json:"payload,omitempty"`
}

// Hub 封装 Melody + Redis pub/sub。
// 每个 gateway 副本一个 Hub；所有副本订阅同一频道，只推给本机持有的 session。
type Hub struct {
	m       *melody.Melody
	rdb     *redis.Client
	channel string

	ctx    context.Context
	cancel context.CancelFunc
	pubsub *redis.PubSub
}

func NewHub(rdb *redis.Client, channel string) *Hub {
	ctx, cancel := context.WithCancel(context.Background())
	m := melody.New()
	m.Config.WriteWait = 10 * time.Second
	m.Config.PongWait = 60 * time.Second
	m.Config.PingPeriod = 54 * time.Second
	m.Config.MaxMessageSize = 4096
	m.Config.MessageBufferSize = 256

	h := &Hub{
		m:       m,
		rdb:     rdb,
		channel: channel,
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
		var cmd struct {
			Type      string `json:"type"`
			RequestID string `json:"requestId"`
		}
		if err := json.Unmarshal(msg, &cmd); err != nil {
			return
		}
		switch cmd.Type {
		case "subscribe":
			if cmd.RequestID != "" {
				s.Set("requestId", cmd.RequestID)
				_ = s.Write([]byte(`{"type":"subscribed"}`))
			}
		case "ping":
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

// Handler 处理 /ws 升级。gateway 在调用前完成 JWT 校验。
func (h *Hub) Handler(w http.ResponseWriter, r *http.Request) {
	keys := map[string]any{}
	if v := r.URL.Query().Get("requestId"); v != "" {
		keys["requestId"] = v
	}
	if v := r.URL.Query().Get("userId"); v != "" {
		keys["userId"] = v
	}
	if err := h.m.HandleRequestWithKeys(w, r, keys); err != nil {
		log.Printf("ws upgrade failed: %v", err)
	}
}

// Push 把事件发到 Redis，所有 gateway 副本都会收到。
func (h *Hub) Push(ctx context.Context, ev Event) error {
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
		_ = h.m.Broadcast(raw)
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
