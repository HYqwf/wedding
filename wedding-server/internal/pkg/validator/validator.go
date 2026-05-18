package validator

import (
	"regexp"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// mobileReg 手机号正则 (中国大陆)
var mobileReg = regexp.MustCompile(`^1[3-9]\d{9}$`)

// inviteCodeReg 邀请码正则 (4-16位字母数字)
var inviteCodeReg = regexp.MustCompile(`^[A-Za-z0-9]{4,16}$`)

// Setup 自定义验证器注册
func Setup() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		// 注册手机号验证
		_ = v.RegisterValidation("mobile", func(fl validator.FieldLevel) bool {
			return mobileReg.MatchString(fl.Field().String())
		})

		// 注册邀请码验证
		_ = v.RegisterValidation("invite_code", func(fl validator.FieldLevel) bool {
			return inviteCodeReg.MatchString(fl.Field().String())
		})

		// 注册枚举验证 (大小写不敏感)
		_ = v.RegisterValidation("oneof_case", func(fl validator.FieldLevel) bool {
			val := fl.Field().String()
			params := strings.Split(fl.Param(), " ")
			for _, p := range params {
				if strings.EqualFold(val, p) {
					return true
				}
			}
			return false
		})
	}
}

// GetErrorMsg 获取字段验证错误信息(中文)
func GetErrorMsg(err error) string {
	errs, ok := err.(validator.ValidationErrors)
	if !ok {
		return "参数格式不正确"
	}

	fieldName := ""
	if len(errs) > 0 {
		fieldName = errs[0].Field()
	}

	switch errs[0].Tag() {
	case "required":
		return fieldName + "不能为空"
	case "min":
		return fieldName + "长度不能少于" + errs[0].Param()
	case "max":
		return fieldName + "长度不能超过" + errs[0].Param()
	case "mobile":
		return "手机号格式不正确"
	case "email":
		return "邮箱格式不正确"
	case "oneof":
		return fieldName + "值不合法"
	default:
		return "参数格式不正确"
	}
}
