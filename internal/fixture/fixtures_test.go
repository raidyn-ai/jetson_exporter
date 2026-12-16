package fixture

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"golang.org/x/tools/txtar"
)

// Fixtures are published with the repository: they must hold only what the exporter reads, and nothing that names a
// device, a site or a person. IPv4 addresses are always rejected. Names are specific to whoever records fixtures, so
// they come from the FIXTURE_DENY environment variable, a regular expression such as `host-a|site-b`.
const ipv4 = `\b\d{1,3}\.\d{1,3}\.\d{1,3}\.\d{1,3}\b`

func denyPattern(extra string) (*regexp.Regexp, error) {
	if extra == "" {
		return regexp.Compile(ipv4)
	}
	return regexp.Compile(ipv4 + `|(?:` + extra + `)`)
}

func TestFixturesArePublishable(t *testing.T) {
	private, err := denyPattern(os.Getenv("FIXTURE_DENY"))
	if err != nil {
		t.Fatalf("FIXTURE_DENY: %v", err)
	}
	paths, _ := filepath.Glob("../../testdata/fixtures/*.txtar")
	if len(paths) == 0 {
		t.Fatal("no fixtures in testdata/fixtures")
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range txtar.Parse(data).Files {
				if filepath.Base(f.Name) == "serial-number" {
					t.Errorf("member %s holds a serial number", f.Name)
				}
				if m := private.FindString(f.Name + "\n" + string(f.Data)); m != "" {
					t.Errorf("member %s contains %q", f.Name, m)
				}
			}
			fsys, err := Load(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, required := range []string{"etc/nv_tegra_release", "sys/firmware/devicetree/base/compatible"} {
				if _, err := fs.Stat(fsys, required); err != nil {
					t.Errorf("missing %s", required)
				}
			}
		})
	}
}
