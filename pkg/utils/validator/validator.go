// Package validator 提供网关全局请求校验器。
//
// gateway / admin-gateway 启动时通过 httpx.SetValidator(validator.New()) 注册，
// go-zero 在 httpx.Parse 中统一回调 Validate；校验失败返回 400 参数错误和中文提示。
package validator

import (
	"fmt"
	"net/http"
	"reflect"
	"regexp"
	"strings"

	"lucky/pkg/utils/errorx"

	"github.com/go-playground/locales/zh"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	zh_translations "github.com/go-playground/validator/v10/translations/zh"
)

var (
	// regStr 用户名/密码/昵称等允许的字符集：中文、字母、数字及 @_!&*
	regStr = "^[一-龥a-zA-Z0-9@_!&*]+$"

	// 字段友好名称映射：错误提示里展示中文名，不在映射内的字段回退到 Go 字段名。
	fieldFriendlyNames = map[string]string{
		"RequestId":     "请求ID",
		"UserId":        "用户ID",
		"PoolId":        "赏池ID",
		"BoxId":         "宝箱ID",
		"ConfigId":      "配置ID",
		"SessionId":     "会话ID",
		"RoundNo":       "回合号",
		"PatternId":     "图案ID",
		"CardA":         "卡牌A",
		"CardB":         "卡牌B",
		"Count":         "数量",
		"AmountFen":     "金额（分）",
		"PaymentMethod": "支付方式",
		"EngineSeed":    "开奖种子",
		"Page":          "页码",
		"PageSize":      "每页数量",
		"Username":      "用户名",
		"Password":      "密码",
		"Nickname":      "昵称",
		"Phone":         "手机号",
		"Code":          "验证码",
		"Status":        "状态",
		"Keyword":       "关键词",
	}
)

type ParamValidator struct {
	validator *validator.Validate
	trans     ut.Translator
	active    bool
}

var defaultValidators = map[string]validator.Func{
	"name":           regexpValidator(regStr),
	"passwordFormat": passwordFormat,
	"deField":        stringEqual,
}

func New() *ParamValidator {
	pv := &ParamValidator{
		validator: validator.New(),
		active:    true,
	}

	zhLocale := zh.New()
	uni := ut.New(zhLocale, zhLocale)
	trans, _ := uni.GetTranslator("zh")
	pv.trans = trans

	if err := zh_translations.RegisterDefaultTranslations(pv.validator, trans); err != nil {
		panic(fmt.Sprintf("注册默认翻译失败: %v", err))
	}
	if err := registerCustomTranslations(pv.validator, trans); err != nil {
		panic(fmt.Sprintf("注册自定义翻译失败: %v", err))
	}
	for tag, fn := range defaultValidators {
		if err := pv.validator.RegisterValidation(tag, fn); err != nil {
			panic(fmt.Sprintf("注册验证器 %s 失败: %v", tag, err))
		}
	}
	pv.validator.RegisterTagNameFunc(func(fld reflect.StructField) string {
		if friendlyName, exists := fieldFriendlyNames[fld.Name]; exists {
			return friendlyName
		}
		return fld.Name
	})

	return pv
}

func registerCustomTranslations(v *validator.Validate, trans ut.Translator) error {
	translations := map[string]string{
		"min":            "{0}长度不能少于{1}",
		"max":            "{0}长度不能超过{1}",
		"required":       "{0}不能为空",
		"email":          "{0}格式不正确",
		"numeric":        "{0}必须是数字",
		"oneof":          "{0}必须是以下值之一: {1}",
		"gte":            "{0}必须大于或等于{1}",
		"lte":            "{0}必须小于或等于{1}",
		"gt":             "{0}必须大于{1}",
		"lt":             "{0}必须小于{1}",
		"len":            "{0}长度必须为{1}",
		"hexadecimal":    "{0}必须是十六进制字符串",
		"name":           "{0}格式不正确，只能包含中文、字母、数字和特殊字符",
		"deField":        "两次密码必须相同",
		"passwordFormat": "{0}格式不正确，只能包含中文、字母、数字和特殊字符",
	}

	for tag, message := range translations {
		if err := v.RegisterTranslation(tag, trans,
			func(ut ut.Translator) error {
				return ut.Add(tag, message, true)
			},
			func(ut ut.Translator, fe validator.FieldError) string {
				t, _ := ut.T(tag, getFieldFriendlyName(fe.StructField()), fe.Param())
				return t
			},
		); err != nil {
			return err
		}
	}
	return nil
}

func getFieldFriendlyName(field string) string {
	parts := strings.Split(field, ".")
	fieldName := parts[len(parts)-1]
	if friendlyName, exists := fieldFriendlyNames[fieldName]; exists {
		return friendlyName
	}
	return fieldName
}

// Validate 校验结构体并返回第一条中文错误（实现 httpx.Validator 接口）。
func (pv *ParamValidator) Validate(_ *http.Request, val any) error {
	if !pv.active {
		return nil
	}
	err := pv.validator.Struct(val)
	if err == nil {
		return nil
	}
	if validationErrors, ok := err.(validator.ValidationErrors); ok && len(validationErrors) > 0 {
		return errorx.NewCodeError(errorx.CodeParamError, validationErrors[0].Translate(pv.trans))
	}
	return errorx.NewCodeError(errorx.CodeParamError, fmt.Sprintf("参数验证失败: %v", err))
}

// ValidateAll 校验并返回所有错误（字段友好名 → 中文提示）。
func (pv *ParamValidator) ValidateAll(val any) map[string]string {
	result := make(map[string]string)
	if !pv.active {
		return result
	}
	err := pv.validator.Struct(val)
	if err == nil {
		return result
	}
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, ve := range validationErrors {
			result[getFieldFriendlyName(ve.StructField())] = ve.Translate(pv.trans)
		}
	}
	return result
}

// SetActive 设置验证器是否启用。
func (pv *ParamValidator) SetActive(active bool) {
	pv.active = active
}

// AddCustomValidator 注册自定义验证器。
func (pv *ParamValidator) AddCustomValidator(tag string, fn validator.Func) error {
	return pv.validator.RegisterValidation(tag, fn)
}

// AddFieldFriendlyName 注册字段友好名称。
func (pv *ParamValidator) AddFieldFriendlyName(field, friendlyName string) {
	fieldFriendlyNames[field] = friendlyName
}

func regexpValidator(pattern string) validator.Func {
	reg := regexp.MustCompile(pattern)
	return func(fl validator.FieldLevel) bool {
		return reg.MatchString(fl.Field().String())
	}
}
