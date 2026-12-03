package persistimes

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// Harness paritas: menjalankan fixture dari PersisLabs/persis-times-fixtures (dihasilkan dari package Dart asli)
// dan membandingkan hasil Go. Angka: toleransi relatif; string/bool/null: persis; objek: setiap kunci fixture harus
// ada di hasil Go.

// relTol: toleransi relatif default. libm Go bisa beda 1 ULP dari V8/Dart pada sin/cos/atan2, dan di arm64 compiler
// Go boleh memakai FMA; setelah dijumlahkan ribuan suku VSOP/ELP selisihnya tetap ~1e-12.
const relTol = 1e-9

type parityCase struct {
	Fn     string `json:"fn"`
	Args   []any  `json:"args"`
	Result any    `json:"result"`
}

// args: argumen fixture dengan akses bertipe.
type args []any

func (a args) Len() int          { return len(a) }
func (a args) Raw(i int) any     { return a[i] }
func (a args) IsNull(i int) bool { return i >= len(a) || a[i] == nil }

// D: angka (juga string "NaN"/"Infinity"/"-Infinity").
func (a args) D(i int) float64 { return toFloat(a[i]) }

// Dn: angka nullable.
func (a args) Dn(i int) *float64 {
	if a.IsNull(i) {
		return nil
	}
	v := a.D(i)
	return &v
}

func (a args) I(i int) int { return int(toFloat(a[i])) }

func (a args) In(i int) *int {
	if a.IsNull(i) {
		return nil
	}
	v := a.I(i)
	return &v
}

func (a args) S(i int) string { return a[i].(string) }
func (a args) B(i int) bool   { return a[i].(bool) }

func (a args) Bn(i int) *bool {
	if a.IsNull(i) {
		return nil
	}
	v := a.B(i)
	return &v
}

func (a args) Map(i int) map[string]any { return a[i].(map[string]any) }
func (a args) List(i int) []any         { return a[i].([]any) }

// Doubles: array angka (elemen boleh "NaN"/"Infinity").
func (a args) Doubles(i int) []float64 {
	l := a.List(i)
	out := make([]float64, len(l))
	for k, v := range l {
		out[k] = toFloat(v)
	}
	return out
}

// toFloat: angka JSON atau string NaN/Infinity → float64.
func toFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case int:
		return float64(x)
	case string:
		switch x {
		case "NaN":
			return math.NaN()
		case "Infinity":
			return math.Inf(1)
		case "-Infinity":
			return math.Inf(-1)
		}
	}
	panic(fmt.Sprintf("bukan angka: %#v", v))
}

func fixtureDir() string {
	if d := os.Getenv("PERSIS_TIMES_FIXTURES"); d != "" {
		return d
	}
	return filepath.Join("testdata", "fixtures")
}

func loadFixture(t *testing.T, area string) []parityCase {
	t.Helper()
	f := filepath.Join(fixtureDir(), area+".json")
	raw, err := os.ReadFile(f)
	if err != nil {
		t.Fatalf("fixture %s tidak ada (%v). Jalankan: go run ./scripts/fetch-fixtures", f, err)
	}
	var cases []parityCase
	if err := json.Unmarshal(raw, &cases); err != nil {
		t.Fatalf("fixture %s: %v", f, err)
	}
	if len(cases) == 0 {
		t.Fatalf("fixture %s kosong", area)
	}
	return cases
}

// jsonMarshaler: model yang punya bentuk JSON sendiri (port toJson()/toMap() Dart).
type mapper interface{ ToMap() map[string]any }
type jsoner interface{ ToJSON() map[string]any }

