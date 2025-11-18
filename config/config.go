package config

func NewConfig() Config {
	return Config{
		Server:   ServerConfig{},
		Logger:   LoggerConfig{},
		Postgres: PostgresConfig{},
		Swagger:  SwaggerConfig{},
	}
}

type Config struct {
	Server   ServerConfig
	Logger   LoggerConfig
	Postgres PostgresConfig
	Swagger  SwaggerConfig
}

type ServerConfig struct {
	ExposeMetrics bool   `env:"SERVER_EXPOSE_METRICS" envDefault:"true"`
	Host          string `env:"HTTP_HOST" envDefault:"localhost"`
	Port          string `env:"HTTP_PORT" envDefault:"8080"`
}

type LoggerConfig struct {
	Level    string `env:"LOG_LEVEL" envDefault:"info"`
	Encoding string `env:"LOG_ENCODING" envDefault:"json"`
}

type PostgresConfig struct {
	Database string `env:"POSTGRES_DB" envDefault:"testdb"`
	Host     string `env:"POSTGRES_HOST" envDefault:"localhost"`
	User     string `env:"POSTGRES_USER" envDefault:"postgres"`
	Password string `env:"POSTGRES_PASSWORD" envDefault:"postgres"`
	Port     string `env:"POSTGRES_PORT" envDefault:"5432"`
	SSLMode  string `env:"POSTGRES_SSL_MODE" envDefault:"disable"`
}

type SwaggerConfig struct {
	StackPort string `env:"STACK_PORT" envDefault:"8080"`
}
