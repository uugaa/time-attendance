// Зам барилгын компанийн цаг бүртгэл ба машин механизмын систем — API сервер.
//
// Ашиглалт:
//
//	go run . -gen-keys          ECDSA түлхүүр үүсгээд гарна
//	go run . -migrate           схем үүсгэх/шинэчлэх
//	go run . -migrate -seed     + анхны өгөгдөл (байгууллага, албан тушаал, админ)
//	go run .                    сервер асаах
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	"github.com/davaabat/time-attendance/backend/pkg/conf"
	"github.com/davaabat/time-attendance/backend/pkg/core/api"
	"github.com/davaabat/time-attendance/backend/pkg/core/auth"
	"github.com/davaabat/time-attendance/backend/pkg/core/pgsqlgorm"
	"github.com/davaabat/time-attendance/backend/pkg/core/redism"
	"github.com/davaabat/time-attendance/backend/pkg/core/util"
	"github.com/davaabat/time-attendance/backend/pkg/core/zaplogger"
	"github.com/davaabat/time-attendance/backend/pkg/handler"
	"github.com/davaabat/time-attendance/backend/pkg/model"
	"github.com/davaabat/time-attendance/backend/pkg/service"
)

const (
	defaultPort       = "8080"
	defaultConfigPath = "./pkg/config/config.yml"
	defaultLoggerPath = "./log/api.log"
	defaultLogLevel   = "info"
)

var (
	app       *fiber.App
	apiServer *api.Server
	gjwt      *auth.GJWT
	mainPg    *pgsqlgorm.GORMDB
	redisCli  *redism.RedisClient
	config    *conf.Configuration

	port, confPath, logPath, logLevel string
	doMigrate, doDrop, doSeed         bool
	genKeys                           bool
	seedAdmin                         string
)

func init() {
	// ⚠ Процессийн локал бүсийг UTC болгоно (§44).
	//
	// pgx нь `timestamptz` баганыг `time.Local`-д буулгаж буцаадаг. Сервер
	// Улаанбаатарын цагаар ажиллаж байвал JSON-д `+08:00` гарч, `JSONDateTime`
	// (үргэлж UTC) талбаруудтай зөрнө. Хадгалалт ба дамжуулалт УТС-д, харуулах
	// хөрвүүлэлт нь зөвхөн `util.Location()`-оор — санамсаргүй локал цаг нэвчихгүй.
	time.Local = time.UTC

	flag.StringVar(&port, "p", defaultPort, "http port")
	flag.StringVar(&confPath, "cp", defaultConfigPath, "config file path")
	flag.StringVar(&logPath, "lp", defaultLoggerPath, "logger path")
	flag.StringVar(&logLevel, "ll", defaultLogLevel, "log level: debug|info|warning|error")
	flag.BoolVar(&doMigrate, "migrate", false, "схем үүсгэх/шинэчлэх")
	flag.BoolVar(&doDrop, "drop", false, "⚠ хүснэгтүүдийг УСТГААД дахин үүсгэх (зөвхөн local)")
	flag.BoolVar(&doSeed, "seed", false, "анхны өгөгдөл нэмэх (байгууллага, албан тушаал, админ)")
	flag.StringVar(&seedAdmin, "seed-admin", "", "админ үүсгэх: username:password")
	flag.BoolVar(&genKeys, "gen-keys", false, "ECDSA түлхүүрийн хос үүсгээд гарах")
	flag.Parse()

	if err := zaplogger.InitLogger(logLevel, logPath, false); err != nil {
		fmt.Println("логгер эхлүүлж чадсангүй:", err)
	}
	config = conf.InitConfig(confPath)

	// `-p` заагаагүй бол орчны хувьсагчийг хүлээж авна (docker-compose, .env)
	if port == defaultPort {
		if envPort := os.Getenv("TA_API_PORT"); envPort != "" {
			port = envPort
		}
	}

	if genKeys {
		if err := auth.Write(config.Auth.PrivateKeyPath, config.Auth.PublicKeyPath); err != nil {
			zap.L().Fatal("түлхүүр үүсгэж чадсангүй", zap.Error(err))
		}
		fmt.Printf("түлхүүр үүслээ:\n  %s\n  %s\n", config.Auth.PrivateKeyPath, config.Auth.PublicKeyPath)
		os.Exit(0)
	}

	// Логгерийг орчны дагуу дахин тохируулна (production → JSON stdout)
	_ = zaplogger.InitLogger(logLevel, logPath, config.IsProduction())

	if problems := config.Validate(); len(problems) > 0 {
		if config.IsProduction() {
			zap.L().Fatal("тохиргоо дутуу", zap.Strings("problems", problems))
		}
		zap.L().Warn("тохиргоо дутуу (local орчинд үргэлжилнэ)", zap.Strings("problems", problems))
	}

	// Цагийн бүс — бүх огнооны тооцоолол үүнээс хамаарна (§44)
	if err := util.SetLocation(config.Core.DefaultTimezone); err != nil {
		zap.L().Warn("цагийн бүс", zap.Error(err))
	}

	// PostgreSQL — системийн бүртгэлийн эх сурвалж (§36)
	mainPg = pgsqlgorm.New(config.ConnStr(), config.Postgre.TablePrefix,
		config.Postgre.MaxIdeConn, config.Postgre.MaxOpenConn, config.Postgre.MaxConnLifeTime)
	if mainPg.Err != nil {
		zap.L().Fatal("PostgreSQL холбогдож чадсангүй", zap.Error(mainPg.Err))
	}
	zap.L().Info("postgres холбогдлоо", zap.String("db", config.Postgre.Database))

	// Redis — session, rate limit, дараалал (§40)
	redisCli = redism.New(config.Redis.Address, config.Redis.Password, config.Redis.Prefix, config.Redis.IdleTimeout)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := redisCli.PingCtx(ctx); err != nil {
		zap.L().Fatal("Redis холбогдож чадсангүй", zap.String("addr", config.Redis.Address), zap.Error(err))
	}
	zap.L().Info("redis холбогдлоо", zap.String("addr", config.Redis.Address))

	// JWT — local орчинд түлхүүр байхгүй бол автоматаар үүсгэнэ
	if !config.IsProduction() {
		if created, err := auth.EnsureKeys(config.Auth.PrivateKeyPath, config.Auth.PublicKeyPath); err != nil {
			zap.L().Fatal("түлхүүр үүсгэж чадсангүй", zap.Error(err))
		} else if created {
			zap.L().Info("ECDSA түлхүүр автоматаар үүслээ", zap.String("path", config.Auth.PrivateKeyPath))
		}
	}
	var err error
	gjwt, err = auth.New(config.Auth.PrivateKeyPath, config.Auth.PublicKeyPath,
		config.Auth.Timeout, config.Auth.RefreshTimeout, redisCli)
	if err != nil {
		zap.L().Fatal("JWT эхлүүлж чадсангүй", zap.Error(err))
	}

	model.NewCore(mainPg, redisCli, config)
	service.NewCore(service.Deps{
		PgDb:   mainPg,
		Gjwt:   gjwt,
		Redis:  redisCli,
		Config: config,
	})

	bodyLimit := config.Core.UploadMaxFileSize
	if bodyLimit <= 0 {
		bodyLimit = 10
	}

	app = fiber.New(fiber.Config{
		AppName: "Цаг бүртгэлийн систем API",
		// Bind() нь задлах ба шалгах хоёрыг нэг дор хийнэ — шалгалт мартагдахгүй
		StructValidator: api.NewStructValidator(),
		BodyLimit:       bodyLimit * 1024 * 1024,
		ErrorHandler:    api.ErrorHandler,
		ReadTimeout:     30 * time.Second,
		WriteTimeout:    30 * time.Second,
		IdleTimeout:     120 * time.Second,
	})

	apiServer, err = api.NewServer(app, gjwt, config)
	if err != nil {
		zap.L().Fatal("API сервер эхлүүлж чадсангүй", zap.Error(err))
	}
	apiServer.AddHealthCheck("postgres", mainPg.Ping)
	apiServer.AddHealthCheck("redis", redisCli.PingCtx)
}

