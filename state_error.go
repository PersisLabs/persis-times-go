package persistimes

// StateError: galat setara StateError Dart (extras/internal.ts), mis. Kastner saat Matahari tidak terbenam. Nama
// class Java dipertahankan; pakai errors.As untuk membedakannya.
type StateError struct {
	Message string
}

func (e *StateError) Error() string { return "Bad state: " + e.Message }
