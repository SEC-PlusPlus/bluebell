package utils

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"    // 获取 gin 绑定的 validator 引擎
	"github.com/go-playground/locales/en"  // 英文语言包
	"github.com/go-playground/locales/zh"  // 中文语言包
	ut "github.com/go-playground/universal-translator" // 通用翻译器
	"github.com/go-playground/validator/v10"                                           // validator 校验库
	en_translations "github.com/go-playground/validator/v10/translations/en"           // validator 英文翻译
	zh_translations "github.com/go-playground/validator/v10/translations/zh"           // validator 中文翻译
)

// trans 全局翻译器实例，供外部获取校验错误的中/英文翻译
var Trans ut.Translator

// InitTrans 初始化 validator 的国际化翻译器。
// locale: "zh" 中文 / "en" 英文，传入不支持的语言则降级为英文。
func InitTrans(locale string) (err error) {
	// 获取 gin 内置的 validator 引擎
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {

		// RegisterTagNameFunc: 自定义 validator 获取字段名的方式，改为取 json tag
		v.RegisterTagNameFunc(func(fld reflect.StructField) string {
			name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
			if name == "-" {
				return ""
			}
			return name
		})


		// zh.New / en.New: 创建对应语言的 locale 格式化器，提供数字、日期等本地化格式
		zhT := zh.New()
		enT := en.New()

		// ut.New: 创建通用翻译器，第1个参数为默认兜底语言，后续为支持的语言列表
		uni := ut.New(enT, zhT, enT)

		var ok bool
		// uni.GetTranslator: 按 locale 获取对应语言的翻译器实例
		Trans, ok = uni.GetTranslator(locale)
		if !ok {
			return fmt.Errorf("uni.GetTranslator(%s) failed", locale)
		}

		switch locale {
		case "en":
			// RegisterDefaultTranslations: 将 validator 内置错误信息（如 "required"）注册为英文翻译
			err = en_translations.RegisterDefaultTranslations(v, Trans)
		case "zh":
			// 将 validator 内置错误信息注册为中文翻译
			err = zh_translations.RegisterDefaultTranslations(v, Trans)
		default:
			// 不匹配的语言降级为英文
			err = en_translations.RegisterDefaultTranslations(v, Trans)
		}
		return
	}
	return
}

// RemoveTopStruct 去除 validator 返回错误 map 的 key 中的结构体名前缀。
// Translate 返回的 key 格式为 "StructName.field"，
// 此函数去掉 "StructName." 部分，只保留字段名。
func RemoveTopStruct(fields map[string]string) map[string]string {
	res := make(map[string]string, len(fields))
	for key, val := range fields {
		if _, after, found := strings.Cut(key, "."); found {
			res[after] = val
		} else {
			res[key] = val
		}
	}
	return res
}
