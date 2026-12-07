package main

import (
	"context"
	"os"

	"github.com/rs/zerolog/log"

	"github.com/AlexHeadGU/catalog-service/internal/app/config"
	hcategory "github.com/AlexHeadGU/catalog-service/internal/app/handler/http/category"
	rhealth "github.com/AlexHeadGU/catalog-service/internal/app/handler/http/health"
	hproduct "github.com/AlexHeadGU/catalog-service/internal/app/handler/http/product"
	rprocessor "github.com/AlexHeadGU/catalog-service/internal/app/processor/http"
	pcategory "github.com/AlexHeadGU/catalog-service/internal/app/repository/category"
	rcpostgres "github.com/AlexHeadGU/catalog-service/internal/app/repository/conn/postgres"
	pproduct "github.com/AlexHeadGU/catalog-service/internal/app/repository/product"
	scategory "github.com/AlexHeadGU/catalog-service/internal/app/service/category"
	sproduct "github.com/AlexHeadGU/catalog-service/internal/app/service/product"
)

func main() {
	ctx := context.Background()
	config.Load(config.LoadArgs{
		Output:          os.Stdout,
		EnableSimpleLog: true,
	})
	cfg := config.Root

	pgClient, err := rcpostgres.NewClient(ctx, cfg.Repository.Postgres)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to PostgreSQL")
	}

	oldVer, newVer, err := pgClient.Migrate(ctx)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to run migrations")
	}
	if oldVer != newVer {
		log.Info().Int64("old_version", oldVer).Int64("new_version", newVer).Msg("Database migrated")
	} else {
		log.Info().Int64("version", newVer).Msg("Database is up to date")
	}

	// Репозитории
	categoryRepo := pcategory.NewRepoFromPostgres(pgClient)
	productRepo := pproduct.NewRepoFromPostgres(pgClient)

	// Сервисы
	categorySvc := scategory.NewService(categoryRepo, productRepo)
	productSvc := sproduct.NewService(productRepo, categoryRepo)

	// Хендлеры
	hHealth := rhealth.NewHandler()
	hCategory := hcategory.NewHandler(categorySvc)
	hProduct := hproduct.NewHandler(productSvc)

	// HTTP-сервер
	httpServer := rprocessor.NewHTTP(hHealth, hCategory, hProduct, cfg.Processor.WebServer)
	if err := httpServer.Serve(); err != nil {
		log.Fatal().Err(err).Msg("HTTP server failed")
	}
}
