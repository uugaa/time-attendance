// Package conf нь виперээр тохиргоо ачаална.
// Дараалал: pkg/config/config.yml → .env → орчны хувьсагч.
package conf

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	Build  = "dev"
	Date   = time.Now().String()
	Config *Configuration
)

// ParseArgs — командын мөрийн үндсэн аргументууд.
func ParseArgs(defaultPort, defaultConfigPath, defaultLoggerPath, defaultLogLevel string) (port, confPath, logPath, logLevel string) {
	flag.StringVar(&port, "p", defaultPort, "http port")
	flag.StringVar(&confPath, "cp", defaultConfigPath, "config file path")
	flag.StringVar(&logPath, "lp", defaultLoggerPath, "logger path")
	flag.StringVar(&logLevel, "ll", defaultLogLevel, "log level: debug|info|warning|error")
	return
}

// InitConfig — .env ачаалаад тохиргоог уншина.
func InitConfig(confPath string) *Configuration {
	// .env файл нь орчны хувьсагч болно. Аль хэдийн тохируулсан утгыг ДАРАХГҮЙ —
	// docker-compose ба CI-ийн env давуу эрхтэй.
	loadDotEnv()

	if confPath != "" {
		if abs, err := filepath.Abs(confPath); err == nil {
			if _, statErr := os.Stat(abs); statErr == nil {
				confPath = abs
			} else if found := findConfig(); found != "" {
				confPath = found
			}
		}
	}

	Config = Init(confPath)
	return Config
}

func GetConfig() *Configuration { return Config }

// Validate — production-д нууц утга дутуу үлдэхээс сэргийлнэ (§42).
// Хөгжүүлэлтийн орчинд зөвхөн анхааруулга.
func (c *Configuration) Validate() []string {
	var problems []string

	if _, err := time.LoadLocation(c.Core.DefaultTimezone); err != nil {
		problems = append(problems, fmt.Sprintf("core.default_timezone буруу: %q", c.Core.DefaultTimezone))
	}
	if c.Postgre.Host == "" || c.Postgre.Database == "" || c.Postgre.Username == "" {
		problems = append(problems, "postgre.host / database / username дутуу")
	}
	if c.Redis.Address == "" {
		problems = append(problems, "redis.address дутуу")
	}

	if c.IsProduction() {
		if c.Postgre.Password == "" {
			problems = append(problems, "TA_POSTGRE_PASSWORD дутуу (production)")
		}
		if c.Redis.Password == "" {
			problems = append(problems, "TA_REDIS_PASSWORD дутуу (production)")
		}
		if strings.Contains(c.Cors.AllowOrigins, "*") {
			problems = append(problems, "cors.allow_origins дотор wildcard байж болохгүй (credentials-тэй)")
		}
		if c.Storage.S3.AccessKey == "" || c.Storage.S3.Secret == "" {
			problems = append(problems, "TA_STORAGE_S3_ACCESS_KEY / SECRET дутуу (production)")
		}
	}
	return problems
}

// findConfig — pkg/config/config.yml-ийг ажлын хавтаснаас дээш хайна.
// `go run ./backend`, `cd backend && go run .`, Docker гурвуулан ажиллана.
func findConfig() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	rel := filepath.Join("pkg", "config", "config.yml")
	for i := 0; i < 5; i++ {
		for _, candidate := range []string{
			filepath.Join(dir, rel),
			filepath.Join(dir, "backend", rel),
		} {
			if _, err := os.Stat(candidate); err == nil {
				return candidate
			}
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return ""
}

// loadDotEnv — .env файлыг ажлын хавтас ба эцэг хавтаснуудаас хайж уншина.
func loadDotEnv() {
	dir, err := os.Getwd()
	if err != nil {
		return
	}
	for i := 0; i < 5; i++ {
		if data, err := os.ReadFile(filepath.Join(dir, ".env")); err == nil {
			applyDotEnv(string(data))
			return
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return
		}
		dir = parent
	}
}

func applyDotEnv(content string) {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(strings.TrimPrefix(key, "export "))
		value = strings.Trim(strings.TrimSpace(value), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			_ = os.Setenv(key, value)
		}
	}
}
