package persistimes

// SalatValue: port SalatValue (persis_times/lib/src/model/salat/salat_value.dart).
//
// Time: jam desimal waktu lokal; nil bila tidak ada waktu.
type SalatValue struct {
	Time   *float64    `json:"time"`
	Status SalatStatus `json:"status"`
}

// IsNormal: true bila Status == SalatStatusNormal.
func (v SalatValue) IsNormal() bool {
	return v.Status == SalatStatusNormal
}
