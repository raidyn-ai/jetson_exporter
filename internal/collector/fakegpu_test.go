package collector

type fakeGPU struct {
	percent float64
	err     error
	calls   int
}

func (f *fakeGPU) Utilization() (float64, error) {
	f.calls++
	return f.percent, f.err
}
