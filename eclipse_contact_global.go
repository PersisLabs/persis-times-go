package persistimes

// EclipseContactGlobal: kontak gerhana global: JD (dan JD kedua), koordinat geografis, azimut & altitude.
type EclipseContactGlobal struct {
	Jd        *float64 `json:"jd"`
	Jd2       *float64 `json:"jd2"`
	Longitude *float64 `json:"longitude"`
	Latitude  *float64 `json:"latitude"`
	Azimuth   *float64 `json:"azimuth"`
	Altitude  *float64 `json:"altitude"`
}
