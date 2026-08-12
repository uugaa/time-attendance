package pgsqlgorm

import (
	"math"
	"regexp"
	"strings"
)

const (
	defaultPage     = 1
	defaultPageSize = 20
	maxPageSize     = 500 // экспортоос бусад тохиолдолд хангалттай (§41)
)

// sortPattern — "column asc" эсвэл "alias.column desc" хэлбэрийг зөвшөөрнө.
//
// ⚠ `Sort` нь ХЭРЭГЛЭГЧИЙН ОРОЛТ бөгөөд шууд `ORDER BY`-д ордог.
// Энэ загвар нь SQL тарилгаас хамгаалах цорын ганц шүүлтүүр.
var sortPattern = regexp.MustCompile(`^[a-z_][a-z0-9_]*(\.[a-z_][a-z0-9_]*)?( (asc|desc))?$`)

// Pagination — хуудаслалтын хүсэлт ба үр дүнг нэг бүтэцэд.
// T нь ихэвчлэн []*model.Xxx.
type Pagination[T any] struct {
	Page       int    `json:"page"`
	PageSize   int    `json:"page_size"`
	Sort       string `json:"sort,omitempty"`
	TotalRows  int64  `json:"total_rows"`
	TotalPages int    `json:"total_pages"`
	Items      T      `json:"items"`
}

// PaginationReq — жагсаалтын DTO дотор суулгах оролт.
type PaginationReq struct {
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	Sort     string `json:"sort" validate:"omitempty,max=100"`
}

// Normalize — хил хязгаараас гарсан утгыг засна.
func (p *Pagination[T]) Normalize() {
	if p.Page < 1 {
		p.Page = defaultPage
	}
	if p.PageSize < 1 {
		p.PageSize = defaultPageSize
	}
	if p.PageSize > maxPageSize {
		p.PageSize = maxPageSize
	}
}

func (p *Pagination[T]) GetPage() int {
	p.Normalize()
	return p.Page
}

func (p *Pagination[T]) GetLimit() int {
	p.Normalize()
	return p.PageSize
}

func (p *Pagination[T]) GetOffset() int {
	return (p.GetPage() - 1) * p.GetLimit()
}

// GetSort — АРИУТГАСАН ORDER BY мөр.
// Загварт нийцэхгүй утга ирвэл fallback-ыг ашиглана: эрэмбийн алдаанаас
// болж жагсаалт бүтнээрээ унах ёсгүй.
func (p *Pagination[T]) GetSort(fallback ...string) string {
	if clean := SanitizeSort(p.Sort); clean != "" {
		return clean
	}
	if len(fallback) > 0 && fallback[0] != "" {
		return fallback[0]
	}
	return "created_at desc"
}

// SanitizeSort — "a asc, b desc" мөрийг шалгаж цэвэрлэнэ.
// Аль нэг хэсэг загварт тохирохгүй бол БҮХЭЛД нь хаяна.
func SanitizeSort(sort string) string {
	sort = strings.TrimSpace(strings.ToLower(sort))
	if sort == "" {
		return ""
	}
	parts := strings.Split(sort, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.Join(strings.Fields(part), " ") // олон зайг нэг болгоно
		if part == "" {
			continue
		}
		if !sortPattern.MatchString(part) {
			return ""
		}
		out = append(out, part)
	}
	return strings.Join(out, ", ")
}

// Fill — query-ийн үр дүнг бөглөж нийт хуудсыг тооцно.
func (p *Pagination[T]) Fill(items T, total int64) *Pagination[T] {
	p.Normalize()
	p.Items = items
	p.TotalRows = total
	p.TotalPages = int(math.Ceil(float64(total) / float64(p.PageSize)))
	if p.TotalPages <= 0 {
		p.TotalPages = 1
	}
	return p
}
