// Package util нь домэйн мэдэхгүй туслах хэрэгслүүд: хариултын нэгдсэн хэлбэр,
// алдааны каталог, цагийн бүсийн функцүүд (§38, §44).
package util

import (
	"github.com/gofiber/fiber/v3"
)

const (
	MSG_SUCCESS      = "Амжилттай"
	MSG_BAD_REQUEST  = "хүсэлтийн бүтэц буруу байна"
	MSG_NOT_FOUND    = "мэдээлэл олдсонгүй"
	MSG_SERVER_ERROR = "системд алдаа гарлаа, дахин оролдоно уу"
	MSG_UNAUTHORIZED = "нэвтэрнэ үү"
	MSG_FORBIDDEN    = "энэ үйлдлийг хийх эрх байхгүй байна"
	MSG_UNMARSHAL    = "алдаатай хүсэлт"
	MSG_VALID_ERR    = "дутуу талбаруудаа бөглөнө үү"
)

type Status string

const (
	StatusSuccess Status = "success"
	StatusError   Status = "error"
	StatusWarning Status = "warning"
)

// ValidationError — оролтын шалгалтын нэг алдаа.
// `field` нь JSON-ий нэрээр гарна — frontend талбарыг таньж чадна.
type ValidationError struct {
	Field string `json:"field"`
	Tag   string `json:"tag"`
	Param string `json:"param"`
}

// ResponseWrapper — БҮХ endpoint-ийн цорын ганц гаралтын хэлбэр (§38).
//
//	{ "code": 200, "status": "success", "message": "Амжилттай", "result": {}, "valid_error": null }
//
// Метод бүр nil заагч дээр дуудагдана — `var result *ResponseWrapper` гэж
// зарлаад шууд `result.Success()` бичих загварыг дэмжинэ.
type ResponseWrapper struct {
	Code       int                `json:"code"`
	Status     Status             `json:"status"`
	Message    string             `json:"message"`
	Result     any                `json:"result"`
	ValidError []*ValidationError `json:"valid_error"`
	// ErrCode нь frontend-д алдааг ялгах тогтмол түлхүүр (жишээ нь PERIOD_LOCKED).
	// Мессеж орчуулагдаж болно, энэ түлхүүр өөрчлөгдөхгүй.
	ErrCode string `json:"err_code,omitempty"`
	Err     error  `json:"-"`
}

// Resolve — ResponseWrapper-ийг HTTP хариу болгон бичнэ.
// Handler дотор `c.JSON(...)` шууд дуудахгүй, зөвхөн энэ функцээр.
// nil хариу ирвэл амжилттай гэж үзнэ — сервер 0 статустай хариу буцаахгүй.
func Resolve(c fiber.Ctx, req any, result *ResponseWrapper) error {
	if result == nil {
		result = new(ResponseWrapper).Success()
	}
	if result.Code == 0 {
		result.Code = fiber.StatusOK
	}
	if result.Status == "" {
		result.Status = StatusSuccess
	}
	c.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	return c.Status(result.Code).JSON(result)
}

// ── Амжилт ───────────────────────────────────────────────────────────────

func (*ResponseWrapper) Success() *ResponseWrapper {
	return &ResponseWrapper{
		Code:    fiber.StatusOK,
		Status:  StatusSuccess,
		Message: MSG_SUCCESS,
		Result:  map[string]any{},
	}
}

func (*ResponseWrapper) SuccessWithParams(res any) *ResponseWrapper {
	return &ResponseWrapper{
		Code:    fiber.StatusOK,
		Status:  StatusSuccess,
		Message: MSG_SUCCESS,
		Result:  res,
	}
}

func (*ResponseWrapper) SuccessWithMessage(message string, res any) *ResponseWrapper {
	return &ResponseWrapper{
		Code:    fiber.StatusOK,
		Status:  StatusSuccess,
		Message: message,
		Result:  res,
	}
}

// ── Алдаа ────────────────────────────────────────────────────────────────

