package persistimes

import (
	"math"
	"slices"
)

// GerhanaBulanPeta: port extras/gerhana-bulan-peta.ts (lunar_eclipse_map_service.dart, aplikasi PERSIS TIMES,
// lib/pages/gerhana_page/services/) — lingkaran kontak gerhana Bulan pada peta: batas wilayah tempat Bulan berada di
// atas ufuk pada saat tiap kontak (P1, U1, U2, Mx, U3, U4, P4).
//
// Java memakai MoonCalculator statis (bercache); di Go setiap pemanggilan ContactCircle membuat MoonCalculator
// sendiri sehingga aman dipakai dari beberapa goroutine.
type gerhanaBulanPeta struct{}

// GerhanaBulanPeta: lihat gerhanaBulanPeta.
var GerhanaBulanPeta gerhanaBulanPeta

var gerhanaBulanPetaContactKeys = [7]string{"p1", "u1", "u2", "mx", "u3", "u4", "p4"}

// GerhanaBulanPetaContactKeys: urutan kunci kontak (Java: K_CONTACT_KEYS). Salinan baru setiap pemanggilan.
func GerhanaBulanPetaContactKeys() []string {
	return slices.Clone(gerhanaBulanPetaContactKeys[:])
}

// GenerateSphericalCircle: lingkaran kecil berpusat (latDeg, lonDeg) dengan jari-jari sudut rhoDeg, steps + 1 titik
// (titik pertama = terakhir). Bujur dinormalkan ke [−180, 180). Default Dart: steps 360.
func (gerhanaBulanPeta) GenerateSphericalCircle(latDeg, lonDeg, rhoDeg float64, steps int) []TitikPeta {
	lat0 := (latDeg * math.Pi) / 180
	lon0 := (lonDeg * math.Pi) / 180
	rho := (rhoDeg * math.Pi) / 180
	pts := []TitikPeta{}

	for i := 0; i <= steps; i++ {
		bearing := (((float64(i) * 360) / float64(steps)) * math.Pi) / 180
		lat := math.Asin(math.Sin(lat0)*math.Cos(rho) +
			math.Cos(lat0)*math.Sin(rho)*math.Cos(bearing))
		lon := lon0 +
			math.Atan2(math.Sin(bearing)*math.Sin(rho)*math.Cos(lat0),
				math.Cos(rho)-math.Sin(lat0)*math.Sin(lat))
		lonOut := (lon * 180) / math.Pi
		lonOut = dartMod(lonOut+540, 360) - 180
		pts = append(pts, TitikPeta{Lat: (lat * 180) / math.Pi, Lon: lonOut})
	}
	return pts
}

// ContactCircle: lingkaran kontak pada JD (UT) jdUT: pusat = titik sub-Bulan, jari-jari = 90° − h0 dengan
// h0 = −34′ + 0,7275·HP (tinggi baku Bulan). Memakai MoonCalculator (Meeus). Default Dart: steps 720.
func (g gerhanaBulanPeta) ContactCircle(jdUT float64, steps int) []TitikPeta {
	var mc MoonCalculator
	var dt DynamicalTime
	deltaT := dt.DeltaT(jdUT)
	jde := jdUT + deltaT/86400.0

	ra := mc.MoonGeocentricRightAscension(jde, deltaT)
	dec := mc.MoonGeocentricDeclination(jde, deltaT)
	hp := mc.MoonEquatorialHorizontalParallax(jde, deltaT)
	gast := mc.Sn.GreenwichApparentSiderialTime(jde, deltaT)

	subLat := dec
	subLon := ra - gast
	subLon = dartMod(dartMod(subLon+180, 360)+360, 360) - 180

	h0 := -(34.0 / 60) + 0.7275*hp
	rho := 90 - h0

	return g.GenerateSphericalCircle(subLat, subLon, rho, steps)
}

// BuildContactCircles: bangun lingkaran untuk semua kontak (buildContactCircles). getJdUT(key) mengembalikan JD (UT)
// kontak itu atau nil/NaN bila tidak ada (mis. U2/U3 pada gerhana sebagian).
func (g gerhanaBulanPeta) BuildContactCircles(getJdUT func(key string) *float64) []ContactCircle {
	result := []ContactCircle{}
	for _, key := range gerhanaBulanPetaContactKeys {
		jdUT := getJdUT(key)
		if !isFiniteNum(jdUT) {
			continue
		}
		result = append(result, ContactCircle{Key: key, Points: g.ContactCircle(*jdUT, 720)})
	}
	return result
}

// SplitAtAntimeridian: pecah polyline di garis 180° (lompatan bujur > 180°) agar tidak ada garis yang melintang
// peta. circle kosong → panic (Java: IndexOutOfBoundsException).
func (gerhanaBulanPeta) SplitAtAntimeridian(circle []TitikPeta) [][]TitikPeta {
	segments := [][]TitikPeta{}
	current := []TitikPeta{circle[0]}
	for i := 1; i < len(circle); i++ {
		if math.Abs(circle[i].Lon-circle[i-1].Lon) > 180 {
			segments = append(segments, current)
			current = []TitikPeta{}
		}
		current = append(current, circle[i])
	}
	segments = append(segments, current)
	return segments
}
