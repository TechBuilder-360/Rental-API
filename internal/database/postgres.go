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
	Host            string        `env:"DB_HOST"`
	Port            int           `env:"DB_PORT,required"`
	User            string        `env:"DB_USER,required"`
	Password        string        `env:"DB_PASSWORD"`
	DBName          string        `env:"DB_NAME,required"`
	SSLMode         string        `env:"DB_SSL_MODE,default=disable"`
	MaxOpenConns    int           `env:"DB_MAX_OPEN_CONNS,default=10"`
	MaxIdleConns    int           `env:"DB_MAX_IDLE_CONNS,default=5"`
	ConnMaxLifetime time.Duration `env:"DB_CONN_MAX_LIFETIME,default=5m"`
}

var dbInstance *ent.Client

func initializeDB() {
	conf := &postgresConfig{}
	config.Load(conf)

	uri := fmt.Sprintf("host=%s port=%d user=%s dbname=%s password=%s sslmode=%s", conf.Host, conf.Port, conf.User, conf.DBName, conf.Password, conf.SSLMode)
	client, err := ent.Open("postgres", uri)
	if err != nil {
		log.Panicf("failed opening connection to postgres: %v", err)
	}

	dbInstance = client

	// hook.RegisterHooks(client)
}

func NewClient(i do.Injector) (*ent.Client, error) {
	if dbInstance == nil {
		initializeDB()
	}

	return dbInstance, nil
}

func DBInstance() *ent.Client {
	return dbInstance
}
