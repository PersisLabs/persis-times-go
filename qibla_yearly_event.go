package persistimes

// QiblaYearlyEvent: port QiblaYearlyEvent (persis_times/lib/src/model/qibla/qibla_yearly_result.dart).
type QiblaYearlyEvent struct {
	Tahun  int              `json:"tahun"`
	Event1 QiblaEventResult `json:"event1"`
	Event2 QiblaEventResult `json:"event2"`
}
