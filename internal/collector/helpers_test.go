package collector

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"

	"github.com/raidyn-ai/jetson_exporter/internal/fixture"
)

const (
	agxOrin   = "agx-orin-r36.4.3"
	thor      = "agx-thor-devkit-r38.2.1"
	orinNano  = "orin-nano-r39.2.2"
	synthetic = "synthetic-edge-cases"
)

// newTestCollector loads testdata/fixtures/<name>.txtar; it skips the test when that fixture hasn't been captured yet.
func newTestCollector(t *testing.T, name string, gpu GPUUtilizer) *JetsonCollector {
	t.Helper()
	path := filepath.Join("..", "..", "testdata", "fixtures", name+".txtar")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Skipf("fixture %s not captured yet", name)
	}
	fsys, err := fixture.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	return New(Config{FS: fsys, GPU: gpu, Logger: slog.New(slog.NewTextHandler(io.Discard, nil))})
}

// assertMetrics compares the named metric families with the expected exposition text (HELP/TYPE lines included).
func assertMetrics(t *testing.T, c prometheus.Collector, expected string, names ...string) {
	t.Helper()
	if err := testutil.CollectAndCompare(c, strings.NewReader(expected), names...); err != nil {
		t.Error(err)
	}
}

// sample returns the value of the single series of name whose labels include want, and whether there is one.
func sample(t *testing.T, c prometheus.Collector, name string, want map[string]string) (float64, bool) {
	t.Helper()
	reg := prometheus.NewPedanticRegistry()
	reg.MustRegister(c)
	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("gather: %v", err)
	}
	for _, f := range families {
		if f.GetName() != name {
			continue
		}
	next:
		for _, m := range f.GetMetric() {
			labels := map[string]string{}
			for _, l := range m.GetLabel() {
				labels[l.GetName()] = l.GetValue()
			}
			for k, v := range want {
				if labels[k] != v {
					continue next
				}
			}
			if m.GetGauge() != nil {
				return m.GetGauge().GetValue(), true
			}
			return m.GetUntyped().GetValue(), true
		}
	}
	return 0, false
}

// count returns how many series of name there are.
func count(t *testing.T, c prometheus.Collector, name string) int {
	t.Helper()
	return testutil.CollectAndCount(c, name)
}
