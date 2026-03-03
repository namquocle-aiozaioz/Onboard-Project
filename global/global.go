package global

import (
	"fmt"

	"github.com/onboard-project1/internal/configs"
	"github.com/onboard-project1/internal/router"
	"github.com/onboard-project1/pkg/database"
	"github.com/onboard-project1/pkg/logger"
	"github.com/rs/zerolog/log"
)

func Run() {
	cfg, err := configs.LoadConfig()
	if err != nil {
		log.Fatal().Err(err).Msg("load config failed")
	}

	logger.Init(&cfg.Logger)

	db, err := database.NewPostgres(&cfg.Database)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("db connect failed")
	}

	r := router.SetupRouter(db)

	addr := fmt.Sprintf(":%d", cfg.Connection.Port)

	logger.Log.Info().Msgf("server started at %s", addr)

	if err := r.Run(addr); err != nil {
		logger.Log.Fatal().Err(err).Msg("server failed")
	}
}
