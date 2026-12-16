// Command jetson_exporter serves NVIDIA Jetson hardware metrics for Prometheus.
package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"

	"github.com/prometheus/client_golang/prometheus"
	versioncollector "github.com/prometheus/client_golang/prometheus/collectors/version"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/common/version"

	"github.com/raidyn-ai/jetson_exporter/internal/collector"
	"github.com/raidyn-ai/jetson_exporter/internal/nvml"
	"github.com/raidyn-ai/jetson_exporter/internal/rootfs"
)

const name = "jetson_exporter"

func main() {
	var (
		listen      = flag.String("web.listen-address", ":10065", "address to serve metrics on")
		metricsPath = flag.String("web.telemetry-path", "/metrics", "path to serve metrics under")
		root        = flag.String("path.root", "/", "root of the Jetson's filesystem (e.g. /host in a container)")
		logLevel    = flag.String("log.level", "info", "debug, info, warn or error")
		showVersion = flag.Bool("version", false, "print the version and exit")
	)
	flag.Parse()
	if *showVersion {
		fmt.Println(version.Print(name))
		return
	}

	var level slog.Level
	if err := level.UnmarshalText([]byte(*logLevel)); err != nil {
		fmt.Fprintf(os.Stderr, "invalid --log.level %q\n", *logLevel)
		os.Exit(2)
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))

	reg := newRegistry(openRoot(*root), nvml.New(), log)
	http.Handle(*metricsPath, promhttp.HandlerFor(reg, promhttp.HandlerOpts{ErrorLog: slog.NewLogLogger(log.Handler(), slog.LevelError)}))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprintf(w, "<html><body><a href=%q>%s</a></body></html>\n", *metricsPath, *metricsPath)
	})
	log.Info("starting", "version", version.Version, "address", *listen, "root", *root)
	if err := http.ListenAndServe(*listen, nil); err != nil {
		log.Error("server stopped", "err", err)
		os.Exit(1)
	}
}

// newRegistry always registers the build info; the Jetson metrics only when fsys is a Jetson.
func newRegistry(fsys fs.FS, gpu collector.GPUUtilizer, log *slog.Logger) *prometheus.Registry {
	reg := prometheus.NewRegistry()
	reg.MustRegister(versioncollector.NewCollector(name))
	if !collector.IsJetson(fsys) {
		log.Warn("not a Jetson: serving build info only")
		return reg
	}
	reg.MustRegister(collector.New(collector.Config{FS: fsys, GPU: gpu, Logger: log}))
	return reg
}

// openRoot returns the filesystem the collectors read. rootfs, not os.DirFS: it reads sysfs without Go's poller (an
// EAGAIN thermal zone would otherwise hang a scrape) and resolves absolute symlinks under a root like /host.
func openRoot(root string) fs.FS {
	return rootfs.New(root)
}
