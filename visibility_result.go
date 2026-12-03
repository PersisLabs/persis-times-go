package persistimes

// VisibilityResult: port VisibilityResult (extras/visibility-engine.ts). Titik peta LatLon TS ([lat, lon]) =
// []float64 dua elemen.
type VisibilityResult struct {
	// Polygons: indeks 0..n−1 = zona kriteria (urutan ambang), indeks terakhir = zona merah; poligon kosong = zona
	// tidak ada.
	Polygons [][][]float64 `json:"polygons"`
	// AltitudeLines: garis ketinggian 0..5° (sudah dihaluskan); kosong bila < 2 titik.
	AltitudeLines  [][][]float64 `json:"altitudeLines"`
	Sunset00UTLine [][]float64   `json:"sunset00UTLine"` // garis ghurub = 00:00 UT (hanya IR Turki/KHGT)
	// FirstVisibleCoord: titik paling timur zona visibel (hanya IR Turki/KHGT), atau nil.
	FirstVisibleCoord *TitikPeta     `json:"firstVisibleCoord"`
	Info              VisibilityInfo `json:"info"` // info ijtimak, tanggal hitung, dan fajar NZ
}
