// Package httpx — общие помощники HTTP-слоя: разбор тела запроса,
// перевод ошибок валидации на русский и единый формат ответа об ошибке.
package httpx

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/edumatch/backend/internal/apperr"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// Error отправляет клиенту понятную ошибку. Неизвестные ошибки логируются, а клиент
// получает нейтральное сообщение без внутренних подробностей.
func Error(c *gin.Context, err error) {
	if e, ok := apperr.As(err); ok {
		c.AbortWithStatusJSON(e.Status, e)
		return
	}
	log.Printf("внутренняя ошибка %s %s: %v", c.Request.Method, c.FullPath(), err)
	c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "внутренняя ошибка сервера, попробуйте позже", "code": "internal"})
}

// BindJSON разбирает тело запроса и проверяет его. При ошибке сам отвечает 400 и возвращает false.
func BindJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil {
		c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
			"error":  "проверьте введённые данные",
			"code":   "validation",
			"fields": validationMessages(err),
		})
		return false
	}
	return true
}

func validationMessages(err error) map[string]string {
	out := map[string]string{}
	var ve validator.ValidationErrors
	if !errors.As(err, &ve) {
		out["body"] = "некорректный JSON в теле запроса"
		return out
	}
	for _, fe := range ve {
		out[jsonName(fe)] = fieldMessage(fe)
	}
	return out
}

func jsonName(fe validator.FieldError) string {
	ns := fe.Namespace()
	if i := strings.Index(ns, "."); i >= 0 {
		return ns[i+1:]
	}
	return fe.Field()
}

// UseJSONFieldNames заставляет валидатор называть поля так же, как в JSON.
func UseJSONFieldNames() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(f reflect.StructField) string {
			name := strings.Split(f.Tag.Get("json"), ",")[0]
			if name == "" || name == "-" {
				return f.Name
			}
			return name
		})
	}
}

func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "обязательное поле"
	case "email":
		return "неверный формат email"
	case "url":
		return "должна быть ссылка, начинающаяся с http:// или https://"
	case "min":
		if fe.Kind().String() == "string" {
			return fmt.Sprintf("минимум %s символов", fe.Param())
		}
		return fmt.Sprintf("значение не меньше %s", fe.Param())
	case "max":
		if fe.Kind().String() == "string" {
			return fmt.Sprintf("максимум %s символов", fe.Param())
		}
		return fmt.Sprintf("значение не больше %s", fe.Param())
	case "oneof":
		return "допустимые значения: " + strings.ReplaceAll(fe.Param(), " ", ", ")
	case "datetime":
		return "дата в формате ГГГГ-ММ-ДД"
	case "uuid":
		return "неверный идентификатор"
	case "dive":
		return "неверный элемент списка"
	}
	return "некорректное значение"
}

func UserID(c *gin.Context) string { return c.GetString("user_id") }
func Role(c *gin.Context) string   { return c.GetString("role") }

// QueryInt читает целый query-параметр с ограничениями.
func QueryInt(c *gin.Context, key string, def, min, max int) int {
	v, err := strconv.Atoi(c.Query(key))
	if err != nil {
		return def
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}
