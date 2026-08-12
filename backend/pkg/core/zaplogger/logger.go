// Package zaplogger нь бүтэцлэгдсэн JSON лог (§48).
// Глобал `zap.L()`-ийг сольдог тул бусад пакет шууд `zap.L()` ашиглана.
package zaplogger

import (
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

const (
	DebugLevelStr   = "debug"
	InfoLevelStr    = "info"
	WarningLevelStr = "warning"
	ErrorLevelStr   = "error"
)

var globalLogger *zap.Logger

// InitLogger — файл (эргэлттэй) ба stdout руу зэрэг бичнэ.
// isProd=true үед stdout руу JSON, эсрэг тохиолдолд уншихад хялбар console.
func InitLogger(logLevel, logFile string, isProd bool) error {
	level := zapcore.InfoLevel
	switch logLevel {
	case DebugLevelStr:
		level = zapcore.DebugLevel
	case InfoLevelStr:
		level = zapcore.InfoLevel
	case WarningLevelStr, "warn":
		level = zapcore.WarnLevel
	case ErrorLevelStr:
		level = zapcore.ErrorLevel
	}

	encCfg := zapcore.EncoderConfig{
		TimeKey:        "ts",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.LowercaseLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.MillisDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}

	cores := make([]zapcore.Core, 0, 2)

	if logFile != "" {
		if err := os.MkdirAll(filepath.Dir(logFile), 0o755); err != nil {
			return err
		}
		rotator := &lumberjack.Logger{
			Filename:   logFile,
			MaxSize:    100, // MB
			MaxBackups: 14,
			MaxAge:     30, // хоног
			Compress:   true,
		}
		cores = append(cores, zapcore.NewCore(
			zapcore.NewJSONEncoder(encCfg), zapcore.AddSync(rotator), level))
	}

	stdoutEncoder := zapcore.Encoder(zapcore.NewJSONEncoder(encCfg))
	if !isProd {
		devCfg := encCfg
		devCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
		stdoutEncoder = zapcore.NewConsoleEncoder(devCfg)
	}
	cores = append(cores, zapcore.NewCore(stdoutEncoder, zapcore.AddSync(os.Stdout), level))

	globalLogger = zap.New(
		zapcore.NewTee(cores...),
		zap.AddCaller(),
		zap.AddStacktrace(zapcore.ErrorLevel),
	)
	zap.ReplaceGlobals(globalLogger)
	return nil
}

// L — глобал логгер. InitLogger дуудагдаагүй бол no-op (тестэд тохиромжтой).
func L() *zap.Logger {
	if globalLogger == nil {
		return zap.L()
	}
	return globalLogger
}

// Sync — буфер дэх логийг диск рүү бичнэ. Graceful shutdown дээр дуудна.
func Sync() {
	if globalLogger != nil {
		_ = globalLogger.Sync()
	}
}
