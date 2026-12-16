package nvml

import (
	"errors"
	"testing"
)

func TestMissingLibraryIsUnavailable(t *testing.T) {
	n := newWithLibrary("libnvidia-ml-does-not-exist.so.1")
	for i := 0; i < 2; i++ { // the failure is remembered, not retried
		if _, err := n.Utilization(); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("call %d: want ErrUnavailable, got %v", i, err)
		}
	}
}
