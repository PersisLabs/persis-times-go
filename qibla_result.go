package persistimes

// QiblaResult: port QiblaResult (persis_times/lib/src/model/qibla/qibla_result.dart). Bayangan1/Bayangan2 nil bila
// bayangan kiblat tidak terjadi pada hari itu.
type QiblaResult struct {
	ArahSpherical    float64          `json:"arahSpherical"`
	ArahEllipsoid    float64          `json:"arahEllipsoid"`
	ArahVincenty     float64          `json:"arahVincenty"`
	JarakSphericalKm float64          `json:"jarakSphericalKm"`
	JarakEllipsoidKm float64          `json:"jarakEllipsoidKm"`
	JarakVincentyKm  float64          `json:"jarakVincentyKm"`
	Bayangan1        *float64         `json:"bayangan1"`
	Bayangan2        *float64         `json:"bayangan2"`
	Rashdul1         QiblaEventResult `json:"rashdul1"`
	Rashdul2         QiblaEventResult `json:"rashdul2"`
	Antipoda1        QiblaEventResult `json:"antipoda1"`
	Antipoda2        QiblaEventResult `json:"antipoda2"`
}
