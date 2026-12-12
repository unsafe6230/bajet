package money

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// Uji ini menjaga agar kolom uang hasil generate sqlc TIDAK pernah tinggal
// sebagai int64 mentah.
//
// Alasannya: override sqlc berbasis nama kolom bersifat opt-in. Sekali ada
// kolom baru bernama `*_minor` yang lupa didaftarkan pada `sqlc.yaml`, kode
// yang dihasilkan tetap `int64` — tanpa galat, tanpa peringatan, dan uang
// diam-diam kembali menjadi bilangan biasa yang bisa dibagi dan dibulatkan
// sesuka hati.
//
// Uji ini menutup celah itu: setiap struct field hasil sqlc yang namanya
// mengandung "Minor" atau "Ppm" wajib bertipe money.Amount / int64 yang
// disengaja, bukan int64 hasil tebakan.
func TestKolomUangHasilSqlcTidakTinggalInt64(t *testing.T) {
	root := moduleRoot(t)
	internal := filepath.Join(root, "internal")

	var pelanggaran []string
	diperiksa := 0

	err := filepath.WalkDir(internal, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			// Hanya berkas hasil generate sqlc.
			if d.Name() != "sqlc" {
				return nil
			}
			diperiksa++
			return berkasSqlcWajibBertipeUang(t, path, &pelanggaran)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("telusuri %s: %v", internal, err)
	}
	if diperiksa == 0 {
		t.Fatalf(
			"tidak menemukan direktori sqlc mana pun di bawah %s; uji lolos secara hampa",
			internal,
		)
	}

	if len(pelanggaran) > 0 {
		t.Fatalf(
			"kolom uang masih bertipe primitif (%d):\n  %s\n\nTambahkan entri `overrides` pada sqlc.yaml untuk setiap kolom di atas, misalnya:\n"+
				"  overrides:\n    - column: \"nama_tabel.nama_kolom_minor\"\n      go_type:\n        import: \"%s/internal/platform/money\"\n        type: \"Amount\"\n"+
				"Kolom persentase (*_ppm) cukup dipetakan ke int64 secara eksplisit.",
			len(pelanggaran),
			strings.Join(pelanggaran, "\n  "),
			modulePath(t),
		)
	}
}

func berkasSqlcWajibBertipeUang(t *testing.T, dir string, pelanggaran *[]string) error {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	fset := token.NewFileSet()

	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") ||
			strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		path := filepath.Join(dir, e.Name())
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}

		ast.Inspect(file, func(n ast.Node) bool {
			st, ok := n.(*ast.StructType)
			if !ok || st.Fields == nil {
				return true
			}
			for _, f := range st.Fields.List {
				if len(f.Names) == 0 {
					continue
				}
				for _, nama := range f.Names {
					jenis := jenisKolomUang(nama.Name)
					if jenis == "" {
						continue
					}
					if !bertipeUangSah(jenis, f.Type) {
						pos := fset.Position(f.Pos())
						*pelanggaran = append(*pelanggaran,
							pos.String()+": "+nama.Name+" bertipe "+tipeString(f.Type))
					}
				}
			}
			return true
		})
	}
	return nil
}

func jenisKolomUang(nama string) string {
	lower := strings.ToLower(nama)
	switch {
	case strings.HasSuffix(lower, "minor"):
		return "minor"
	case strings.HasSuffix(lower, "ppm"):
		return "ppm"
	}
	return ""
}

// Kolom *_ppm memang sengaja int64 karena persentase dalam ppm selalu
// bilangan bulat.
func bertipeUangSah(jenis string, expr ast.Expr) bool {
	switch t := expr.(type) {
	case *ast.StarExpr:
		return bertipeUangSah(jenis, t.X)
	case *ast.SelectorExpr:
		pkg, ok := t.X.(*ast.Ident)
		if !ok {
			return false
		}
		// money.Amount sah untuk kedua jenis: ppm juga boleh memakai
		// money.Amount bila pemanggil ingin pengetikan ketat.
		if pkg.Name == "money" && t.Sel.Name == "Amount" {
			return true
		}
		return false
	case *ast.Ident:
		// int64 hanya sah untuk kolom persentase (ppm).
		return jenis == "ppm" && t.Name == "int64"
	}
	return false
}

func tipeString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.SelectorExpr:
		if pkg, ok := t.X.(*ast.Ident); ok {
			return pkg.Name + "." + t.Sel.Name
		}
		return t.Sel.Name
	case *ast.StarExpr:
		return "*" + tipeString(t.X)
	case *ast.Ident:
		return t.Name
	}
	return "?"
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("tidak dapat menentukan lokasi berkas uji")
	}
	// .../internal/platform/money/<berkas>  →  tiga tingkat ke atas = akar modul
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", "..", ".."))
}

func modulePath(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(moduleRoot(t), "go.mod"))
	if err != nil {
		t.Fatalf("baca go.mod: %v", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}
	t.Fatal("baris module tidak ditemukan di go.mod")
	return ""
}