func (*ResponseWrapper) BadRequest(err error) *ResponseWrapper {
	return &ResponseWrapper{
		Code:    fiber.StatusBadRequest,
		Status:  StatusError,
		Message: MSG_BAD_REQUEST,
		Err:     err,
	}
}

func (*ResponseWrapper) BadRequestMessage(message string) *ResponseWrapper {
	return &ResponseWrapper{
		Code:    fiber.StatusBadRequest,
		Status:  StatusError,
		Message: message,
	}
}

func (*ResponseWrapper) NotFound() *ResponseWrapper {
	return &ResponseWrapper{
		Code:    fiber.StatusNotFound,
		Status:  StatusError,
		Message: MSG_NOT_FOUND,
	}
}

func (*ResponseWrapper) NotFoundWithMessage(message string) *ResponseWrapper {
	return &ResponseWrapper{
		Code:    fiber.StatusNotFound,
		Status:  StatusError,
		Message: message,
	}
}

func (*ResponseWrapper) Error() *ResponseWrapper {
	return &ResponseWrapper{
		Code:    fiber.StatusInternalServerError,
		Status:  StatusError,
		Message: MSG_SERVER_ERROR,
	}
}

func (*ResponseWrapper) ErrorWithMessage(message string) *ResponseWrapper {
	return &ResponseWrapper{
		Code:    fiber.StatusInternalServerError,
		Status:  StatusError,
		Message: message,
	}
}

func (*ResponseWrapper) ErrorWithUnauthorized() *ResponseWrapper {
	return &ResponseWrapper{
		Code:    fiber.StatusUnauthorized,
		Status:  StatusError,
		Message: MSG_UNAUTHORIZED,
		ErrCode: ErrUnauthorized.Key,
	}
}

func (*ResponseWrapper) ErrorWithForbidden() *ResponseWrapper {
	return &ResponseWrapper{
		Code:    fiber.StatusForbidden,
		Status:  StatusError,
		Message: MSG_FORBIDDEN,
		ErrCode: ErrForbidden.Key,
	}
}

// ErrorWithCode — каталогийн алдааг HTTP статустай нь буцаана.
//
//	return result.ErrorWithCode(util.ErrPeriodLocked)
func (*ResponseWrapper) ErrorWithCode(e ErrorCode) *ResponseWrapper {
	return &ResponseWrapper{
		Code:    e.HTTPStatus,
		Status:  StatusError,
		Message: e.Message,
		ErrCode: e.Key,
	}
}

// ErrorWithCodeDetail — каталогийн алдаанд нэмэлт тайлбар залгана.
func (r *ResponseWrapper) ErrorWithCodeDetail(e ErrorCode, detail string) *ResponseWrapper {
	resp := r.ErrorWithCode(e)
	if detail != "" {
		resp.Message = e.Message + ": " + detail
	}
	return resp
}

// ── Оролтын шалгалт ──────────────────────────────────────────────────────

func (*ResponseWrapper) ValidationError(errs []*ValidationError) *ResponseWrapper {
	return &ResponseWrapper{
		Code:       fiber.StatusBadRequest,
		Status:     StatusError,
		Message:    MSG_VALID_ERR,
		ValidError: errs,
	}
}

// InvalidField — ганц талбарын алдаа үүсгэх богино хэлбэр.
// `param` нь хэрэглэгчид харагдах тайлбар
// (жишээ нь "өмнөх ээлжийн эцсийн заалт 8412.0", §26).
func (r *ResponseWrapper) InvalidField(field, tag, param string) *ResponseWrapper {
	return r.ValidationError([]*ValidationError{{Field: field, Tag: tag, Param: param}})
}

// IsSuccess — хариу амжилттай эсэх.
func (r *ResponseWrapper) IsSuccess() bool {
	return r != nil && r.Status == StatusSuccess
}

// ResponseItems — жагсаалтыг нэг түлхүүрт багцлах туслах бүтэц.
type ResponseItems[T any] struct {
	Items T `json:"items"`
}
