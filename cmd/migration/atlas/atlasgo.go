package atlas

import (
	"context"
	"fmt"
	"log"
	"net/url"
	"os"

	"ariga.io/atlas-go-sdk/atlasexec"
	"github.com/TechBuilder-360/Rental-API/internal/config"
)

const migrationsPath = "ent/migrate/migrations"

type dbConfig struct {
	DbURL      string `env:"DATABASE_URL"`
	DbName     string `env:"DATABASE_NAME"`
	DbUser     string `env:"DATABASE_USER"`
	DbPassword string `env:"DATABASE_PASSWORD"`
	DbHost     string `env:"DATABASE_HOST"`
	DbPort     uint   `env:"DATABASE_PORT"`
	DbSSLMode  string `env:"DATABASE_SSL_MODE"`
	DBSchema   string `env:"DATABASE_SCHEMA"`
}

func AtlasMigration() {
	conf := &dbConfig{
		DbSSLMode: "disable",
	}
	config.Load(conf)

	if _, err := os.Stat(migrationsPath); os.IsNotExist(err) {
		log.Fatalf("migrations directory %q does not exist; run `atlas migrate diff initial --env local` first", migrationsPath)
	}

	// Define the execution context, supplying a migration directory
	// and potentially an `atlas.hcl` configuration file using `atlasexec.WithHCL`.
	workdir, err := atlasexec.NewWorkingDir(
		atlasexec.WithMigrations(
			os.DirFS(migrationsPath),
		),
	)
	if err != nil {
		log.Fatalf("failed to load working directory: %v", err)
	}
	// atlasexec works on a temporary directory, so we need to close it
	defer workdir.Close()

	// Initialize the client.
	client, err := atlasexec.NewClient(workdir.Path(), "atlas")
	if err != nil {
		log.Fatalf("failed to initialize client: %v", err)
	}

	// Run `atlas migrate apply` on DB
	var uri string
	if conf.DbURL != "" {
		uri = conf.DbURL
	} else {
		u := &url.URL{
			Scheme:   "postgresql",
			User:     url.UserPassword(conf.DbUser, conf.DbPassword),
			Host:     fmt.Sprintf("%s:%d", conf.DbHost, conf.DbPort),
			Path:     conf.DbName,
			RawQuery: url.Values{"sslmode": {conf.DbSSLMode}}.Encode(),
		}
		uri = u.String()
	}

	migrationsDir := workdir.Path("migrations")
	dirURL := fmt.Sprintf("file://%s", migrationsDir)

	status, statusErr := client.MigrateStatus(context.Background(), &atlasexec.MigrateStatusParams{
		URL:             uri,
		DirURL:          dirURL,
		RevisionsSchema: conf.DBSchema,
	})
	if statusErr != nil {
		log.Printf("Atlas migration status check failed: %v", statusErr)
	} else {
		log.Printf("Atlas migration status: %s, current=%q, next=%q, pending=%d", status.Status, status.Current, status.Next, len(status.Pending))
	}

	res, err := client.MigrateApply(context.Background(), &atlasexec.MigrateApplyParams{
		URL:             uri,
		DirURL:          dirURL,
		AllowDirty:      true,
		RevisionsSchema: conf.DBSchema,
	})
	if err != nil {
		log.Fatalf("failed to apply migrations: %v", err)
	}

	if len(res.Applied) == 0 {
		log.Printf("No atlas migrations applied; database is already up to date")
	} else {
		log.Printf("Applied %d migrations\n", len(res.Applied))
	}
}
