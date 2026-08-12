package model

import (
	"github.com/google/uuid"

	"github.com/davaabat/time-attendance/backend/pkg/core/pgsqlgorm"
)

// Entity-г шууд request-д ашиглахгүй — тусдаа DTO + `validate` таг (§37).

// RequestList — жагсаалтын хүсэлтийн нийтлэг интерфэйс.
// Хүсэлт бүр өөрийн шүүлтүүрийг GORM нөхцөл болгож буцаана.
type RequestList interface {
	GetQueries() ([]string, []any)
}

// PageReq — хуудаслалтын оролт (жагсаалтын DTO дотор суулгана).
type PageReq = pgsqlgorm.PaginationReq

// Paginate — PageReq-ээс төрөлжсөн Pagination үүсгэнэ.
//
//	page := model.Paginate[model.Site](req.Page)
//	result, err := model.PageList(page, fields, values)
func Paginate[T any](p PageReq) pgsqlgorm.Pagination[[]*T] {
	page := pgsqlgorm.Pagination[[]*T]{
		Page:     p.Page,
		PageSize: p.PageSize,
		Sort:     p.Sort,
	}
	page.Normalize()
	return page
}

// IDReq — ганц UUID шаардах хүсэлт (get, delete).
type IDReq struct {
	ID uuid.UUID `json:"id" validate:"required"`
}

// CodeReq — код түлхүүртэй лавлах бичлэгийн хүсэлт.
type CodeReq struct {
	Code string `json:"code" validate:"required,max=64"`
}

// IDsReq — бөөнөөр үйлдэл хийх хүсэлт (bulk approve г.м).
type IDsReq struct {
	IDs []uuid.UUID `json:"ids" validate:"required,min=1,max=500,dive,required"`
}

// DateRangeReq — тайлан, жагсаалтын нийтлэг огнооны интервал.
type DateRangeReq struct {
	FromDate string `json:"from_date" validate:"omitempty,datetime=2006-01-02"`
	ToDate   string `json:"to_date" validate:"omitempty,datetime=2006-01-02"`
}