func main() {
	defer zaplogger.Sync()

	if doMigrate || doDrop {
		if doDrop && config.IsProduction() {
			zap.L().Fatal("-drop нь production-д хориотой")
		}
		if err := model.AutoMigrate(context.Background(), doDrop); err != nil {
			zap.L().Fatal("migration амжилтгүй", zap.Error(err))
		}
		zap.L().Info("migration дууслаа")
	}

	if doSeed {
		if err := service.SeedReference(); err != nil {
			zap.L().Fatal("лавлах өгөгдөл нэмэхэд алдаа", zap.Error(err))
		}
		username, password := config.Seed.AdminUsername, config.Seed.AdminPassword
		if seedAdmin != "" {
			parts := strings.SplitN(seedAdmin, ":", 2)
			if len(parts) != 2 {
				zap.L().Fatal("-seed-admin формат: username:password")
			}
			username, password = parts[0], parts[1]
		}
		if password == "" {
			zap.L().Warn("админ нууц үг заагаагүй — TA_SEED_ADMIN_PASSWORD эсвэл -seed-admin ашиглана уу")
		} else if err := service.SeedSuperUser(username, password); err != nil {
			zap.L().Fatal("админ үүсгэхэд алдаа", zap.Error(err))
		}
		zap.L().Info("seed дууслаа")
	}

	handler.RegisterAll(apiServer)

	go func() {
		zap.L().Info("API сервер асаж байна", zap.String("port", port))
		if err := app.Listen(":"+port, fiber.ListenConfig{DisableStartupMessage: true}); err != nil {
			zap.L().Fatal("сервер асаахад алдаа", zap.Error(err))
		}
	}()

	// Graceful shutdown — идэвхтэй хүсэлтүүд дуусахыг хүлээнэ
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	zap.L().Info("сервер унтарч байна")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	if err := apiServer.Shutdown(ctx); err != nil {
		zap.L().Error("shutdown алдаа", zap.Error(err))
	}
	if err := mainPg.Close(); err != nil {
		zap.L().Error("postgres хаахад алдаа", zap.Error(err))
	}
	if err := redisCli.Close(); err != nil {
		zap.L().Error("redis хаахад алдаа", zap.Error(err))
	}
	zap.L().Info("унтарлаа")
}
