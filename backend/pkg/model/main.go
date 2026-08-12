package model

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/davaabat/time-attendance/backend/pkg/conf"
	"github.com/davaabat/time-attendance/backend/pkg/core/filter"
	"github.com/davaabat/time-attendance/backend/pkg/core/pgsqlgorm"
	"github.com/davaabat/time-attendance/backend/pkg/core/redism"
	"github.com/davaabat/time-attendance/backend/pkg/core/util"
)

// ModelCore — `model` давхаргын глобал хамаарал (§3).
type ModelCore struct {
	pgDb     *pgsqlgorm.GORMDB
	redisCli *redism.RedisClient
	config   *conf.Configuration
}

var core *ModelCore

// NewCore — bootstrap дээр нэг удаа дуудагдана.
func NewCore(pgDb *pgsqlgorm.GORMDB, redis *redism.RedisClient, config *conf.Configuration) {
	core = &ModelCore{pgDb: pgDb, redisCli: redis, config: config}
}

// DB — нийлмэл query бичихэд. Энгийн CRUD-д доорх generic функцүүдийг
// ашиглана — тусдаа repository struct бичихгүй (§3).
func DB() *gorm.DB { return core.pgDb.DB }

// Pg — транзакц, түүхий SQL, хүснэгтийн нэр.
func Pg() *pgsqlgorm.GORMDB { return core.pgDb }

func Redis() *redism.RedisClient { return core.redisCli }

// Config — NewCore дуудагдаагүй үед (unit тест) nil буцаана.
func Config() *conf.Configuration {
	if core == nil {
		return nil
	}
	return core.config
}

// ── Алдаа ────────────────────────────────────────────────────────────────

// ErrNotFound — бичлэг олдоогүй.
//
// ⚠ Олдоогүй тохиолдолд (nil, nil) БУЦААХГҮЙ. Ийм загвар нь дуудагч nil
// шалгахаа мартвал nil pointer panic үүсгэдэг. Алдаа буцаавал компилятор
// ба vet дуудагчийг шалгахад хүргэнэ.
var ErrNotFound = gorm.ErrRecordNotFound

// IsNotFound — алдаа "олдсонгүй" эсэх.
func IsNotFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }

// ── Generic repository (§3) ──────────────────────────────────────────────

// Migrate — нэг entity-ийн схемийг үүсгэнэ.
// isDrop=true үед эхлээд устгана (ЗӨВХӨН хөгжүүлэлтийн орчинд).
func Migrate[T any](item T, isDrop bool) error {
	if isDrop {
		if core.pgDb.DB.Migrator().HasTable(item) {
			if err := DB().Migrator().DropTable(item); err != nil {
				return err
			}
		}
	}
	return DB().AutoMigrate(item)
}

