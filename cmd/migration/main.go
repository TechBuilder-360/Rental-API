package main

import (
	"context"
	"os"

	"github.com/TechBuilder-360/Rental-API/cmd/migration/atlas"
	"github.com/TechBuilder-360/Rental-API/cmd/migration/seeders"
	"github.com/TechBuilder-360/Rental-API/internal/config"
	"github.com/TechBuilder-360/Rental-API/internal/database"
	"github.com/samber/do/v2"
	log "github.com/sirupsen/logrus"
)

var injector = do.New()

func initializeDI() {
	// provides Database connection
	// database initialization
	do.Provide(injector, database.NewClient)
}

func initLog() *log.Logger {
	l := log.New()
	l.SetFormatter(&log.JSONFormatter{})
	l.SetOutput(os.Stdout)
	l.SetLevel(log.InfoLevel)

	return l
}

func main() {
	l := initLog()
	config.LoadBaseConfiguration()

	ctx := context.Background()

	dbClient, err := database.NewClient(injector)
	if err != nil {
		l.WithError(err).Error("failed to connect to postgres for seeding")
		os.Exit(1)
	}
	defer dbClient.Close()

	// run ATLAS migration for database schema update
	atlas.AtlasMigration()

	l.Info("starting database seeder...")
	seeders.Seed(ctx, dbClient)
	l.Info("database seeding completed successfully")
}
