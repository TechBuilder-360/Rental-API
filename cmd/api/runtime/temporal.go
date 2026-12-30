package runtime

import (
	"crypto/tls"

	"github.com/TechBuilder-360/Rental-API/internal/config"
	"github.com/TechBuilder-360/Rental-API/pkg/log"
	"github.com/samber/do/v2"
	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

type teporalConfig struct {
	TemporalURL       string `env:"TEMPORAL_URL"`
	TemporalWorker    string `env:"TEMPORAL_WORKER"`
	TemporalNamespace string `env:"TEMPORAL_NAMESPACE"`
	TemporalAPIKey    string `env:"TEMPORAL_API_KEY"`
	TemporalUseTTL    bool   `env:"TEMPORAL_USE_TTL"`
}

func initializeTemporal(i do.Injector) {
	cfg := teporalConfig{}
	config.Load(&cfg)

	var c client.Client
	var w worker.Worker
	var err error

	clientOptions := client.Options{
		HostPort:  cfg.TemporalURL,
		Namespace: cfg.TemporalNamespace,
	}

	if cfg.TemporalUseTTL {
		clientOptions.ConnectionOptions = client.ConnectionOptions{TLS: &tls.Config{InsecureSkipVerify: true}}
		clientOptions.Credentials = client.NewAPIKeyStaticCredentials(cfg.TemporalAPIKey)
	}

	c, err = client.Dial(clientOptions)
	if err != nil {
		log.WithError(err).Warning("Unable to create temporal client; skipping worker")
	} else {
		w = worker.New(c, cfg.TemporalWorker, worker.Options{})
		// Start the worker in a goroutine so it doesn't block initialization.
		go func() {
			if err := w.Run(worker.InterruptCh()); err != nil {
				log.WithError(err).Warning("Unable to start temporal worker")
			}
		}()
	}

	// Register Temporal client on DI
	do.Provide(i, func(injector do.Injector) (client.Client, error) {
		return c, nil
	})

	// Register Worker on DI
	do.Provide(i, func(injector do.Injector) (worker.Worker, error) {
		return w, nil
	})
}
