package persistimes

import (
	"reflect"
	"strings"
	"testing"

	"github.com/PersisLabs/persis-times-go/internal/data"
)

func TestDataMemuatTabel(t *testing.T) {
	b0 := dataTable("MoonDataB001", "elpMpp02MtB0")
	// Baris pertama literal Dart moon_data_b001.dart.
	want := []float64{18461.2403800009, 1.62790524340711, 8433.4661574916,
		-0.0000640061653764836, -5.34521627833696e-9, -2.94281904433488e-11}
	if !reflect.DeepEqual(b0[0], want) {
		t.Fatalf("baris pertama %v, diharapkan %v", b0[0], want)
	}
	if l0 := dataTable("SunDataB00", "vsop87MtB0"); len(l0[0]) != 3 {
		t.Fatalf("kolom VSOP87 %d, diharapkan 3", len(l0[0]))
	}
	if &dataTable("MoonDataB001", "elpMpp02MtB0")[0] != &b0[0] {
		t.Fatal("data seharusnya dimuat sekali lalu di-cache")
	}
}

func TestDataSemua59FileTermuatDenganTotal222681Angka(t *testing.T) {
	entries, err := data.FS.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	files, total := 0, 0
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".bin")
		if !ok {
			continue
		}
		files++
		for _, tab := range dataSet(name) {
			for _, row := range tab {
				total += len(row)
			}
		}
	}
	if files != 59 || total != 222681 {
		t.Fatalf("%d file, %d angka; diharapkan 59 file, 222681 angka (sama dengan sumber Dart)", files, total)
	}
}

func TestDataNamaTidakValidDitolak(t *testing.T) {
	for _, f := range []func(){
		func() { dataSet("../etc/passwd") },
		func() { dataTable("MoonDataB001", "tidakAda") },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("seharusnya panic")
				}
			}()
			f()
		}()
	}
}
