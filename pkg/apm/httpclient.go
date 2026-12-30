package apm

import (
	"net/http"

	"github.com/TechBuilder-360/Rental-API/pkg/apm/sentry"
	"github.com/go-resty/resty/v2"
)

func instrumentedRoundTripper() http.RoundTripper {
	return sentry.ClientOpt().HTTPTransport
}

func HTTPClient() *resty.Client {
	return resty.New().SetTransport(instrumentedRoundTripper())
}
