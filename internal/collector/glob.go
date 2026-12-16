package collector

import (
	"io/fs"
	"regexp"
	"sort"
	"strconv"
)

var trailingNumber = regexp.MustCompile(`(\d+)$`)

// globNumeric is fs.Glob with names ending in a number sorted by that number, so thermal_zone2 comes before
// thermal_zone10 and "the first one wins" means the lowest-numbered device.
func globNumeric(fsys fs.FS, pattern string) ([]string, error) {
	paths, err := fs.Glob(fsys, pattern)
	if err != nil {
		return nil, err
	}
	num := func(p string) int {
		m := trailingNumber.FindString(p)
		n, _ := strconv.Atoi(m)
		return n
	}
	sort.SliceStable(paths, func(i, j int) bool { return num(paths[i]) < num(paths[j]) })
	return paths, nil
}
