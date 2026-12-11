package worker

import (
	"context"
	"testing"

	"lucky/apps/gacha/internal/svc"
	marketingclient "lucky/apps/marketing/marketingClient"

	"google.golang.org/grpc"
)

type fakeMarketing struct {
	req *marketingclient.GrantPlayCouponReq
}

func (f *fakeMarketing) GrantPlayCoupon(_ context.Context, in *marketingclient.GrantPlayCouponReq,
	_ ...grpc.CallOption) (*marketingclient.GrantPlayCouponResp, error) {
	f.req = in
	return &marketingclient.GrantPlayCouponResp{CouponNo: "uc_test"}, nil
}

func TestGrantPlayCoupon(t *testing.T) {
	fake := &fakeMarketing{}
	svcCtx := &svc.ServiceContext{Marketing: fake}
	if err := grantPlayCoupon(svcCtx, 7, "gashapon:req:1", 42, "tpl-1"); err != nil {
		t.Fatalf("grant coupon: %v", err)
	}
	if fake.req == nil || fake.req.RequestId != "gashapon:req:1" ||
		fake.req.UserId != 42 || fake.req.TemplateNo != "tpl-1" {
		t.Fatalf("unexpected request: %+v", fake.req)
	}
}

func TestGrantPlayCouponRequiresTemplate(t *testing.T) {
	svcCtx := &svc.ServiceContext{Marketing: &fakeMarketing{}}
	if err := grantPlayCoupon(svcCtx, 1, "req", 1, ""); err == nil {
		t.Fatal("expected missing template error")
	}
}
