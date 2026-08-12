// Package service нь бизнес логик, эрхийн шалгалт, аудит бичилтийг агуулна.
//
// Метод бүр HTTP handler-ын гарын үсэгтэй: `func (s *XService) Method(c fiber.Ctx) error`.
// `handler` давхарга зөвхөн route бүртгэнэ — логик энд (§3).
package service

import (
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"github.com/davaabat/time-attendance/backend/pkg/conf"
	"github.com/davaabat/time-attendance/backend/pkg/core/api"
	"github.com/davaabat/time-attendance/backend/pkg/core/auth"
	"github.com/davaabat/time-attendance/backend/pkg/core/pgsqlgorm"
	"github.com/davaabat/time-attendance/backend/pkg/core/redism"
	"github.com/davaabat/time-attendance/backend/pkg/core/util"
	"github.com/davaabat/time-attendance/backend/pkg/model"
)

// ServiceCore — service давхаргын хамаарлууд.
type ServiceCore struct {
	pgDb     *pgsqlgorm.GORMDB
	gjwt     *auth.GJWT
	redisCli *redism.RedisClient
	config   *conf.Configuration
	// storage *storage.Storage  // Үе 3 — MinIO
	// queue   *queue.Manager    // Үе 2 — recompute, timesheet-build
	// device  *device.Manager   // Үе 4 — ZKTeco / Hikvision
}

var core *ServiceCore

// Deps — үе шат бүрт шинэ хамаарал нэмэгдэнэ.
type Deps struct {
	PgDb   *pgsqlgorm.GORMDB
	Gjwt   *auth.GJWT
	Redis  *redism.RedisClient
	Config *conf.Configuration
}

// NewCore — bootstrap дээр нэг удаа дуудагдана (§3).
func NewCore(d Deps) {
	core = &ServiceCore{
		pgDb:     d.PgDb,
		gjwt:     d.Gjwt,
		redisCli: d.Redis,
		config:   d.Config,
	}
}

func Config() *conf.Configuration { return core.config }

// safe — service методын стандарт бүрхүүл: panic барьж 500 буцаана (§38).
func safe(c fiber.Ctx, op func() *util.ResponseWrapper) error {
	return api.Safe(c, op)
}

// dbError — DB алдааг нэгдсэн хэлбэрт оруулна.
// "Олдсонгүй" нь 404, бусад нь 500 + лог (SQL алдаа хэрэглэгчид харагдахгүй).
func dbError(err error, action string) *util.ResponseWrapper {
	var r *util.ResponseWrapper
	if model.IsNotFound(err) {
		return r.NotFound()
	}
	zap.L().Error("DB алдаа", zap.String("action", action), zap.Error(err))
	return r.ErrorWithCode(util.ErrDatabase)
}
