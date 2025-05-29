package config

import (
	_ "embed"
	"fmt"
	"os"
	"reflect"
	"strconv"

	"github.com/spf13/viper"
	"go.uber.org/zap/zapcore"
)

// 系统配置，对应yml
// viper内置了mapstructure, yml文件用"-"区分单词, 转为驼峰方便

//go:embed xirang-priv.pem
var priv []byte

//go:embed xirang-pub.pem
var pub []byte

type SystemConfig struct {
	Mode            string `mapstructure:"mode" json:"mode"`
	UrlPathPrefix   string `mapstructure:"url-path-prefix" json:"urlPathPrefix"`
	Port            int    `mapstructure:"port" json:"port"`
	InitData        bool   `mapstructure:"init-data" json:"initData"`
	RSAPublicBytes  []byte `mapstructure:"-" json:"-"`
	RSAPrivateBytes []byte `mapstructure:"-" json:"-"`
}

type LogsConfig struct {
	Level      zapcore.Level `mapstructure:"level" json:"level"`
	Path       string        `mapstructure:"path" json:"path"`
	MaxSize    int           `mapstructure:"max-size" json:"maxSize"`
	MaxBackups int           `mapstructure:"max-backups" json:"maxBackups"`
	MaxAge     int           `mapstructure:"max-age" json:"maxAge"`
	Compress   bool          `mapstructure:"compress" json:"compress"`
}

type Database struct {
	Driver string `mapstructure:"driver" json:"driver"`
	Source string `mapstructure:"source" json:"source"`
}

type MysqlConfig struct {
	Username    string `mapstructure:"username" json:"username"`
	Password    string `mapstructure:"password" json:"password"`
	Database    string `mapstructure:"database" json:"database"`
	Host        string `mapstructure:"host" json:"host"`
	Port        int    `mapstructure:"port" json:"port"`
	Query       string `mapstructure:"query" json:"query"`
	LogMode     bool   `mapstructure:"log-mode" json:"logMode"`
	TablePrefix string `mapstructure:"table-prefix" json:"tablePrefix"`
	Charset     string `mapstructure:"charset" json:"charset"`
	Collation   string `mapstructure:"collation" json:"collation"`
}

type JwtConfig struct {
	Realm      string `mapstructure:"realm" json:"realm"`
	Key        string `mapstructure:"key" json:"key"`
	Timeout    int    `mapstructure:"timeout" json:"timeout"`
	MaxRefresh int    `mapstructure:"max-refresh" json:"maxRefresh"`
}

type RateLimitConfig struct {
	FillInterval int64 `mapstructure:"fill-interval" json:"fillInterval"`
	Capacity     int64 `mapstructure:"capacity" json:"capacity"`
}

// 全局配置变量
var Conf *config

type config struct {
	System    *SystemConfig    `mapstructure:"system" json:"system"`
	Logs      *LogsConfig      `mapstructure:"logs" json:"logs"`
	Database  *Database        `mapstructure:"database" json:"database"`
	Mysql     *MysqlConfig     `mapstructure:"mysql" json:"mysql"`
	Jwt       *JwtConfig       `mapstructure:"jwt" json:"jwt"`
	RateLimit *RateLimitConfig `mapstructure:"rate-limit" json:"rateLimit"`
}

// 设置读取配置信息
func InitConfig() {
	viper.SetConfigName("config")
	viper.SetConfigType("yml")
	workDir, err := os.Getwd()
	if err == nil {
		viper.AddConfigPath(workDir + "/")
	} else {
		fmt.Printf("读取应用目录失败: %s\n", err)
	}

	Conf = &config{
		System:    &SystemConfig{},
		Logs:      &LogsConfig{},
		Database:  &Database{},
		Mysql:     &MysqlConfig{},
		Jwt:       &JwtConfig{},
		RateLimit: &RateLimitConfig{},
	}

	// 尝试读取配置文件
	err = viper.ReadInConfig()
	if err == nil {
		if err := viper.Unmarshal(&Conf); err != nil { // 注意这里要传指针
			panic(fmt.Errorf("初始化配置文件失败: %s", err))
		}
		// 读取 rsa key
		Conf.System.RSAPublicBytes = pub
		Conf.System.RSAPrivateBytes = priv
	}

	loadEnvVars()

	// 读取rsa key
	Conf.System.RSAPublicBytes = pub
	Conf.System.RSAPrivateBytes = priv
}

