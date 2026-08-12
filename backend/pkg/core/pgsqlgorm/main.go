// Package pgsqlgorm нь PostgreSQL холболт, транзакц, хуудаслалт.
// Домэйн мэдэхгүй — entity тодорхойлолт энд БАЙХГҮЙ.
package pgsqlgorm

import (
	"context"
	"time"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

// GORMDB — холболтын бүрхүүл. `DB` нь нийлмэл query бичихэд шууд ашиглагдана.
type GORMDB struct {
	Err             error
	DB              *gorm.DB
	connStr         string
	tablePrefix     string
	maxIdeConn      int
	maxOpenConn     int
	maxConnLifetime int // секунд
}

// New — холболт үүсгэнэ. Алдаа гарвал `Err` талбарт үлдэнэ (main.go шалгана).
func New(connStr, prefix string, maxIdeConn, maxOpenConn, maxConnLifetime int) *GORMDB {
	gd := &GORMDB{
		connStr:         connStr,
		tablePrefix:     prefix,
		maxIdeConn:      maxIdeConn,
		maxOpenConn:     maxOpenConn,
		maxConnLifetime: maxConnLifetime,
	}
	return gd.try()
}

func (gd *GORMDB) try() *GORMDB {
	gormLogger := logger.New(zapWriter{}, logger.Config{
		SlowThreshold:             500 * time.Millisecond,
		LogLevel:                  logger.Warn,
		IgnoreRecordNotFoundError: true,
		ParameterizedQueries:      true, // нууц утга логт орохгүй (§42)
		Colorful:                  false,
	})

	gd.DB, gd.Err = gorm.Open(postgres.New(postgres.Config{
		DSN: gd.connStr,
		// ⚠ PreferSimpleProtocol=false. `jsonb` баганад бичихэд extended
		// protocol шаардлагатай — simple protocol дээр []byte нь `bytea`
		// болж хувирдаг (§37). JSONB.Value() мөр буцаадаг ч энэ нь
		// хамгаалалтын хоёр дахь давхарга.
		PreferSimpleProtocol: false,
	}), &gorm.Config{
		Logger: gormLogger,
		NamingStrategy: schema.NamingStrategy{
			TablePrefix:   gd.tablePrefix, // Employee → t_employee
			SingularTable: true,
			NoLowerCase:   false,
		},
		// Бүх timestamp UTC-д (§44)
		NowFunc: func() time.Time { return time.Now().UTC() },
		// FK-г аппликейшн түвшинд шалгана: site ↔ employee нь мөчлөгт
		// хамааралтай тул DB түвшний FK нь seed ба импортыг блоклоно
		// (docs/architecture.md §4).
		DisableForeignKeyConstraintWhenMigrating: true,
		// Ганц INSERT/UPDATE-д автомат транзакц шаардахгүй — хэрэгтэй
		// газартаа `Tx()`-ээр тодорхой зарлана (§51.6).
		SkipDefaultTransaction: true,
	})
	if gd.Err != nil {
		return gd
	}

	sqlDB, err := gd.DB.DB()
	if err != nil {
		gd.Err = err
		return gd
	}
	sqlDB.SetMaxIdleConns(orDefault(gd.maxIdeConn, 10))
	sqlDB.SetMaxOpenConns(orDefault(gd.maxOpenConn, 40))
	sqlDB.SetConnMaxLifetime(time.Duration(orDefault(gd.maxConnLifetime, 3600)) * time.Second)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := sqlDB.PingContext(ctx); err != nil {
		gd.Err = err
	}
	return gd
}

// Prefix — хүснэгтийн угтвар ("t_").
func (gd *GORMDB) Prefix() string { return gd.tablePrefix }

// Table — угтвартай хүснэгтийн нэр: Table("employee") → "t_employee".
// Түүхий SQL ба JOIN бичихэд ашиглана.
func (gd *GORMDB) Table(name string) string { return gd.tablePrefix + name }

// Session — контексттэй GORM сесс.
func (gd *GORMDB) Session(ctx context.Context) *gorm.DB { return gd.DB.WithContext(ctx) }

// Tx — транзакц ажиллуулна. fn алдаа буцаавал автоматаар rollback (§51.6).
//
//	err := pg.Tx(ctx, func(tx *gorm.DB) error { ... })
func (gd *GORMDB) Tx(ctx context.Context, fn func(tx *gorm.DB) error) error {
	return gd.DB.WithContext(ctx).Transaction(fn)
}

// Ping — /ready endpoint-д.
func (gd *GORMDB) Ping(ctx context.Context) error {
	sqlDB, err := gd.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}

// Exec — түүхий SQL (post-migration блок).
func (gd *GORMDB) Exec(ctx context.Context, sql string) error {
	return gd.DB.WithContext(ctx).Exec(sql).Error
}

// Close — graceful shutdown дээр холболтын санг хаана.
func (gd *GORMDB) Close() error {
	sqlDB, err := gd.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func orDefault(v, def int) int {
	if v <= 0 {
		return def
	}
	return v
}

// zapWriter — GORM-ийн логийг zap руу дамжуулна.
type zapWriter struct{}

func (zapWriter) Printf(format string, args ...any) {
	zap.L().Sugar().Debugf(format, args...)
}
