package persistimes

// QiblaDailyShadow: port QiblaDailyShadow (persis_times/lib/src/model/qibla/qibla_daily_result.dart).
type QiblaDailyShadow struct {
	Tanggal   string  `json:"tanggal"`
	Bayangan1 float64 `json:"bayangan1"`
	Bayangan2 float64 `json:"bayangan2"`
}
