package metrics

import (
	"strings"

	"github.com/prometheus/client_golang/prometheus"
)

type gaugeSample struct {
	labels []string
	value  float64
}

// replaceSeries sets every sample, then deletes the series of prev that are
// absent from samples. Unlike Reset, a scrape never sees the vector empty.
func replaceSeries(vec *prometheus.GaugeVec, prev map[string][]string, samples []gaugeSample) map[string][]string {
	cur := make(map[string][]string, len(samples))
	for _, s := range samples {
		vec.WithLabelValues(s.labels...).Set(s.value)
		cur[strings.Join(s.labels, "\x00")] = s.labels
	}
	for key, labels := range prev {
		if _, ok := cur[key]; !ok {
			vec.DeleteLabelValues(labels...)
		}
	}
	return cur
}
