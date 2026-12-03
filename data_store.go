package persistimes

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"regexp"
	"sync"

	"github.com/PersisLabs/persis-times-go/internal/data"
)

var (
	dataNameRe = regexp.MustCompile(`^(Moon|Sun)Data[A-Z]\d+$`)
	dataCache  sync.Map // nama → *dataEntry
)

type dataEntry struct {
	once   sync.Once
	tables map[string][][]float64
	err    error
}

// dataSet: semua tabel dalam satu kelas data Dart, mis. dataSet("MoonDataL101"). Dimuat sekali, aman lintas
// goroutine. Slice yang dikembalikan dipakai bersama; jangan diubah.
func dataSet(name string) map[string][][]float64 {
	v, _ := dataCache.LoadOrStore(name, &dataEntry{})
	e := v.(*dataEntry)
	e.once.Do(func() { e.tables, e.err = loadData(name) })
	if e.err != nil {
		panic(e.err)
	}
	return e.tables
}

// dataTable: satu tabel, mis. dataTable("MoonDataL101", "elpMpp02MtL1"). Panic bila tidak ada (bug port).
func dataTable(name, field string) [][]float64 {
	t, ok := dataSet(name)[field]
	if !ok {
		panic("persistimes: tabel tidak dikenal: " + name + "." + field)
	}
	return t
}

func loadData(name string) (map[string][][]float64, error) {
	if !dataNameRe.MatchString(name) {
		return nil, fmt.Errorf("persistimes: nama data tidak dikenal: %s", name)
	}
	raw, err := data.FS.ReadFile(name + ".bin")
	if err != nil {
		return nil, fmt.Errorf("persistimes: data tidak ada: %s: %w", name, err)
	}
	r := bytes.NewReader(raw)
	magic := make([]byte, 4)
	if _, err := io.ReadFull(r, magic); err != nil || string(magic) != "PTD1" {
		return nil, fmt.Errorf("persistimes: format data tidak dikenal: %s", name)
	}
	var nTables int32
	if err := binary.Read(r, binary.BigEndian, &nTables); err != nil {
		return nil, err
	}
	out := make(map[string][][]float64, nTables)
	for range nTables {
		var nameLen uint16
		if err := binary.Read(r, binary.BigEndian, &nameLen); err != nil {
			return nil, err
		}
		fieldName := make([]byte, nameLen)
		if _, err := io.ReadFull(r, fieldName); err != nil {
			return nil, err
		}
		var nRows int32
		if err := binary.Read(r, binary.BigEndian, &nRows); err != nil {
			return nil, err
		}
		rows := make([][]float64, nRows)
		for i := range rows {
			var nCols int32
			if err := binary.Read(r, binary.BigEndian, &nCols); err != nil {
				return nil, err
			}
			buf := make([]byte, 8*int(nCols))
			if _, err := io.ReadFull(r, buf); err != nil {
				return nil, err
			}
			row := make([]float64, nCols)
			for c := range row {
				row[c] = math.Float64frombits(binary.BigEndian.Uint64(buf[8*c:]))
			}
			rows[i] = row
		}
		out[string(fieldName)] = rows
	}
	if r.Len() != 0 {
		return nil, fmt.Errorf("persistimes: sisa %d byte di %s", r.Len(), name)
	}
	return out, nil
}