// norm: nilai Go → bentuk polos yang sama dengan normalisasi fixture Dart. Angka → float64 (NaN/±Inf → string),
// tipe string bernama (enum) → string, ToJSON()/ToMap() bila ada, struct → map dengan nama tag json
// (atau nama field dengan huruf pertama kecil), pointer nil → nil, slice/array → []any.
func norm(v any) any {
	if v == nil {
		return nil
	}
	if j, ok := v.(jsoner); ok {
		return norm(j.ToJSON())
	}
	if m, ok := v.(mapper); ok {
		return norm(m.ToMap())
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Pointer, reflect.Interface:
		if rv.IsNil() {
			return nil
		}
		return norm(rv.Elem().Interface())
	case reflect.Float32, reflect.Float64:
		f := rv.Float()
		switch {
		case math.IsNaN(f):
			return "NaN"
		case math.IsInf(f, 1):
			return "Infinity"
		case math.IsInf(f, -1):
			return "-Infinity"
		}
		return f
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return float64(rv.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return float64(rv.Uint())
	case reflect.String:
		return rv.String()
	case reflect.Bool:
		return rv.Bool()
	case reflect.Map:
		out := make(map[string]any, rv.Len())
		it := rv.MapRange()
		for it.Next() {
			out[fmt.Sprint(norm(it.Key().Interface()))] = norm(it.Value().Interface())
		}
		return out
	case reflect.Slice, reflect.Array:
		if rv.Kind() == reflect.Slice && rv.IsNil() {
			return []any{}
		}
		out := make([]any, rv.Len())
		for i := range out {
			out[i] = norm(rv.Index(i).Interface())
		}
		return out
	case reflect.Struct:
		out := map[string]any{}
		rt := rv.Type()
		for i := range rt.NumField() {
			f := rt.Field(i)
			if !f.IsExported() {
				continue
			}
			name := f.Name
			if tag, _, _ := strings.Cut(f.Tag.Get("json"), ","); tag == "-" {
				continue
			} else if tag != "" {
				name = tag
			} else {
				name = strings.ToLower(name[:1]) + name[1:]
			}
			out[name] = norm(rv.Field(i).Interface())
		}
		return out
	}
	panic(fmt.Sprintf("norm: tipe tidak didukung %T", v))
}

// assertClose: bandingkan secara mendalam (keduanya bentuk polos); angka memakai toleransi relatif.
func assertClose(a, expected any, path string, tol float64) error {
	switch e := expected.(type) {
	case float64:
		x, ok := a.(float64)
		if !ok {
			return fmt.Errorf("%s: %s ≠ %s", path, show(a), show(expected))
		}
		scale := math.Max(1.0, math.Abs(e))
		if !(math.Abs(x-e) <= tol*scale) {
			return fmt.Errorf("%s: %s ≠ %s (selisih %g)", path, show(a), show(expected), math.Abs(x-e))
		}
		return nil
	case []any:
		al, ok := a.([]any)
		if !ok || len(al) != len(e) {
			n := show(a)
			if ok {
				n = fmt.Sprint(len(al))
			}
			return fmt.Errorf("%s: panjang array beda (%s vs %d)", path, n, len(e))
		}
		for i := range e {
			if err := assertClose(al[i], e[i], fmt.Sprintf("%s[%d]", path, i), tol); err != nil {
				return err
			}
		}
		return nil
	case map[string]any:
		am, ok := a.(map[string]any)
		if !ok {
			return fmt.Errorf("%s: %s bukan objek", path, show(a))
		}
		keys := make([]string, 0, len(e))
		for k := range e {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			v, present := am[k]
			if !present {
				return fmt.Errorf("%s.%s: kunci tidak ada di hasil Go", path, k)
			}
			if err := assertClose(v, e[k], path+"."+k, tol); err != nil {
				return err
			}
		}
		return nil
	default:
		if !reflect.DeepEqual(a, expected) {
			return fmt.Errorf("%s: %s ≠ %s", path, show(a), show(expected))
		}
		return nil
	}
}

// markDegenerate: ganti nilai di bawah key (rekursif) dengan penanda bila isDegenerate(nilai). Untuk besaran yang
// tidak terdefinisi secara fisik dan sangat sensitif terhadap selisih 1 ULP libm.
func markDegenerate(key string, isDegenerate func(float64) bool) func(any) any {
	var apply func(any) any
	apply = func(v any) any {
		switch x := v.(type) {
		case []any:
			out := make([]any, len(x))
			for i, e := range x {
				out[i] = apply(e)
			}
			return out
		case map[string]any:
			out := make(map[string]any, len(x))
			for k, e := range x {
				if f, ok := e.(float64); ok && k == key && isDegenerate(f) {
					out[k] = "TIDAK_TERDEFINISI"
				} else {
					out[k] = apply(e)
				}
			}
			return out
		}
		return v
	}
	return apply
}

// dispatchFn: satu kasus fixture → hasil Go (dinormalisasi otomatis). Kembalikan error untuk fungsi yang di Dart
// melempar; panic juga dianggap "melempar".
type dispatchFn func(fn string, a args) (any, error)

type parityOpts struct {
	tol       float64
	canonical func(any) any
}

func runParity(t *testing.T, area string, dispatch dispatchFn) {
	t.Helper()
	runParityWith(t, area, dispatch, parityOpts{tol: relTol})
}

// runParityWith: jalankan semua kasus fixture area dan laporkan semua kegagalan (maks. 25 pertama ditampilkan).
// Kasus yang di Dart melempar exception ({"error": ...}) lolos bila port Go mengembalikan error atau panic.
func runParityWith(t *testing.T, area string, dispatch dispatchFn, o parityOpts) {
	t.Helper()
	if o.tol == 0 {
		o.tol = relTol
	}
	cases := loadFixture(t, area)
	var failures []string
	for _, c := range cases {
		label := c.Fn + "(" + show(c.Args) + ")"
		em, _ := c.Result.(map[string]any)
		_, expectsError := em["error"]

		actual, err := safeDispatch(dispatch, c.Fn, args(c.Args))
		if err != nil {
			if !expectsError {
				failures = append(failures, fmt.Sprintf("%s: %v", label, err))
			}
			continue
		}
		a := norm(actual)
		expected := c.Result
		if o.canonical != nil {
			a = o.canonical(a)
			expected = o.canonical(expected)
		}
		if err := assertClose(a, expected, label, o.tol); err != nil {
			failures = append(failures, err.Error())
		}
	}
	if len(failures) > 0 {
		shown := failures[:min(25, len(failures))]
		t.Fatalf("%d dari %d kasus %s gagal:\n%s", len(failures), len(cases), area, strings.Join(shown, "\n"))
	}
	t.Logf("%d kasus %s identik dengan Dart", len(cases), area)
}

func safeDispatch(d dispatchFn, fn string, a args) (res any, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return d(fn, a)
}

func show(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

func errUnknownFn(fn string) error { return fmt.Errorf("fn tidak dikenal: %s", fn) }
