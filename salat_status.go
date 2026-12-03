package persistimes

// SalatStatus: port SalatStatus (persis_times/lib/src/model/salat/salat_status.dart). Nilainya nama enum Dart/TS.
type SalatStatus string

const (
	// SalatStatusNormal: waktu terhitung normal.
	SalatStatusNormal SalatStatus = "normal"
	// SalatStatusUp: Matahari selalu di atas ufuk (tidak terbenam/terbit).
	SalatStatusUp SalatStatus = "up"
	// SalatStatusDown: Matahari selalu di bawah ufuk.
	SalatStatusDown SalatStatus = "down"
	// SalatStatusBright: langit tidak pernah cukup gelap (fajar/syafak tidak hilang).
	SalatStatusBright SalatStatus = "bright"
	// SalatStatusDark: Matahari tidak pernah mencapai ketinggian yang diminta (selalu gelap).
	SalatStatusDark SalatStatus = "dark"
	// SalatStatusInvalid: tidak dapat dihitung karena waktu acuannya tidak normal.
	SalatStatusInvalid SalatStatus = "invalid"
)

// Value: nama enum Dart/TS persis.
func (s SalatStatus) Value() string { return string(s) }

// Label: port extension SalatStatusExtension.label (TS salatStatusLabel): hanya nama enum.
func (s SalatStatus) Label() string { return string(s) }
