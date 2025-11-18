package main

import (
	"os"

	"github.com/MaksimTP/test/config"
	"github.com/MaksimTP/test/docs"
	"github.com/MaksimTP/test/internal/deps"
	"github.com/MaksimTP/test/internal/pgsql"
	"github.com/MaksimTP/test/internal/server"
	"github.com/MaksimTP/test/pkg/log"
	"github.com/caarlos0/env/v8"
	"github.com/joho/godotenv"
	"go.uber.org/zap"
)

func main() {
	log.Info("setting default timezone to UTC")
	if err := os.Setenv("TZ", "UTC"); err != nil {
		log.Fatal("failed to set UTC timezone", zap.Error(err))
	}

	log.Info("loading .env file")
	if err := godotenv.Load(); err != nil {
		log.Error("failed to load .env file", zap.Error(err))
	}

	log.Info("loading config")
	cfg := config.NewConfig()
	if err := env.Parse(&cfg); err != nil {
		log.Fatal("failed to parse .env to config")
	}

	log.SetLogEncoding(cfg.Logger.Encoding)
	log.SetLogLevel(cfg.Logger.Level)

	log.Info("creating pgsql connection")
	conn, err := pgsql.CreatePostgresConnection(cfg.Postgres)
	if err != nil {
		log.Fatal("failed to make pg connection", zap.Error(err))
	}

	log.Info("loading pgsql client")
	pg := pgsql.NewClient(conn)

	log.Info("running migrations")
	if err := pg.RunMigrations(); err != nil {
		log.Info("failed to run migrations", zap.Error(err))
	}

	log.Info("starting server")
	s := server.New(&server.Config{}, &deps.Deps{
		PG: pg,
	},
	)

	docs.SwaggerInfo.Host = cfg.Server.Host + ":" + cfg.Swagger.StackPort

	if err := s.App.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("failed to start server", zap.Error(err))
	}
}
