// Package nvml reads the GPU utilisation from NVIDIA's management library, loaded at runtime without cgo.
//
// NVML is never kept open: an open NVML keeps a Thor GPU powered (about 9 W at idle). Every Utilization call
// initialises it, reads the value and shuts it down again.
package nvml

import (
	"errors"
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
)

// ErrUnavailable means the NVML library can't be loaded on this machine.
var ErrUnavailable = errors.New("nvml: library not available")

const library = "libnvidia-ml.so.1"

const success = 0 // NVML_SUCCESS

type utilization struct{ gpu, memory uint32 }

// NVML reads the utilisation of the first GPU. Its zero value is not usable: use New.
type NVML struct {
	library string

	mu      sync.Mutex
	loaded  bool
	loadErr error

	initV2       func() int32
	shutdown     func() int32
	handleByIdx  func(index uint32, device *uintptr) int32
	utilizations func(device uintptr, util *utilization) int32
}

// New returns an NVML that loads the library on first use.
func New() *NVML { return newWithLibrary(library) }

func newWithLibrary(name string) *NVML { return &NVML{library: name} }

func (n *NVML) load() error {
	if n.loaded {
		return n.loadErr
	}
	n.loaded = true
	handle, err := purego.Dlopen(n.library, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		n.loadErr = fmt.Errorf("%w: %v", ErrUnavailable, err)
		return n.loadErr
	}
	purego.RegisterLibFunc(&n.initV2, handle, "nvmlInit_v2")
	purego.RegisterLibFunc(&n.shutdown, handle, "nvmlShutdown")
	purego.RegisterLibFunc(&n.handleByIdx, handle, "nvmlDeviceGetHandleByIndex_v2")
	purego.RegisterLibFunc(&n.utilizations, handle, "nvmlDeviceGetUtilizationRates")
	return nil
}

// Utilization returns the GPU utilisation in percent, opening and closing NVML around the query.
func (n *NVML) Utilization() (float64, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if err := n.load(); err != nil {
		return 0, err
	}
	if rc := n.initV2(); rc != success {
		return 0, fmt.Errorf("nvml: nvmlInit_v2 returned %d", rc)
	}
	defer n.shutdown()
	var device uintptr
	if rc := n.handleByIdx(0, &device); rc != success {
		return 0, fmt.Errorf("nvml: nvmlDeviceGetHandleByIndex_v2 returned %d", rc)
	}
	var u utilization
	if rc := n.utilizations(device, &u); rc != success {
		return 0, fmt.Errorf("nvml: nvmlDeviceGetUtilizationRates returned %d", rc)
	}
	return float64(u.gpu), nil
}
