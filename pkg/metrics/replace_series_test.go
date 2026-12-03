package metrics

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestReplaceSeriesKeepsCurrentAndDropsAbsent(t *testing.T) {
	vec := prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "g"}, []string{"id", "status"})
	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(vec)

	prev := replaceSeries(vec, nil, []gaugeSample{{[]string{"1", "queued"}, 2}, {[]string{"2", "queued"}, 2}})
	replaceSeries(vec, prev, []gaugeSample{{[]string{"1", "in_progress"}, 3}, {[]string{"2", "queued"}, 2}})

	mfs, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]float64{}
	for _, m := range mfs[0].GetMetric() {
		got[m.GetLabel()[0].GetValue()+"/"+m.GetLabel()[1].GetValue()] = m.GetGauge().GetValue()
	}
	want := map[string]float64{"1/in_progress": 3, "2/queued": 2}
	if len(got) != len(want) || got["1/in_progress"] != 3 || got["2/queued"] != 2 {
		t.Fatalf("got %v, want %v", got, want)
	}
}
