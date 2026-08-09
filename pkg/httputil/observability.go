package httputil

import (
	"net/http"
)

type wrapper struct {
	//semConvMetricRegistry *metrics.SemConvMetricsRegistry
	rt http.RoundTripper
}

func newObservabilityRoundTripper(rt http.RoundTripper) http.RoundTripper {
	return &wrapper{
		rt: rt,
	}
}

func (t *wrapper) RoundTrip(req *http.Request) (*http.Response, error) {

	response, err := t.rt.RoundTrip(req)

	return response, err
}
