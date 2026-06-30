// @title           SCM Core API
// @version         0.1.0
// @description     ERP Supply Chain Core Service API
// @BasePath        /
package main

import (
	"context"
	"golangpdf/config"
	_ "golangpdf/docs"
	promotionrequest "golangpdf/internal/promotionRequest"
	"golangpdf/pkg/database"
	"golangpdf/server"

	"github.com/rs/zerolog/log"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml", "env.yaml")
	if err != nil {
		log.Fatal().Err(err).Msg("failed to load config")
	}

	ctx := context.Background()

	db, err := database.Connect(ctx, cfg.Database)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to database")
	}
	defer db.Close()

	promoReqModule := promotionrequest.NewModule(db, cfg)

	router := server.RegisterRoutes(cfg, promoReqModule)
	srv := server.NewServer(cfg, router)

	if err := server.Run(ctx, srv); err != nil {
		log.Fatal().Err(err).Msg("server error")
	}
}
