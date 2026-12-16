package collector

import (
	"io/fs"
	"regexp"
	"strings"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/raidyn-ai/jetson_exporter/internal/sysfs"
)

var infoDesc = prometheus.NewDesc(namespace+"_info", "Jetson board identity; always 1.",
	[]string{"model", "module", "soc", "l4t"}, nil)

var (
	exactModule = regexp.MustCompile(`^nvidia,(p\d{4}-\d{4})$`)
	anyModule   = regexp.MustCompile(`p\d{4}-\d{4}`)
	socEntry    = regexp.MustCompile(`^nvidia,(tegra\d+)$`)
	l4tRelease  = regexp.MustCompile(`^# R(\d+) \(release\), REVISION: ([\d.]+)`)
)

type boardCollector struct{ fsys fs.FS }

func newBoardCollector(fsys fs.FS) subCollector { return &boardCollector{fsys: fsys} }

func (b *boardCollector) name() string { return "board" }

func (b *boardCollector) update(ch chan<- prometheus.Metric) error {
	model, err := sysfs.ReadString(b.fsys, "sys/firmware/devicetree/base/model")
	if err != nil {
		return err
	}
	model = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r == 0 || r == '\n' {
			return -1
		}
		return r
	}, model))
	compatible, _ := sysfs.ReadString(b.fsys, compatiblePath)
	module, soc := parseCompatible(compatible)
	release, _ := sysfs.ReadString(b.fsys, "etc/nv_tegra_release")
	ch <- prometheus.MustNewConstMetric(infoDesc, prometheus.GaugeValue, 1, model, module, soc, parseL4T(release))
	return nil
}

// parseCompatible finds the module part number (e.g. p3767-0005) and the SoC (e.g. tegra234) in the device tree's
// compatible list. A list without a plain module entry yields the part after the last "+" of its first entry.
func parseCompatible(compatible string) (module, soc string) {
	entries := splitList(compatible)
	for _, e := range entries {
		if m := exactModule.FindStringSubmatch(e); m != nil && module == "" {
			module = m[1]
		}
		if m := socEntry.FindStringSubmatch(e); m != nil && soc == "" {
			soc = m[1]
		}
	}
	if module == "" && len(entries) > 0 {
		first := entries[0]
		if i := strings.LastIndex(first, "+"); i >= 0 {
			first = first[i+1:]
		}
		module = anyModule.FindString(first)
	}
	return module, soc
}

// parseL4T turns "# R39 (release), REVISION: 2.2, ..." into "39.2.2".
func parseL4T(release string) string {
	m := l4tRelease.FindStringSubmatch(release)
	if m == nil {
		return ""
	}
	return m[1] + "." + strings.TrimSuffix(m[2], ".")
}
