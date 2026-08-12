package api

import (
	"errors"
	"reflect"
	"runtime/debug"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"github.com/davaabat/time-attendance/backend/pkg/core/auth"
	"github.com/davaabat/time-attendance/backend/pkg/core/util"
)

// StructValidator нь Fiber-ийн `Bind()`-д залгагдана. Ингэснээр
// `c.Bind().JSON(&req)` нь задлах ба шалгах хоёрыг НЭГ ДОР хийнэ —
// шалгалт мартагдах боломжгүй болно (§51.8).
type StructValidator struct {
	engine *validator.Validate
}

func NewStructValidator() *StructValidator {
	return &StructValidator{engine: NewValidator()}
}

func (v *StructValidator) Engine() any { return v.engine }

func (v *StructValidator) Validate(out any) error { return v.engine.Struct(out) }

// NewValidator — талбарын нэрийг JSON-ийнхаар нь бүртгэсэн validator.
func NewValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	// Алдааны `field` нь JSON-ий нэрээр гарна — frontend талбарыг таньж чадна.
	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" || name == "" {
			return util.ToSnakeCase(fld.Name)
		}
		return name
	})
	return v
}

// Scan — POST body-г задалж, `validate` тагийн дагуу шалгана (§38).
// Алдаагүй бол nil буцаана.
//
//	if resp := api.Scan(c, &req); resp != nil { return resp }
func Scan(c fiber.Ctx, req any) *util.ResponseWrapper {
	return bindWith(c, req, c.Bind().JSON)
}

// ScanBody — content-type-аас хамааран задална (form, multipart, json).
func ScanBody(c fiber.Ctx, req any) *util.ResponseWrapper {
	return bindWith(c, req, c.Bind().Body)
}

// ScanQuery — GET/query параметрээс задална (файл татах зэрэгт).
func ScanQuery(c fiber.Ctx, req any) *util.ResponseWrapper {
	return bindWith(c, req, c.Bind().Query)
}

func bindWith(c fiber.Ctx, req any, bind func(any) error) *util.ResponseWrapper {
	var r *util.ResponseWrapper
	if err := bind(req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			return r.ValidationError(toValidationErrors(ve))
		}
		zap.L().Debug("хүсэлтийн бүтэц задлагдсангүй",
			zap.String("request_id", RequestID(c)),
			zap.Error(err))
		return r.BadRequestMessage(util.MSG_UNMARSHAL)
	}
	return nil
}

func toValidationErrors(ve validator.ValidationErrors) []*util.ValidationError {
	out := make([]*util.ValidationError, 0, len(ve))
	for _, fe := range ve {
		out = append(out, &util.ValidationError{
			Field: fe.Field(),
			Tag:   fe.Tag(),
			Param: fe.Param(),
		})
	}
	return out
}

// GetProfile — Locals-оос Claims. Нэвтрээгүй бол алдаа.
func GetProfile(c fiber.Ctx) (*auth.Claims, error) {
	claims := auth.ClaimsFrom(c)
	if claims == nil {
		return nil, errors.New("claims олдсонгүй")
	}
	return claims, nil
}

// ScanWithAcc — нэвтрэлт шалгаад body задлах богино хэлбэр.
func ScanWithAcc(c fiber.Ctx, req any) (*auth.Claims, *util.ResponseWrapper) {
	var r *util.ResponseWrapper
	claims, err := GetProfile(c)
	if err != nil {
		return nil, r.ErrorWithUnauthorized()
	}
	if resp := Scan(c, req); resp != nil {
		return nil, resp
	}
	return claims, nil
}

// Safe — service методын бүрхүүл: panic барьж 500 буцаана, сервер унахгүй (§38).
//
//	func (s *XService) Method(c fiber.Ctx) error {
//	    return api.Safe(c, func() *util.ResponseWrapper { ... })
//	}
func Safe(c fiber.Ctx, op func() *util.ResponseWrapper) (err error) {
	var result *util.ResponseWrapper
	defer func() { err = util.Resolve(c, nil, result) }()
	defer func() {
		if r := recover(); r != nil {
			zap.L().Error("service panic",
				zap.Any("recover", r),
				zap.String("path", c.Path()),
				zap.String("request_id", RequestID(c)),
				zap.ByteString("stack", debug.Stack()),
			)
			result = result.Error()
		}
	}()
	result = op()
	return nil
}
