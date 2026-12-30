package newrelic

import (
	"os"
	"time"

	"github.com/TechBuilder-360/Rental-API/internal/config"
	log "github.com/TechBuilder-360/Rental-API/pkg/log"
	"github.com/newrelic/go-agent/v3/newrelic"
	"github.com/sirupsen/logrus"
)

type relicConfig struct {
	NewRelicAppName string `env:"NEW_RELIC_APP_NAME"`
	NewRelicLicense string `env:"NEW_RELIC_LICENSE"`
}

func InitialiseNewRelic(l *logrus.Logger) {
	conf := &relicConfig{}
	config.Load(conf)

	app, err := newrelic.NewApplication(
		newrelic.ConfigAppName(conf.NewRelicAppName),
		newrelic.ConfigLicense(conf.NewRelicLicense),
		newrelic.ConfigAppLogForwardingEnabled(false),
		//nrlogrus.ConfigLogger(l),
		newrelic.ConfigAppLogEnabled(true),
		newrelic.ConfigAppLogForwardingEnabled(true),
		newrelic.ConfigAppLogDecoratingEnabled(true),
		newrelic.ConfigInfoLogger(os.Stdout),
		newrelic.ConfigDistributedTracerEnabled(true),
	)

	if err != nil {
		log.Error("%s", err.Error())
	}

	err = app.WaitForConnection(10 * time.Second)
	if err != nil {
		log.Error("%s", err.Error())
	}

}
