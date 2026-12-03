package persistimes

// Lokasi: port Lokasi (persis_times/lib/src/service/calendar_service.dart): titik acuan hisab MABIMS.
type Lokasi struct {
	GLat float64 `json:"gLat"`
	GLon float64 `json:"gLon"`
	TmZn float64 `json:"tmZn"`
}
