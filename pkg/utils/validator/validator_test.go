package validator

import (
	"errors"
	"testing"

	"lucky/pkg/utils/errorx"
)

type testBuyReq struct {
	PaymentMethod string `validate:"required,oneof=WALLET ALIPAY WECHAT BANK_CARD"`
	Count         int    `validate:"required,gte=1,lte=100"`
	EngineSeed    string `validate:"required,len=64"`
}

func TestValidatePaymentMethod(t *testing.T) {
	pv := New()
	err := pv.Validate(nil, &testBuyReq{PaymentMethod: "UNKNOWN", Count: 1, EngineSeed: "a"})
	if err == nil {
		t.Fatal("expected validation error")
	}
	var ce *errorx.CodeError
	if !errors.As(err, &ce) || ce.Code != errorx.CodeParamError {
		t.Fatalf("expected CodeParamError, got %#v", err)
	}
	if ce.Msg == "" {
		t.Fatal("expected non-empty Chinese message")
	}
}

func TestValidateSuccess(t *testing.T) {
	pv := New()
	err := pv.Validate(nil, &testBuyReq{
		PaymentMethod: "WALLET",
		Count:         1,
		EngineSeed:    "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
	})
	if err != nil {
		t.Fatalf("unexpected validation error: %v", err)
	}
}

func TestValidateAll(t *testing.T) {
	pv := New()
	errs := pv.ValidateAll(&testBuyReq{})
	if len(errs) == 0 {
		t.Fatal("expected validation errors")
	}
}
