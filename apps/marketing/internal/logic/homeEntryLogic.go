package logic

import (
	"context"
	"strings"

	"lucky/apps/marketing/internal/store"
	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListHomeEntriesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListHomeEntriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListHomeEntriesLogic {
	return &ListHomeEntriesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func homeEntryToProto(row *store.HomeEntryRow) *marketing.HomeEntry {
	if row == nil {
		return nil
	}
	return &marketing.HomeEntry{
		Id: row.ID, Key: row.Key, Name: row.Name, Icon: row.Icon, IconUrl: row.IconURL,
		Background: row.Background, Action: row.Action, Path: row.Path, Sort: row.Sort,
		Visible: row.Visible != 0, CreatedAtUnixMillis: uint64(row.CreatedAt.UnixMilli()),
		UpdatedAtUnixMillis: uint64(row.UpdatedAt.UnixMilli()),
	}
}

func (l *ListHomeEntriesLogic) ListHomeEntries(in *marketing.ListHomeEntriesRequest) (*marketing.ListHomeEntriesReply, error) {
	tenant := int64(in.TenantId)
	if tenant <= 0 {
		tenant = currentTenant(l.ctx)
	}
	rows, err := l.svcCtx.Content.ListHomeEntries(l.ctx, uint64(tenant), in.VisibleOnly)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &marketing.ListHomeEntriesReply{Total: uint64(len(rows))}
	for i := range rows {
		reply.Items = append(reply.Items, homeEntryToProto(&rows[i]))
	}
	return reply, nil
}

type UpsertHomeEntriesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpsertHomeEntriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsertHomeEntriesLogic {
	return &UpsertHomeEntriesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpsertHomeEntriesLogic) UpsertHomeEntries(in *marketing.UpsertHomeEntriesRequest) (*marketing.ListHomeEntriesReply, error) {
	tenant := int64(in.TenantId)
	if tenant <= 0 {
		tenant = currentTenant(l.ctx)
	}
	if len(in.Items) == 0 || len(in.Items) > 20 {
		return nil, status.Error(codes.InvalidArgument, "home entries are required")
	}
	rows := make([]store.HomeEntryRow, 0, len(in.Items))
	seen := make(map[string]bool, len(in.Items))
	for _, item := range in.Items {
		if item == nil {
			return nil, status.Error(codes.InvalidArgument, "home entry is required")
		}
		key := strings.TrimSpace(item.Key)
		name := strings.TrimSpace(item.Name)
		if key == "" || len(key) > 64 || name == "" || len(name) > 64 || seen[key] {
			return nil, status.Error(codes.InvalidArgument, "invalid or duplicate home entry")
		}
		seen[key] = true
		rows = append(rows, store.HomeEntryRow{
			TenantID: tenant, Key: key, Name: name, Icon: strings.TrimSpace(item.Icon),
			IconURL: strings.TrimSpace(item.IconUrl), Background: strings.TrimSpace(item.Background),
			Action: strings.TrimSpace(item.Action), Path: strings.TrimSpace(item.Path),
			Sort: item.Sort, Visible: boolInt(item.Visible),
		})
	}
	saved, err := l.svcCtx.Content.UpsertHomeEntries(l.ctx, tenant, rows)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &marketing.ListHomeEntriesReply{Total: uint64(len(saved))}
	for i := range saved {
		reply.Items = append(reply.Items, homeEntryToProto(&saved[i]))
	}
	return reply, nil
}
