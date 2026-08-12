package conf

import (
	"fmt"
	"log"
	"reflect"
	"strings"

	"github.com/spf13/viper"
)

const envPrefix = "TA"

// Configuration — аппликейшний бүх тохиргоо (pkg/config/config.yml).
type Configuration struct {
	Core struct {
		DefaultTimezone   string `mapstructure:"default_timezone"` // харуулах бүс (Asia/Ulaanbaatar)
		DefaultLocale     string `mapstructure:"default_locale"`
		ListLimit         int    `mapstructure:"list_limit"`
		UploadMaxFileSize int    `mapstructure:"upload_max_file_size"` // MB
		OrganizationCode  string `mapstructure:"organization_code"`
		Env               string `mapstructure:"env"` // local | dev | staging | production
	} `mapstructure:"core"`

	Cors struct {
		AllowOrigins string `mapstructure:"allow_origins"` // таслалаар тусгаарласан
	} `mapstructure:"cors"`

	Auth struct {
		PrivateKeyPath   string `mapstructure:"private_key_path"`
		PublicKeyPath    string `mapstructure:"public_key_path"`
		Timeout          int    `mapstructure:"timeout"`         // access token, цаг
		RefreshTimeout   int    `mapstructure:"refresh_timeout"` // refresh token, цаг
		PasswordMinLen   int    `mapstructure:"password_min_len"`
		MaxLoginAttempt  int    `mapstructure:"max_login_attempt"`
		LoginBlockMinute int    `mapstructure:"login_block_minute"`
		BcryptCost       int    `mapstructure:"bcrypt_cost"`
	} `mapstructure:"auth"`

	Redis struct {
		Address     string `mapstructure:"address"`
		Password    string `mapstructure:"password"`
		IdleTimeout int    `mapstructure:"idle_timeout"`
		Prefix      string `mapstructure:"prefix"`
	} `mapstructure:"redis"`

	Postgre struct {
		Host            string `mapstructure:"host"`
		Port            string `mapstructure:"port"`
		Username        string `mapstructure:"username"`
		Password        string `mapstructure:"password"`
		Database        string `mapstructure:"database"`
		TablePrefix     string `mapstructure:"table_prefix"`
		MaxIdeConn      int    `mapstructure:"max_ide_conn"`
		MaxOpenConn     int    `mapstructure:"max_open_conn"`
		MaxConnLifeTime int    `mapstructure:"max_conn_lifetime"` // секунд
	} `mapstructure:"postgre"`

	Storage struct {
		S3 struct {
			Endpoint      string `mapstructure:"endpoint"`
			AccessKey     string `mapstructure:"access_key"`
			Secret        string `mapstructure:"secret"`
			Secure        bool   `mapstructure:"secure"`
			Bucket        string `mapstructure:"bucket"`
			PrivateBucket string `mapstructure:"private_bucket"` // селфи зураг — хэзээ ч public биш (§42)
		} `mapstructure:"s3"`
		PresignMinute int `mapstructure:"presign_minute"`
	} `mapstructure:"storage"`

	Seed struct {
		AdminUsername string `mapstructure:"admin_username"`
		AdminPassword string `mapstructure:"admin_password"`
		AdminEmail    string `mapstructure:"admin_email"`
	} `mapstructure:"seed"`
}

// ConnStr — GORM postgres драйверийн холболтын мөр. Цаг үргэлж UTC (§44).
func (c *Configuration) ConnStr() string {
	return fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		c.Postgre.Host, c.Postgre.Username, c.Postgre.Password,
		c.Postgre.Database, c.Postgre.Port,
	)
}

// AllowOrigins — CORS-ийн жагсаалт.
func (c *Configuration) AllowOrigins() []string {
	raw := strings.TrimSpace(c.Cors.AllowOrigins)
	if raw == "" {
		return []string{"http://localhost:3000"}
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// IsProduction — чанга шалгалт хийх орчин мөн эсэх.
func (c *Configuration) IsProduction() bool {
	return c.Core.Env == "production" || c.Core.Env == "staging"
}

// Init — тохиргоог унших цорын ганц оролт.
func Init(confPath string) *Configuration {
	c := Configuration{}

	viper.SetEnvPrefix(envPrefix)
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()

	viper.AddConfigPath(".")
	viper.AddConfigPath("./pkg/config")
	viper.SetConfigName("config")
	viper.SetConfigType("yml")

	if confPath == "" {
		if err := viper.ReadInConfig(); err != nil {
			log.Panic(err, " — анхдагч тохиргоо уншиж чадсангүй")
		}
	} else {
		viper.SetConfigFile(confPath)
		if err := viper.ReadInConfig(); err != nil {
			log.Panic(err, " — тохиргооны файл уншиж чадсангүй: "+confPath)
		}
	}

	// AutomaticEnv нь Unmarshal-д найдвартай ажиллахгүй тул түлхүүр бүрийг
	// шууд холбоно. Ингэснээр config.yml дэх БҮХ түлхүүр env-ээр дарагдана.
	bindEnvs(c)

	if err := viper.Unmarshal(&c); err != nil {
		log.Panic(err, " — тохиргоог задлаж чадсангүй")
	}
	c.normalize()
	return &c
}

func (c *Configuration) normalize() {
	if c.Core.DefaultTimezone == "" {
		c.Core.DefaultTimezone = "Asia/Ulaanbaatar"
	}
	if c.Postgre.TablePrefix == "" {
		c.Postgre.TablePrefix = "t_"
	}
	if c.Auth.BcryptCost < 10 {
		c.Auth.BcryptCost = 12
	}
	if c.Auth.PasswordMinLen < 8 {
		c.Auth.PasswordMinLen = 8
	}
	if c.Auth.MaxLoginAttempt <= 0 {
		c.Auth.MaxLoginAttempt = 5
	}
	if c.Auth.LoginBlockMinute <= 0 {
		c.Auth.LoginBlockMinute = 15
	}
	if c.Core.ListLimit <= 0 {
		c.Core.ListLimit = 200
	}
	if c.Redis.Prefix == "" {
		c.Redis.Prefix = "TA_"
	}
}

// bindEnvs — mapstructure тагийн модыг гүйж viper.BindEnv дуудна.
func bindEnvs(iface any, parts ...string) {
	ifv := reflect.ValueOf(iface)
	ift := reflect.TypeOf(iface)
	for i := 0; i < ift.NumField(); i++ {
		v := ifv.Field(i)
		t := ift.Field(i)
		tv, ok := t.Tag.Lookup("mapstructure")
		if !ok {
			continue
		}
		tv = strings.SplitN(tv, ",", 2)[0]
		if tv == "" || tv == "-" {
			continue
		}
		switch v.Kind() {
		case reflect.Struct:
			bindEnvs(v.Interface(), append(parts, tv)...)
		default:
			_ = viper.BindEnv(strings.Join(append(parts, tv), "."))
		}
	}
}
