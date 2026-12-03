package persistimes

// QiblaMoonYearlyEvent: port QiblaMoonYearlyEvent (persis_times/lib/src/model/qibla/qibla_moon_yearly_result.dart).
type QiblaMoonYearlyEvent struct {
	Tahun  int                `json:"tahun"`
	Events []QiblaEventResult `json:"events"`
}
