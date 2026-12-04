package httpx

import (
	"errors"
	"reflect"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
)

var validate = func() *validator.Validate {
	v := validator.New()
	// ให้ error ใช้ชื่อ field ตาม json tag (email) ไม่ใช่ชื่อ struct (Email)
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
	if err := v.RegisterValidation("maxbytes", func(fl validator.FieldLevel) bool {
		n, err := strconv.Atoi(fl.Param())
		return err == nil && len(fl.Field().String()) <= n
	}); err != nil {
		panic(err)
	}
	return v
}()

type ValidationError struct {
	Fields map[string]any
}

func (e *ValidationError) Error() string { return "validation failed" }

type Normalizer interface{ Normalize() }

// BindAndValidate parse body แล้ว validate ในที่เดียว
func BindAndValidate[T any](c *fiber.Ctx) (T, error) {
	var req T
	if err := c.BodyParser(&req); err != nil {
		return req, fiber.NewError(fiber.StatusBadRequest, "invalid request body")
	}
	if n, ok := any(&req).(Normalizer); ok {
		n.Normalize()
	}
	if err := validate.Struct(req); err != nil {
		if ve, ok := errors.AsType[validator.ValidationErrors](err); ok {
			fields := make(map[string]any, len(ve))
			for _, fe := range ve {
				fields[fe.Field()] = messageFor(fe)
			}
			return req, &ValidationError{Fields: fields}
		}
		return req, err
	}
	return req, nil
}

func messageFor(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "is required"
	case "email":
		return "must be a valid email"
	case "min":
		return "must be at least " + fe.Param() + " characters"
	case "max":
		return "must be at most " + fe.Param() + " characters"
	case "maxbytes":
		return "must be at most " + fe.Param() + " bytes"
	default:
		return "is invalid"
	}
}
