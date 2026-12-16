package main

import (
	"bytes"
	"flag"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/prometheus/common/expfmt"

	"github.com/raidyn-ai/jetson_exporter/internal/fixture"
)

var update = flag.Bool("update", false, "rewrite testdata/golden")

type fixedGPU float64

func (f fixedGPU) Utilization() (float64, error) { return float64(f), nil }

var quiet = slog.New(slog.NewTextHandler(io.Discard, nil))

// exposition gathers reg and renders it as text, without the families whose values change between runs.
func exposition(t *testing.T, fsysPath string) []byte {
	t.Helper()
	fsys, err := fixture.Load(fsysPath)
	if err != nil {
		t.Fatal(err)
	}
	families, err := newRegistry(fsys, fixedGPU(50), quiet).Gather()
	if err != nil {
		t.Fatalf("gather: %v", err)
	}
	var buf bytes.Buffer
	enc := expfmt.NewEncoder(&buf, expfmt.NewFormat(expfmt.TypeTextPlain))
	for _, f := range families {
		switch f.GetName() {
		case "jetson_collector_duration_seconds", "jetson_exporter_build_info":
			continue
		}
		if err := enc.Encode(f); err != nil {
			t.Fatal(err)
		}
	}
	return buf.Bytes()
}

func TestGolden(t *testing.T) {
	paths, _ := filepath.Glob("../../testdata/fixtures/*.txtar")
	for _, path := range paths {
		name := strings.TrimSuffix(filepath.Base(path), ".txtar")
		if strings.HasPrefix(name, "synthetic") {
			continue
		}
		t.Run(name, func(t *testing.T) {
			got := exposition(t, path)
			golden := filepath.Join("../../testdata/golden", name+".prom")
			if *update {
				if err := os.WriteFile(golden, got, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("%v (run with -update to create it)", err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("output differs from %s; run with -update and review the diff\n%s", golden, got)
			}
		})
	}
}

func TestNonJetsonServesOnlyBuildInfo(t *testing.T) {
	families, err := newRegistry(fstest.MapFS{}, fixedGPU(50), quiet).Gather()
	if err != nil {
		t.Fatal(err)
	}
	if len(families) != 1 || families[0].GetName() != "jetson_exporter_build_info" {
		var names []string
		for _, f := range families {
			names = append(names, f.GetName())
		}
		t.Errorf("families = %v, want only jetson_exporter_build_info", names)
	}
}

func TestGatherHasNoErrors(t *testing.T) {
	exposition(t, "../../testdata/fixtures/synthetic-edge-cases.txtar")
}

func TestConcurrentGathers(t *testing.T) {
	fsys, err := fixture.Load("../../testdata/fixtures/agx-thor-devkit-r38.2.1.txtar")
	if err != nil {
		t.Fatal(err)
	}
	reg := newRegistry(fsys, failingGPU{}, quiet)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := reg.Gather(); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
}

type failingGPU struct{}

func (failingGPU) Utilization() (float64, error) { return 0, io.ErrUnexpectedEOF }

// With --path.root=/host (the container), JetPack's absolute /etc/nvpmodel.conf symlink must resolve under /host.
func TestPathRootResolvesAbsoluteSymlinks(t *testing.T) {
	root := t.TempDir()
	write := func(name, content string) {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("sys/firmware/devicetree/base/compatible", "nvidia,p3834-0008\x00nvidia,tegra264\x00")
	write("sys/firmware/devicetree/base/model", "NVIDIA Jetson AGX Thor Developer Kit\x00")
	write("var/lib/nvpmodel/status", "pmode:0001\n")
	write("etc/nvpmodel/nvpmodel_p3834_0008.conf", "< POWER_MODEL ID=1 NAME=120W >\n")
	if err := os.Symlink("/etc/nvpmodel/nvpmodel_p3834_0008.conf", filepath.Join(root, "etc/nvpmodel.conf")); err != nil {
		t.Fatal(err)
	}
	families, err := newRegistry(openRoot(root), nil, quiet).Gather()
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range families {
		if f.GetName() == "jetson_power_mode_info" {
			if got := f.GetMetric()[0].GetLabel()[0].GetValue(); got != "120W" {
				t.Fatalf("mode = %q, want 120W", got)
			}
			return
		}
	}
	t.Fatal("no jetson_power_mode_info")
}
