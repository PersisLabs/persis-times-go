// Command readme-examples menjalankan setiap contoh di examples/NN-*/main.go dan menyinkronkan README.md:
// isi di antara penanda `<!-- contoh:NN-nama -->` dan `<!-- /contoh -->` diganti dengan kode contoh dan output
// aslinya.
//
//	go run ./scripts/readme-examples          # perbarui README.md
//	go run ./scripts/readme-examples -check   # gagal (exit 1) bila README tidak sinkron (dipakai CI)
package main

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var marker = regexp.MustCompile(`(?s)<!-- contoh:([0-9A-Za-z-]+) -->\n.*?<!-- /contoh -->`)

func main() {
	check := flag.Bool("check", false, "hanya periksa, jangan tulis README.md")
	flag.Parse()

	readme, err := os.ReadFile("README.md")
	if err != nil {
		fail("baca README.md: %v", err)
	}
	dirs, _ := filepath.Glob("examples/[0-9][0-9]-*")
	if len(dirs) == 0 {
		fail("tidak ada contoh di examples/")
	}
	used := map[string]bool{}
	var firstErr error
	out := marker.ReplaceAllFunc(readme, func(m []byte) []byte {
		name := string(marker.FindSubmatch(m)[1])
		used[name] = true
		dir := filepath.Join("examples", name)
		src, err := os.ReadFile(filepath.Join(dir, "main.go"))
		if err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("contoh %s: %v", name, err)
			}
			return m
		}
		cmd := exec.Command("go", "run", "./"+filepath.ToSlash(dir))
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		if err := cmd.Run(); err != nil {
			if firstErr == nil {
				firstErr = fmt.Errorf("contoh %s gagal: %v\n%s", name, err, stderr.String())
			}
			return m
		}
		return []byte("<!-- contoh:" + name + " -->\n```go\n" + strings.TrimRight(string(src), "\n") +
			"\n```\n\nHasil:\n\n```text\n" + strings.TrimRight(stdout.String(), " \t\n") + "\n```\n<!-- /contoh -->")
	})
	if firstErr != nil {
		fail("%v", firstErr)
	}
	for _, d := range dirs {
		if name := filepath.Base(d); !used[name] {
			fail("contoh %s belum punya penanda <!-- contoh:%s --> di README.md", name, name)
		}
	}
	if bytes.Equal(out, readme) {
		fmt.Printf("README.md sinkron (%d contoh)\n", len(used))
		return
	}
	if *check {
		fail("README.md tidak sinkron dengan examples/; jalankan: go run ./scripts/readme-examples")
	}
	if err := os.WriteFile("README.md", out, 0o644); err != nil {
		fail("tulis README.md: %v", err)
	}
	fmt.Printf("README.md diperbarui (%d contoh)\n", len(used))
}

func fail(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "readme-examples: "+format+"\n", a...)
	os.Exit(1)
}
