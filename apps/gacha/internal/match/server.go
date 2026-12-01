package match

import (
	matchpb "lucky/apps/gacha/match"
)

type Server struct {
	matchpb.UnimplementedMatchServer
}

func NewServer() *Server {
	return &Server{}
}