// 加载环境变量, 优先级低于配置文件, 优先级高于默认值
func loadEnvVars() {
	// 加载 System 配置
	loadEnvVarToStructField("SYSTEM_MODE", &Conf.System.Mode, "debug")
	loadEnvVarToStructField("SYSTEM_URL_PATH_PREFIX", &Conf.System.UrlPathPrefix, "api")
	loadEnvVarToStructField("SYSTEM_PORT", &Conf.System.Port, 8888)
	loadEnvVarToStructField("SYSTEM_INIT_DATA", &Conf.System.InitData, true)

	// 加载 Logs 配置
	loadEnvVarToStructField("LOGS_LEVEL", &Conf.Logs.Level, zapcore.DebugLevel)
	loadEnvVarToStructField("LOGS_PATH", &Conf.Logs.Path, "data/logs")
	loadEnvVarToStructField("LOGS_MAX_SIZE", &Conf.Logs.MaxSize, 50)
	loadEnvVarToStructField("LOGS_MAX_BACKUPS", &Conf.Logs.MaxBackups, 100)
	loadEnvVarToStructField("LOGS_MAX_AGE", &Conf.Logs.MaxAge, 30)
	loadEnvVarToStructField("LOGS_COMPRESS", &Conf.Logs.Compress, false)

	// 加载 Database 配置
	loadEnvVarToStructField("DATABASE_DRIVER", &Conf.Database.Driver, "sqlite3")
	loadEnvVarToStructField("DATABASE_SOURCE", &Conf.Database.Source, "data/xirang.db")

	// 加载 MySQL 配置
	loadEnvVarToStructField("MYSQL_USERNAME", &Conf.Mysql.Username, "root")
	loadEnvVarToStructField("MYSQL_PASSWORD", &Conf.Mysql.Password, "123456")
	loadEnvVarToStructField("MYSQL_DATABASE", &Conf.Mysql.Database, "xirang")
	loadEnvVarToStructField("MYSQL_HOST", &Conf.Mysql.Host, "localhost")
	loadEnvVarToStructField("MYSQL_PORT", &Conf.Mysql.Port, 3306)
	loadEnvVarToStructField("MYSQL_QUERY", &Conf.Mysql.Query, "parseTime=True&loc=Local&timeout=10000ms")
	loadEnvVarToStructField("MYSQL_LOG_MODE", &Conf.Mysql.LogMode, true)
	loadEnvVarToStructField("MYSQL_TABLE_PREFIX", &Conf.Mysql.TablePrefix, "tb")
	loadEnvVarToStructField("MYSQL_CHARSET", &Conf.Mysql.Charset, "utf8mb4")
	loadEnvVarToStructField("MYSQL_COLLATION", &Conf.Mysql.Collation, "utf8mb4_general_ci")

	// 加载 JWT 配置
	loadEnvVarToStructField("JWT_REALM", &Conf.Jwt.Realm, "test jwt")
	loadEnvVarToStructField("JWT_KEY", &Conf.Jwt.Key, "secret key")
	loadEnvVarToStructField("JWT_TIMEOUT", &Conf.Jwt.Timeout, 12000)
	loadEnvVarToStructField("JWT_MAX_REFRESH", &Conf.Jwt.MaxRefresh, 12000)

	// 加载 Rate Limit 配置
	loadEnvVarToStructField("RATE_LIMIT_FILL_INTERVAL", &Conf.RateLimit.FillInterval, int64(50))
	loadEnvVarToStructField("RATE_LIMIT_CAPACITY", &Conf.RateLimit.Capacity, int64(200))
}

// loadEnvVarToStructField 通用方法，用于从环境变量加载值到结构体的字段
//
// 参数:
//
//	envName: 环境变量的名称 (string)
//	fieldPtr: 指向结构体字段的指针 (any)
//	defaultValue: 如果环境变量不存在时使用的默认值 (any)
//
// 注意:
//
//	fieldPtr 必须是指向可设置的结构体字段的指针。
//	defaultValue 的类型必须能够赋值给 fieldPtr 指向的字段。
func loadEnvVarToStructField(envName string, fieldPtr any, defaultValue any) {
	envValue := os.Getenv(envName)
	if envValue != "" {
		// 获取 fieldPtr 的 Value 和 Type
		value := reflect.ValueOf(fieldPtr)
		if value.Kind() != reflect.Ptr || value.IsNil() {
			panic("fieldPtr must be a non-nil pointer")
		}
		field := value.Elem()
		if !field.CanSet() {
			panic("fieldPtr points to an unexported or unaddressable field")
		}

		// 根据字段类型尝试转换环境变量的值并设置
		switch field.Kind() {
		case reflect.String:
			field.SetString(envValue)
		// 可以添加更多类型转换，例如 int, bool 等
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if intValue, err := strconv.ParseInt(envValue, 10, field.Type().Bits()); err == nil {
				field.SetInt(intValue)
			} else {
				println("Warning: cannot convert environment variable '" + envName + "' value '" + envValue + "' to integer for field. Using default.")
				field.Set(reflect.ValueOf(defaultValue))
			}
		case reflect.Bool:
			if boolValue, err := strconv.ParseBool(envValue); err == nil {
				field.SetBool(boolValue)
			} else {
				println("Warning: cannot convert environment variable '" + envName + "' value '" + envValue + "' to boolean for field. Using default.")
				field.Set(reflect.ValueOf(defaultValue))
			}
		default:
			// 对于其他类型，直接尝试使用字符串赋值 (如果适用)
			if field.Type().Kind() == reflect.String {
				field.SetString(envValue)
			} else {
				println("Warning: cannot automatically convert environment variable '" + envName + "' for field of type " + field.Type().String() + ". Using default.")
				field.Set(reflect.ValueOf(defaultValue))
			}
		}
	} else {
		// 如果环境变量为空，则使用默认值
		value := reflect.ValueOf(fieldPtr)
		if value.Kind() != reflect.Ptr || value.IsNil() {
			panic("fieldPtr must be a non-nil pointer")
		}
		field := value.Elem()
		if field.CanSet() {
			// 需要检查 defaultValue 的类型是否可以赋值给 field
			if reflect.TypeOf(defaultValue).AssignableTo(field.Type()) {
				field.Set(reflect.ValueOf(defaultValue))
			} else {
				println("Error: default value type is not assignable to field type for '" + envName + "'.")
			}
		}
	}
}
