package runtime

import (
	redis "github.com/TechBuilder-360/Rental-API/internal/cache"
	"github.com/TechBuilder-360/Rental-API/internal/database"
	"github.com/samber/do/v2"
)

var injector = do.New()

func GetInjector() do.Injector {
	return injector
}

func InitializeDI() {
	// provides Database connection
	// database initialization
	do.Provide(injector, database.NewClient)

	// provides redis connection
	// redis initialization
	do.Provide(injector, redis.NewClient)

	// provides async queue client
	// do.Provide(injector, queue.NewClient)
	// provides Asynq server for background workers
	// do.Provide(injector, s.NewServer)

	// provides Server HTTP Engine
	// GO-GIN server
	do.Provide(injector, InitializeServer)

	// Initialize Temporal Worker
	initializeTemporal(injector)

	// Initialize Services
	initializeService(injector)
}