// FindByID — UUID-аар нэг бичлэг.
//
// ⚠ preloads хоосон бол ЮУ Ч ачаалахгүй. `Preload(clause.Associations)`
// анхдагчаар ашиглахгүй — том жагсаалтад N+1 үүсгэнэ (§41).
func FindByID[T any](id uuid.UUID, preloads ...string) (*T, error) {
	if id == uuid.Nil {
		return nil, ErrNotFound
	}
	var item T
	if err := withPreloads(DB(), preloads).Where("id = ?", id).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// FindBy — дурын нэг талбараар: FindBy[User]("username", "admin").
func FindBy[T any](field string, value any, preloads ...string) (*T, error) {
	var item T
	if err := withPreloads(DB(), preloads).Where(field+" = ?", value).First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// FindWhere — олон нөхцөлөөр нэг бичлэг.
func FindWhere[T any](fields []string, values []any, preloads ...string) (*T, error) {
	var item T
	q := filter.Apply(withPreloads(DB(), preloads), fields, values)
	if err := q.First(&item).Error; err != nil {
		return nil, err
	}
	return &item, nil
}

// Exists — нөхцөлд тохирох бичлэг байгаа эсэх.
func Exists[T any](fields []string, values []any) (bool, error) {
	var item T
	var count int64
	q := filter.Apply(DB().Model(&item), fields, values)
	if err := q.Limit(1).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// Count — нөхцөлд тохирох бичлэгийн тоо.
func Count[T any](fields []string, values []any) (int64, error) {
	var item T
	var count int64
	q := filter.Apply(DB().Model(&item), fields, values)
	return count, q.Count(&count).Error
}

// DeleteByID — soft delete (`deleted_at`).
//
// ⚠ `attendance_event`-д ХЭРЭГЛЭХГҮЙ — тэр хүснэгт INSERT only (§9, §52).
func DeleteByID[T any](id uuid.UUID) error {
	var item T
	return DB().Where("id = ?", id).Delete(&item).Error
}

// List — хуудаслалтгүй жагсаалт. Багц бүрт config-ийн хязгаартай (§41).
func List[T any](fields []string, values []any, order ...string) ([]*T, error) {
	return ListPreload[T](fields, values, nil, order...)
}

// ListPreload — холбоос ачаалсан жагсаалт.
func ListPreload[T any](fields []string, values []any, preloads []string, order ...string) ([]*T, error) {
	var items []*T
	q := filter.Apply(withPreloads(DB(), preloads), fields, values)
	for _, o := range order {
		if clean := pgsqlgorm.SanitizeSort(o); clean != "" {
			q = q.Order(clean)
		}
	}
	if err := q.Limit(listLimit()).Find(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

// PageList — хуудаслалттай жагсаалт.
// `joins` нь ТҮҮХИЙ JOIN мөр — хэрэглэгчийн оролтоос бүтээж болохгүй.
func PageList[T any](p pgsqlgorm.Pagination[[]*T], fields []string, values []any, joins ...string) (*pgsqlgorm.Pagination[[]*T], error) {
	return PageListPreload(p, fields, values, nil, joins...)
}

// PageListPreload — холбоос ачаалсан хуудаслалт.
func PageListPreload[T any](p pgsqlgorm.Pagination[[]*T], fields []string, values []any, preloads []string, joins ...string) (*pgsqlgorm.Pagination[[]*T], error) {
	p.Normalize()

	var item T
	base := DB().Model(&item)
	for _, j := range joins {
		base = base.Joins(j)
	}
	base = filter.Apply(base, fields, values)

	// Тоолохдоо preload/order хийхгүй — шаардлагагүй ачаалал.
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, err
	}

	var items []*T
	q := withPreloads(base.Session(&gorm.Session{}), preloads).
		Order(p.GetSort()).
		Offset(p.GetOffset()).
		Limit(p.GetLimit())
	if err := q.Find(&items).Error; err != nil {
		return nil, err
	}
	return p.Fill(items, total), nil
}

// Create — шинэ бичлэг.
func Create[T any](item *T) error { return DB().Create(item).Error }

// CreateTx — транзакц доторх үүсгэлт.
func CreateTx[T any](tx *gorm.DB, item *T) error { return tx.Create(item).Error }

// UpdateFields — заасан талбаруудыг шинэчилнэ (бүтэн бичлэг биш).
func UpdateFields[T any](id uuid.UUID, values map[string]any) error {
	var item T
	values["updated_at"] = util.NowUTC()
	return DB().Model(&item).Where("id = ?", id).Updates(values).Error
}

// UpdateFieldsTx — транзакц доторх шинэчлэлт.
func UpdateFieldsTx[T any](tx *gorm.DB, id uuid.UUID, values map[string]any) error {
	var item T
	values["updated_at"] = util.NowUTC()
	return tx.Model(&item).Where("id = ?", id).Updates(values).Error
}

// Save — бүтэн бичлэгийг хадгална (үүсгэх эсвэл шинэчлэх).
func Save[T any](item *T) error { return DB().Save(item).Error }

// Tx — транзакц ажиллуулна (§51.6).
func Tx(ctx context.Context, fn func(tx *gorm.DB) error) error { return core.pgDb.Tx(ctx, fn) }

func withPreloads(db *gorm.DB, preloads []string) *gorm.DB {
	for _, p := range preloads {
		if p != "" {
			db = db.Preload(p)
		}
	}
	return db
}

func listLimit() int {
	if core != nil && core.config != nil && core.config.Core.ListLimit > 0 {
		return core.config.Core.ListLimit
	}
	return 200
}

// ── Цаг (§44) ────────────────────────────────────────────────────────────
// Бодит хэрэгжүүлэлт `core/util`-д. Энд зөвхөн богино нэр —
// `model` дотор `util`-ыг импортлохгүйгээр ашиглахад тохиромжтой.

func NowUTC() time.Time             { return util.NowUTC() }
func Location() *time.Location      { return util.Location() }
func LocalNow() time.Time           { return util.LocalNow() }
func LocalDate() string             { return util.LocalDate() }
func WorkDateOf(t time.Time) string { return util.WorkDateOf(t) }
