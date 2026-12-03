package persistimes

// TimeScale: skala waktu hasil JD (nilai = nama enum Dart).
type TimeScale string

const (
	// TimeScaleJdTD: Julian Day dalam Dynamical Time (TD).
	TimeScaleJdTD TimeScale = "jdTD"
	// TimeScaleJdUT: Julian Day dalam Universal Time (UT).
	TimeScaleJdUT TimeScale = "jdUT"
)
