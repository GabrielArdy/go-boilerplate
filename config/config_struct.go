package config

type Config struct {
	App      App      `mapstructure:"app"`
	Server   Server   `mapstructure:"server"`
	Postgres Postgres `mapstructure:"postgres"`
	Redis    Redis    `mapstructure:"redis"`
	JWT      JWT      `mapstructure:"jwt"`
	Log      Log      `mapstructure:"log"`
	CORS     CORS     `mapstructure:"cors"`
}

type App struct {
	Name    string `mapstructure:"name"`
	Version string `mapstructure:"version"`
}

type Server struct {
	Port int `mapstructure:"port"`
}

type Postgres struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Database string `mapstructure:"database"`
	SSLMode  string `mapstructure:"sslmode"`
}

type Redis struct {
	Nodes []string `mapstructure:"nodes"`
	DB    int      `mapstructure:"db"`
}

type JWT struct {
	Secret            string `mapstructure:"secret"`
	AccessExpiration  int    `mapstructure:"access-expiration"`
	RefreshExpiration int    `mapstructure:"refresh-expiration"`
}

type Log struct {
	Level string `mapstructure:"level"`
}

type CORS struct {
	AllowOrigins     []string `mapstructure:"allow-origins"`
	AllowMethods     []string `mapstructure:"allow-methods"`
	AllowHeaders     []string `mapstructure:"allow-headers"`
	AllowCredentials bool     `mapstructure:"allow-credentials"`
	MaxAge           int      `mapstructure:"max-age"`
}

type Client struct {
}
