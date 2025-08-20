package config

import (
	"encoding/json"
	"strconv"
)

var (
	conf Config
)

// FlexInt is a custom type that can be unmarshaled from a JSON string or number.
type FlexInt int

// UnmarshalJSON implements the json.Unmarshaler interface to handle string-to-int conversion.
func (fi *FlexInt) UnmarshalJSON(b []byte) error {
	if len(b) > 1 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		i, err := strconv.Atoi(s)
		if err != nil {
			return err
		}
		*fi = FlexInt(i)
		return nil
	}

	var i int
	if err := json.Unmarshal(b, &i); err != nil {
		return err
	}
	*fi = FlexInt(i)
	return nil
}

type Apollo struct {
	Prefix  string `mapstructure:"prefix"`       //前缀
	AppID   string `mapstructure:"app_id"`       // 应用id
	Dynamic bool   `mapstructure:"dynamic"`      // 是否开启动态配置
	Cluster string `mapstructure:"cluster"`      // 不同的环境，cluster读取不同的配置
	Address string `mapstructure:"address"`      // apollo ip地址
	Secret  string `mapstructure:"secret"`       // apollo配置密钥
	Backup  string `mapstructure:"back_up_path"` // 备份地址
}

type LogConf struct {
	LogLevel     string `mapstructure:"level"`
	LogType      string `mapstructure:"type"`
	LogPath      string `mapstructure:"file_path"`
	PanicLogPath string `mapstructure:"panic_path"`
}

type FileConfig struct {
	Apollo       `mapstructure:"apollo"`
	LogConf      `mapstructure:"log"`
	StorageConf  `mapstructure:"storage"`
	CallbackConf `mapstructure:"callback"`
	Application  `mapstructure:"application"`
}

var FileCfg *FileConfig

type Common struct {
	DBSecretKey string
}

// Paths centralizes all path configurations
type Paths struct {
	SignPath      string `mapstructure:"signPath"`
	ApkToolPath   string `mapstructure:"apkToolPath"`
	BuildToolPath string `mapstructure:"buildToolPath"`
	WyToolPath    string `mapstructure:"wyToolPath"`
	AppPath       string `mapstructure:"appPath"`
	LogPath       string `mapstructure:"logPath"`
	ChannelApp    string `mapstructure:"channelApp"`
	ProjectPath   string `mapstructure:"projectPath"`
	ZSignPath     string `mapstructure:"zsignPath"`
}

type Application struct {
	HttpPort          string // http port
	GrpcPort          string
	Env               string // 环境信息，区分是dev，pre还是pro
	StatDbPool        bool
	IsNoticeSlowSql   bool
	SlowSqlTime       int
	Paths             Paths  `mapstructure:"paths"`
	EnvCmd            string `mapstructure:"envCmd"`
	FirmURL           string `mapstructure:"firmUrl"`
	Api               string `mapstructure:"api"`
	Secret            string `mapstructure:"secret"`
	PackApp           string `mapstructure:"packApp"`
	ResignCallbackURL string `mapstructure:"resignCallbackUrl"`
	PublicKey         string `mapstructure:"publicKey"`
}

type RedisConf struct {
	Host string
	Auth string
	DB   int
}

type MysqlConf struct {
	Address     string
	LogEnable   bool
	IdleConnect int
	MaxConnect  int
	MaxLifeTime int
}

type Encryption struct {
	AesIv  string
	AesKey string
}

type S3Conf struct {
	Endpoint  string `mapstructure:"endpoint"`
	Region    string `mapstructure:"region"`
	Bucket    string `mapstructure:"bucket"`
	AccessKey string `mapstructure:"accessKey"`
	SecretKey string `mapstructure:"secretKey"`
}

type OssConf struct {
	Endpoint        string
	Bucket          string
	AccessKeyID     string
	AccessKeySecret string
}

type StorageConf struct {
	Provider string  `mapstructure:"provider"`
	S3       S3Conf  `mapstructure:"s3"`
	Oss      OssConf `mapstructure:"oss"`
}

type CallbackConf struct {
	ProdResign      string `mapstructure:"prodResign"`
	PreResign       string `mapstructure:"preResign"`
	TestResign      string `mapstructure:"testResign"`
	SkgProdResign   string `mapstructure:"skgProdResign"`
	ProdResource    string `mapstructure:"prodResource"`
	PreResource     string `mapstructure:"preResource"`
	TestResource    string `mapstructure:"testResource"`
	SkgProdResource string `mapstructure:"skgProdResource"`
}

type Config struct {
	Common    Common
	App       Application
	RedisCore RedisConf
	Enc       Encryption //加密机配置
	Site      MysqlConf
	SiteSlave MysqlConf
	Storage   StorageConf
	Callback  CallbackConf
}

func GetFileConfig() FileConfig {
	return *FileCfg
}

func GetConfig() *Config {
	return &conf
}

func GetLogger() *LogConf {
	return &FileCfg.LogConf
}

func SetConfig(c *Config) {
	conf = *c
}
