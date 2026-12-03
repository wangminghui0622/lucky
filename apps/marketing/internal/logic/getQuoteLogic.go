package logic

import (
	"context"
	"errors"
	"strings"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type GetQuoteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetQuoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetQuoteLogic {
	return &GetQuoteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetQuoteLogic) GetQuote(in *marketing.GetQuoteReq) (*marketing.GetQuoteResp, error) {
	tenant, err := couponTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	token := strings.TrimSpace(in.QuoteToken)
	if token == "" {
		return nil, status.Error(codes.InvalidArgument, "quote_token is required")
	}
	q, err := loadQuote(l.ctx, l.svcCtx.DB, tenant, token, false)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "quote not found")
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return toGetQuoteResp(q), nil
}
