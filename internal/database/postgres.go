package database

import (
	"fmt"
	"log"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/samber/do/v2"

	"github.com/TechBuilder-360/Rental-API/ent"
	"github.com/TechBuilder-360/Rental-API/internal/config"

	_ "github.com/lib/pq"
)

type postgresConfig struct {
	URL             string        `env:"DATABASE_URL"`
	Host            string        `env:"DATABASE_HOST"`
	Port            int           `env:"DATABASE_PORT"`
	User            string        `env:"DATABASE_USER"`
	Password        string        `env:"DATABASE_PASSWORD"`
	Pass            string        `env:"DATABASE_PASS"`
	DBName          string        `env:"DATABASE_NAME"`
	SSLMode         string        `env:"DATABASE_SSL_MODE"`
	MaxOpenConns    int           `env:"DATABASE_MAX_OPEN_CONNS"`
	MaxIdleConns    int           `env:"DATABASE_MAX_IDLE_CONNS"`
	ConnMaxLifetime time.Duration `env:"DATABASE_CONN_MAX_LIFETIME"`
}

var dbInstance *ent.Client

func initializeDB() error {
	conf := &postgresConfig{
		Port:            5432,
		SSLMode:         "disable",
		MaxOpenConns:    10,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
	}
	config.Load(conf)

	if conf.Password == "" {
		conf.Password = conf.Pass
	}

	uri := fmt.Sprintf("host=%s port=%d user=%s dbname=%s password=%s sslmode=%s", conf.Host, conf.Port, conf.User, conf.DBName, conf.Password, conf.SSLMode)
	if conf.URL != "" {
		uri = conf.URL
	}

	client, err := ent.Open("postgres", uri)
	if err != nil {
		log.Panicf("failed opening connection to postgres: %v", err)
		return err
	}

	dbInstance = client

	// hook.RegisterHooks(client)

	return nil
}

func NewClient(i do.Injector) (*ent.Client, error) {
	if dbInstance == nil {
		err := initializeDB()
		if err != nil {
			return nil, err
		}
	}

	return dbInstance, nil
}

func DBInstance() *ent.Client {
	return dbInstance
}
