package gachaClient

import (
	infinitepb "lucky/apps/gacha/infinite"

	"github.com/zeromicro/go-zero/zrpc"
)

// GachaWithInfinite 在生成的 Gacha 客户端上增加无限赏服务的同连接调用。
type GachaWithInfinite interface {
	Gacha
	Infinite() infinitepb.InfiniteClient
}

type gachaWithInfinite struct {
	Gacha
	cli zrpc.Client
}

func NewGachaWithInfinite(cli zrpc.Client) GachaWithInfinite {
	return &gachaWithInfinite{
		Gacha: NewGacha(cli),
		cli:   cli,
	}
}

func (m *gachaWithInfinite) Infinite() infinitepb.InfiniteClient {
	return infinitepb.NewInfiniteClient(m.cli.Conn())
}
