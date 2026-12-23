package logic

import (
	"testing"

	"lucky/apps/identity/identity"
)

func TestThirdPartyKindMappings(t *testing.T) {
	kind, err := thirdPartyKindFromProto(identity.ThirdPartyKind_THIRD_PARTY_KIND_WECHAT_MINI_PROGRAM)
	if err != nil || kind != 1 {
		t.Fatalf("mini kind=%d err=%v", kind, err)
	}
	kind, err = thirdPartyKindFromProto(identity.ThirdPartyKind_THIRD_PARTY_KIND_WECHAT_APP)
	if err != nil || kind != 2 {
		t.Fatalf("app kind=%d err=%v", kind, err)
	}
	if _, err := thirdPartyKindFromProto(identity.ThirdPartyKind_THIRD_PARTY_KIND_UNSPECIFIED); err == nil {
		t.Fatal("unspecified kind should fail")
	}
	miniKind, err := thirdPartyKindFromScene(identity.WeChatOAuthScene_WECHAT_OAUTH_SCENE_MINI_PROGRAM)
	if err != nil || miniKind != 1 {
		t.Fatalf("mini scene kind=%d err=%v", miniKind, err)
	}
	appKind, err := thirdPartyKindFromScene(identity.WeChatOAuthScene_WECHAT_OAUTH_SCENE_APP)
	if err != nil || appKind != 2 {
		t.Fatalf("app scene kind=%d err=%v", appKind, err)
	}
}
