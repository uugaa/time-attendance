package util

import "github.com/gofiber/fiber/v3"

// ErrorCode — алдааны каталогийн нэг бичлэг.
//
// Алдаа бүрт тусдаа struct үүсгэхийн оронд ӨГӨГДӨЛ болгосон:
// нэг мөр = нэг алдаа, HTTP статус нь алдааны хамт явна. Ингэснээр
// handler дотор статус сонгох шаардлагагүй, frontend `err_code`-оор ялгана.
type ErrorCode struct {
	Key        string // тогтмол түлхүүр — frontend үүгээр ялгана
	HTTPStatus int
	Message    string // хэрэглэгчид харагдах монгол текст
}

// Error нь `error` интерфэйсийг хангана — `%w`-ээр боож болно.
func (e ErrorCode) Error() string { return e.Message }

// Code нь тогтмол түлхүүрийг буцаана.
func (e ErrorCode) Code() string { return e.Key }

// Алдааны каталог. Шинэ алдаа нэмэхдээ ЗӨВХӨН энд бүртгэнэ —
// service дотор шууд мөр бичихгүй.
var (
	// 400 — оролт
	ErrBadRequest    = ErrorCode{"BAD_REQUEST", fiber.StatusBadRequest, MSG_BAD_REQUEST}
	ErrUnmarshal     = ErrorCode{"UNMARSHAL", fiber.StatusBadRequest, MSG_UNMARSHAL}
	ErrInvalidUUID   = ErrorCode{"INVALID_UUID", fiber.StatusBadRequest, "танигч буруу форматтай байна"}
	ErrInvalidDate   = ErrorCode{"INVALID_DATE", fiber.StatusBadRequest, "огнооны формат буруу байна (YYYY-MM-DD)"}
	ErrDateRange     = ErrorCode{"DATE_RANGE", fiber.StatusBadRequest, "эхлэх огноо дуусах огнооноос хойш байна"}
	ErrWeakPassword  = ErrorCode{"WEAK_PASSWORD", fiber.StatusBadRequest, "нууц үг хэт энгийн байна (8-аас доошгүй тэмдэгт, үсэг ба тоо)"}
	ErrSamePassword  = ErrorCode{"SAME_PASSWORD", fiber.StatusBadRequest, "шинэ нууц үг хуучинтайгаа ижил байна"}
	ErrWrongPassword = ErrorCode{"WRONG_PASSWORD", fiber.StatusBadRequest, "одоогийн нууц үг буруу байна"}
	ErrDuplicate     = ErrorCode{"DUPLICATE", fiber.StatusBadRequest, "ижил утгатай бичлэг аль хэдийн байна"}
	ErrOverlapPeriod = ErrorCode{"OVERLAP_PERIOD", fiber.StatusBadRequest, "хугацаа давхцаж байна"}
	ErrRelationInUse = ErrorCode{"RELATION_IN_USE", fiber.StatusBadRequest, "энэ бичлэгийг өөр газар ашиглаж байгаа тул устгах боломжгүй"}

	// 401 — нэвтрэлт
	ErrUnauthorized    = ErrorCode{"UNAUTHORIZED", fiber.StatusUnauthorized, MSG_UNAUTHORIZED}
	ErrInvalidLogin    = ErrorCode{"INVALID_LOGIN", fiber.StatusUnauthorized, "нэвтрэх нэр эсвэл нууц үг буруу байна"}
	ErrTokenExpired    = ErrorCode{"TOKEN_EXPIRED", fiber.StatusUnauthorized, "нэвтрэх хугацаа дууссан байна, дахин нэвтэрнэ үү"}
	ErrTokenInvalid    = ErrorCode{"TOKEN_INVALID", fiber.StatusUnauthorized, "токен хүчингүй байна"}
	ErrAccountDisabled = ErrorCode{"ACCOUNT_DISABLED", fiber.StatusUnauthorized, "таны бүртгэл идэвхгүй байна"}

	// 403 — эрх
	ErrForbidden      = ErrorCode{"FORBIDDEN", fiber.StatusForbidden, MSG_FORBIDDEN}
	ErrSiteScope      = ErrorCode{"SITE_SCOPE", fiber.StatusForbidden, "энэ объектын өгөгдөлд хандах эрх байхгүй байна"}
	ErrEmployeeScope  = ErrorCode{"EMPLOYEE_SCOPE", fiber.StatusForbidden, "энэ ажилтны өгөгдөлд хандах эрх байхгүй байна"}
	ErrPeriodLocked   = ErrorCode{"PERIOD_LOCKED", fiber.StatusForbidden, "тайлант үе түгжигдсэн тул өөрчлөх боломжгүй"}
	ErrEventImmutable = ErrorCode{"EVENT_IMMUTABLE", fiber.StatusForbidden, "түүхий бүртгэл өөрчлөгдөхгүй — засварыг correction event-ээр нэмнэ"}
	ErrMustChangePass = ErrorCode{"MUST_CHANGE_PASSWORD", fiber.StatusForbidden, "нууц үгээ солино уу"}

	// 404
	ErrNotFound = ErrorCode{"NOT_FOUND", fiber.StatusNotFound, MSG_NOT_FOUND}

	// 429
	ErrTooManyAttempts = ErrorCode{"TOO_MANY_ATTEMPTS", fiber.StatusTooManyRequests, "хэт олон удаа оролдлоо, түр хүлээнэ үү"}

	// 500
	ErrInternal = ErrorCode{"INTERNAL", fiber.StatusInternalServerError, MSG_SERVER_ERROR}
	ErrDatabase = ErrorCode{"DATABASE", fiber.StatusInternalServerError, "өгөгдлийн сангийн алдаа"}
	ErrCache    = ErrorCode{"CACHE", fiber.StatusInternalServerError, "кэшийн алдаа"}
	ErrStorage  = ErrorCode{"STORAGE", fiber.StatusInternalServerError, "файлын сангийн алдаа"}
	ErrQueue    = ErrorCode{"QUEUE", fiber.StatusInternalServerError, "ажлын дараалалд алдаа гарлаа"}
)
