package logic

import (
	"context"
	"strings"
	"testing"
	"time"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestWeChatMockHelpers(t *testing.T) {
	svcCtx := &svc.ServiceContext{WeChat: svc.WeChatConfig{Mock: true}}
	ctx := context.Background()
	open1, union1, session1, err := wechatExchangeCode(ctx, svcCtx,
		integration.WeChatOAuthScene_WECHAT_OAUTH_SCENE_MINI_PROGRAM, "code-1")
	if err != nil || open1 == "" || union1 != open1 || session1 == "" {
		t.Fatalf("mock exchange open=%q union=%q session=%q err=%v", open1, union1, session1, err)
	}
	open2, _, _, err := wechatExchangeCode(ctx, svcCtx,
		integration.WeChatOAuthScene_WECHAT_OAUTH_SCENE_MINI_PROGRAM, "code-1")
	if err != nil || open1 != open2 {
		t.Fatalf("mock exchange should be deterministic: %q != %q err=%v", open1, open2, err)
	}
	if _, _, _, err := wechatExchangeCode(ctx, svcCtx,
		integration.WeChatOAuthScene_WECHAT_OAUTH_SCENE_UNSPECIFIED, "code-1"); err == nil {
		t.Fatal("unspecified scene should fail")
	}
	token, err := wechatMiniAccessToken(ctx, svcCtx)
	if err != nil || token == "" {
		t.Fatalf("mock token=%q err=%v", token, err)
	}
	phone, country, err := wechatMiniPhoneNumber(ctx, svcCtx, "mock_phone:13800138000")
	if err != nil || phone != "13800138000" || country != "86" {
		t.Fatalf("mock phone=%q country=%q err=%v", phone, country, err)
	}
	img, err := wechatMiniQrCode(ctx, svcCtx, "scene-1", "", 0, false)
	if err != nil || len(img) < 8 || img[0] != 0x89 || img[1] != 'P' {
		t.Fatalf("mock qr invalid len=%d err=%v", len(img), err)
	}
	link, err := wechatMiniUrlLink(ctx, svcCtx, "pages/index/index", "a=1")
	if err != nil || !strings.HasPrefix(link, "https://wxaurl.cn/mock/") {
		t.Fatalf("mock urllink=%q err=%v", link, err)
	}
}

func TestValidateMetricIngestRequest(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Hour)
	valid := &integration.IngestProviderMetricsReq{
		RequestId: "req-1", IdempotencyKey: "key-1", ProviderCode: "tad",
		ExternalAccountId: "acct-1", TenantId: 1,
		Samples: []*integration.ProviderMetricSample{{
			ProviderMetricCode: "clicks", StandardMetric: integration.StandardMetric_STANDARD_METRIC_CLICKS,
			ExternalObjectId: "obj-1", BucketStart: timestamppb.New(now),
			BucketSeconds: 3600, DimensionKey: "all", Value: 5, SourceRevision: 1,
		}},
	}
	samples, err := validateMetricIngestRequest(valid)
	if err != nil || len(samples) != 1 || samples[0].currency != "" {
		t.Fatalf("valid metric rejected: samples=%+v err=%v", samples, err)
	}
	badCurrency := *valid
	badSample := *valid.Samples[0]
	badSample.Currency = "CNY"
	badCurrency.Samples = []*integration.ProviderMetricSample{&badSample}
	if _, err := validateMetricIngestRequest(&badCurrency); err == nil {
		t.Fatal("count metric with currency should be rejected")
	}
	badBucket := *valid
	badSample2 := *valid.Samples[0]
	badSample2.BucketSeconds = 60
	badBucket.Samples = []*integration.ProviderMetricSample{&badSample2}
	if _, err := validateMetricIngestRequest(&badBucket); err == nil {
		t.Fatal("unsupported bucket seconds should be rejected")
	}
}

func TestAlipaySignContent(t *testing.T) {
	content := alipaySignContent(map[string]string{
		"b": "2", "a": "1", "sign": "x", "empty": "",
	})
	if content != "a=1&b=2" {
		t.Fatalf("sign content=%q", content)
	}
	if _, err := alipayExchangeToken(context.Background(), svc.AlipayOAuthConfig{},
		&integration.GetAliPayOauthTokenReq{GrantType: integration.AliPayOAuthGrantType_ALIPAY_OAUTH_GRANT_TYPE_AUTHORIZATION_CODE, AuthCode: "x"}); err == nil {
		t.Fatal("unconfigured alipay oauth should fail")
	}
}
