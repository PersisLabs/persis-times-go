package persistimes

// QiblaEventResult: port QiblaEventResult (persis_times/lib/src/model/qibla/qibla_event_result.dart). Satu peristiwa
// rashdul kiblat / antipoda Ka'bah.
type QiblaEventResult struct {
	Jd        float64 `json:"jd"`
	JamDes    float64 `json:"jamDes"`
	Tinggi    float64 `json:"tinggi"`
	Deklinasi float64 `json:"deklinasi"`
}
