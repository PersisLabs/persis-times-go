package persistimes

// VincentyResult: port VincentyResult (extras/vincenty.ts).
type VincentyResult struct {
	JarakMeter  float64 `json:"jarakMeter"`  // jarak geodesik (meter)
	JarakKm     float64 `json:"jarakKm"`     // jarak geodesik (km)
	AzimutAwal  float64 `json:"azimutAwal"`  // azimut awal di titik 1 menuju titik 2 (derajat dari utara)
	AzimutBalik float64 `json:"azimutBalik"` // azimut di titik 2 menuju titik 1 (derajat)
}
