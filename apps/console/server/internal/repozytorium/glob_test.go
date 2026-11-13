package repozytorium

import "testing"

// TestPasujeGlobPodwojnaGwiazdka mierzy dopasowanie wzorców ścieżek wyszukiwania: człon po `**`
// też rozstrzyga. Wzorzec `**/*.go` obejmuje pliki .go, a nie wszystkie pliki, i wzorzec
// `**/vendor/**` wyłącza tylko katalogi vendor, a nie całe drzewo.
func TestPasujeGlobPodwojnaGwiazdka(t *testing.T) {
	przypadki := []struct {
		sciezka, wzorzec string
		pasuje           bool
	}{
		{"main.go", "**/*.go", true},
		{"a/b/c.go", "**/*.go", true},
		{"a/b/c.txt", "**/*.go", false},
		{"src/x/y.go", "src/**/*.go", true},
		{"src/y.go", "src/**/*.go", true},
		{"src/x/y.txt", "src/**/*.go", false},
		{"lib/x/y.go", "src/**/*.go", false},
		{"vendor/x.js", "**/vendor/**", true},
		{"a/vendor/x/y.js", "**/vendor/**", true},
		{"a/b.js", "**/vendor/**", false},
		{"src/a/b.txt", "src/**", true},
		{"srcx/a.txt", "src/**", false},
		// Wzorzec bez ukośnika dopasowuje się do nazwy pliku w dowolnym katalogu.
		{"a/b/c.go", "*.go", true},
		{"a/b/c.go", "c.go", true},
		{"a/b/c.txt", "*.go", false},
		{"cmd/main.go", "cmd/*.go", true},
		{"cmd/x/main.go", "cmd/*.go", false},
		{"a.go", "?.go", true},
		{"ab.go", "?.go", false},
		{"a/b.go", "a/[bc].go", true},
		{"a/d.go", "a/[bc].go", false},
		{"a/d.go", "a/[!bc].go", true},
	}
	for _, p := range przypadki {
		if wynik := pasujeGlob(p.sciezka, p.wzorzec); wynik != p.pasuje {
			t.Errorf("pasujeGlob(%q, %q) = %v, miało być %v", p.sciezka, p.wzorzec, wynik, p.pasuje)
		}
	}
}

// TestPrzechodziGloby mierzy złożenie wzorców włączających i wyłączających.
func TestPrzechodziGloby(t *testing.T) {
	if !przechodziGloby("a/b.go", []string{"**/*.go"}, []string{"**/vendor/**"}) {
		t.Error("plik .go poza vendor odrzucony")
	}
	if przechodziGloby("a/vendor/b.go", []string{"**/*.go"}, []string{"**/vendor/**"}) {
		t.Error("plik w vendor przepuszczony mimo wyłączenia")
	}
	if przechodziGloby("a/b.txt", []string{"**/*.go"}, nil) {
		t.Error("plik .txt przepuszczony przez włączenie tylko plików .go")
	}
	if !przechodziGloby("a/b.txt", nil, nil) {
		t.Error("brak wzorców powinien przepuszczać wszystko")
	}
}
