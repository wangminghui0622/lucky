package logic

import (
	"context"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"regexp"
	"strings"
	"time"

	"lucky/apps/integration/internal/svc"

	"github.com/redis/go-redis/v9"
)

var (
	errCaptchaInvalidPhone = errors.New("invalid phone number")
	errCaptchaBusy         = errors.New("captcha send too frequent")
	errCaptchaInvalid      = errors.New("invalid captcha")
	errCaptchaDisabled     = errors.New("sms provider not configured")
)

var captchaPhonePattern = regexp.MustCompile(`^1[3-9]\d{9}$`)

const captchaTTL = 15 * time.Minute

func normalizeCaptchaPhone(raw string) (string, error) {
	phone := strings.TrimSpace(raw)
	phone = strings.TrimPrefix(phone, "+86")
	phone = strings.TrimSpace(phone)
	if !captchaPhonePattern.MatchString(phone) {
		return "", errCaptchaInvalidPhone
	}
	return phone, nil
}

func captchaKey(tenant uint64, phone string) string {
	sum := md5.Sum([]byte(phone))
	return fmt.Sprintf("lucky:integration:sms:captcha:%d:%s", tenant, hex.EncodeToString(sum[:]))
}

func captchaFrequencyKey(tenant uint64, phone string) string {
	sum := md5.Sum([]byte(phone))
	return fmt.Sprintf("lucky:integration:sms:captcha:freq:%d:%s", tenant, hex.EncodeToString(sum[:]))
}

func randomCaptchaDigits() (string, error) {
	out := make([]byte, 6)
	for i := range out {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		out[i] = byte('0' + n.Int64())
	}
	return string(out), nil
}

func sendCaptcha(ctx context.Context, svcCtx *svc.ServiceContext, tenant uint64, rawPhone string) (time.Time, error) {
	if tenant == 0 {
		return time.Time{}, errCaptchaInvalidPhone
	}
	if svcCtx.Redis == nil {
		return time.Time{}, errCaptchaDisabled
	}
	phone, err := normalizeCaptchaPhone(rawPhone)
	if err != nil {
		return time.Time{}, err
	}
	freqKey := captchaFrequencyKey(tenant, phone)
	count, err := svcCtx.Redis.LLen(ctx, freqKey).Result()
	if err != nil {
		return time.Time{}, err
	}
	if count > 10 {
		return time.Time{}, errCaptchaBusy
	}
	if count > 0 {
		last, err := svcCtx.Redis.LIndex(ctx, freqKey, -1).Int64()
		if err != nil {
			return time.Time{}, err
		}
		if time.Now().Unix()-last < 60 {
			return time.Time{}, errCaptchaBusy
		}
	}
	code := svcCtx.CaptchaDevCode
	if len(code) != 6 {
		code, err = randomCaptchaDigits()
		if err != nil {
			return time.Time{}, err
		}
	}
	expiresAt := time.Now().UTC().Add(captchaTTL)
	if err := svcCtx.Redis.Set(ctx, captchaKey(tenant, phone), code, captchaTTL).Err(); err != nil {
		return time.Time{}, err
	}
	n, err := svcCtx.Redis.RPush(ctx, freqKey, time.Now().Unix()).Result()
	if err != nil {
		return time.Time{}, err
	}
	if n == 1 || n > 5 {
		_ = svcCtx.Redis.Expire(ctx, freqKey, 24*time.Hour).Err()
	}
	if !svcCtx.CaptchaDryRun {
		// Real SMS provider credentials are intentionally not required for local
		// verification; unsupported sends fail closed.
		return time.Time{}, errCaptchaDisabled
	}
	return expiresAt, nil
}

func checkCaptcha(ctx context.Context, svcCtx *svc.ServiceContext, tenant uint64, rawPhone, code string) error {
	if tenant == 0 || strings.TrimSpace(code) == "" || svcCtx.Redis == nil {
		return errCaptchaInvalid
	}
	phone, err := normalizeCaptchaPhone(rawPhone)
	if err != nil {
		return err
	}
	script := redis.NewScript(`
local v = redis.call("GET", KEYS[1])
if not v then return 0 end
if v ~= ARGV[1] then return 0 end
redis.call("DEL", KEYS[1])
return 1
`)
	res, err := script.Run(ctx, svcCtx.Redis, []string{captchaKey(tenant, phone)}, strings.TrimSpace(code)).Int64()
	if err != nil {
		return err
	}
	if res != 1 {
		return errCaptchaInvalid
	}
	return nil
}
