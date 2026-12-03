package persistimes

// EclipseContact: kontak gerhana lokal: JD beserta azimut & altitude (persis_times helper_eclipse.dart).
// Nilai boleh nil.
type EclipseContact struct {
	Jd       *float64 `json:"jd"`
	Azimuth  *float64 `json:"azimuth"`
	Altitude *float64 `json:"altitude"`
}
