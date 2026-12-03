package persistimes

import "fmt"

// KastnerMode: port enum KastnerMode (extras/kastner.ts): mode pengamatan.
type KastnerMode string

const (
	KastnerModeKasatMata KastnerMode = "kasatMata"
	KastnerModeBinokular KastnerMode = "binokular"
	KastnerModeTeleskop  KastnerMode = "teleskop"
)

// KastnerModeFromValue: konstanta dari nilai TS; error bila tidak dikenal (Java: IllegalArgumentException).
func KastnerModeFromValue(v string) (KastnerMode, error) {
	switch m := KastnerMode(v); m {
	case KastnerModeKasatMata, KastnerModeBinokular, KastnerModeTeleskop:
		return m, nil
	}
	return "", fmt.Errorf("KastnerMode tidak dikenal: %s", v)
}

// Label: label tampilan (kastnerModeLabel). Nilai tidak dikenal → panic (Java: IllegalArgumentException).
func (m KastnerMode) Label() string {
	return Kastner.KastnerModeLabel(m)
}
