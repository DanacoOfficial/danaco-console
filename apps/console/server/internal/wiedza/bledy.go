// Brak usługi osadzeń kończy się odmową nazywającą brak, a nie cichym zejściem
// na wyszukiwanie po słowach (`library.file.search`). Treść odmowy niesie trzy
// człony: czego nie ma, ile to waży, i co zrobić, żeby było.
package wiedza

import "strings"

// Rodzaje braku, którymi odpowiada pomocnik. Napisy są kopią wartości pola
// `brak` w `pomocnik_osadzen.py` co do znaku — rozjazd zamieniłby nazwany brak
// w brak nierozpoznany, czyli w gorszą odmowę.
const (
	// brakBiblioteki — interpreter Pythona stoi, ale nie ma w nim zainstalowanej
	// biblioteki o nazwie fastembed.
	brakBiblioteki = "biblioteka"
	// brakModelu — biblioteka fastembed stoi gotowa, ale wag wskazanego modelu
	// nie da się w niej przygotować.
	brakModelu = "model"
	// brakWagStojacych — w katalogu wskazanym nastawą model leży, ale nie da
	// się na nim postawić usługi osadzeń.
	brakWagStojacych = "wagi"
	// BrakInterpretera — nie udało się w ogóle uruchomić samego interpretera
	// Pythona na tej maszynie roboczej.
	BrakInterpretera = "interpreter"
)

// Uslugi pakietu. Wartość pusta znaczy usługę osadzeń — pierwszą i jedyną
// przez cały czas, gdy pakiet miał jeden model, więc odmowy składane bez tego
// pola mówią dalej to samo, co mówiły.
const (
	// UslugaDlaPrzesiewu — krzyżowy koder drugiego przebiegu wyszukiwania,
	// zdefiniowany w pliku przesiew.go.
	UslugaDlaPrzesiewu = "przesiew"
	// UslugaDlaObrazu — model dwuwieżowy osi obrazu, zdefiniowany w pliku
	// obraz.go tego samego pakietu wiedzy.
	UslugaDlaObrazu = "obraz"
)

// BrakUslugi mówi, że wskaźnika znaczenia nie ma czym zbudować ani przeszukać.
// Osobny typ, tak samo jak `zewnetrzne.BrakNarzedzia`: adapter rozpoznaje go
// i znakuje jako niedostępność zaplecza, a nie jako usterkę wewnętrzną.
type BrakUslugi struct {
	// Usluga — która z trzech usług pakietu odmówiła. Puste znaczy usługę
	// osadzeń.
	Usluga string
	// Rodzaj — jedna ze stałych wyżej.
	Rodzaj string
	// Model — nazwa modelu, którego dotyczy brak.
	Model string
	// WagaMb — ile waży do dociągnięcia; 0 znaczy „waga nieznana".
	WagaMb int
	// Powod — to, co powiedział o sobie sam pomocnik albo system.
	Powod string
}

// Error składa trzyczłonową odmowę: czego nie ma, ile to waży, i co dokładnie
// zrobić, żeby to naprawić.
func (b *BrakUslugi) Error() string {
	zdanie := strings.Builder{}
	zdanie.WriteString("wskaźnik znaczenia: ")
	zdanie.WriteString(b.opisBraku())
	if b.Powod != "" {
		zdanie.WriteString("; pomocnik powiedział: " + skroc(b.Powod, 400))
	}
	zdanie.WriteString(b.opisSkutku())
	zdanie.WriteString("; naprawa: " + b.opisNaprawy())
	return zdanie.String()
}

// opisSkutku mówi, czego wobec tego nie będzie — i dlaczego rdzeń nie podstawia
// w to miejsce niczego innego.
func (b *BrakUslugi) opisSkutku() string {
	switch b.Usluga {
	case UslugaDlaPrzesiewu:
		return "; przesiewu nie da się wykonać bez krzyżowego kodera, " +
			"a serwer nie odda po cichu kolejności z pierwszego przebiegu — " +
			"wołający prosił o kolejność ułożoną NA NOWO i dostałby tę samą, " +
			"którą miał bez pytania"
	case UslugaDlaObrazu:
		return "; osi obrazu nie da się wykonać bez modelu wiążącego obraz ze zdaniem, " +
			"a serwer nie zejdzie po cichu na dopasowanie NAZW plików — " +
			"wołający prosił o to, co na obrazie widać, a nie o to, jak plik nazwano"
	default:
		return "; wyszukiwania po ZNACZENIU nie da się wykonać bez silnika, " +
			"a serwer nie zejdzie po cichu na wyszukiwanie po SŁOWACH — " +
			"model dostałby trafienia po literach w miejscu, w którym prosił o trafienia po sensie"
	}
}

// opisBraku nazywa brak wraz z wagą tego, czego brakuje, do dociągnięcia
// z sieci albo z dysku lokalnego.
func (b *BrakUslugi) opisBraku() string {
	if b.Usluga != "" {
		return b.opisBrakuDolozonego()
	}
	switch b.Rodzaj {
	case brakBiblioteki:
		return "na tej maszynie nie ma biblioteki osadzeń `fastembed` " +
			"(sama biblioteka wraz ze środowiskiem wykonawczym ONNX to około 120 MB pobrania, " +
			"a wagi modelu " + b.Model + " " + b.opisWagi() + ")"
	case brakModelu:
		return "biblioteka osadzeń stoi, ale wag modelu " + b.Model +
			" nie ma na dysku i nie dało się ich przygotować (" + b.opisWagi() + " do pobrania)"
	case brakWagStojacych:
		return "w katalogu wskazanym ustawieniem `" + KluczKatalogModeli + "` leżą wagi, " +
			"ale nie da się na nich postawić silnika modelu " + b.Model
	case BrakInterpretera:
		return "nie ma czym uruchomić pomocnika osadzeń — interpreter Pythona " +
			"nie wystartował"
	default:
		return "silnik osadzeń nie odpowiedział zrozumiale"
	}
}

// opisWagi oddaje wagę słowami. Wartość niedodatnia znaczy „waga nieznana"
// i wtedy żadna liczba nie wchodzi do zdania.
func (b *BrakUslugi) opisWagi() string {
	if b.WagaMb <= 0 {
		return "waga nieznana"
	}
	if b.WagaMb >= 1000 {
		return "około " + liczbaZPrzecinkiem(b.WagaMb) + " GB"
	}
	return "około " + liczba(b.WagaMb) + " MB"
}

// opisBrakuDolozonego nazywa brak dwóch usług dołożonych do osadzarki.
// Jedna droga dla obu, bo różnią się wyłącznie nazwą zdolności i wykazem
// bibliotek — a te podaje `opisZdolnosci` i `opisPakietow`.
func (b *BrakUslugi) opisBrakuDolozonego() string {
	switch b.Rodzaj {
	case brakBiblioteki:
		return "na tej maszynie nie ma bibliotek, którymi liczy się " + b.opisZdolnosci() +
			" (" + b.opisPakietow() + " to około 900 MB pobrania, a wagi modelu " +
			b.Model + " " + b.opisWagi() + ")"
	case brakModelu:
		return "biblioteki stoją, ale wag modelu " + b.Model + " potrzebnych do " +
			b.opisZdolnosci() + " nie ma na dysku i nie dało się ich przygotować (" +
			b.opisWagi() + " do pobrania)"
	case brakWagStojacych:
		return "w katalogu wskazanym ustawieniem `" + b.kluczKatalogu() + "` leżą wagi, " +
			"ale nie da się na nich postawić modelu " + b.Model
	case BrakInterpretera:
		return "nie ma czym uruchomić pomocnika liczącego " + b.opisZdolnosci() +
			" — interpreter Pythona nie wystartował"
	default:
		return "silnik liczący " + b.opisZdolnosci() + " nie odpowiedział zrozumiale"
	}
}

// opisZdolnosci nazywa rzecz, której Operator nie dostanie — dopełniaczem, bo
// wchodzi w środek zdania.
func (b *BrakUslugi) opisZdolnosci() string {
	if b.Usluga == UslugaDlaObrazu {
		return "oś obrazu"
	}
	return "przesiew wyników"
}

// opisPakietow wymienia biblioteki, których brakuje — nazwami, którymi się je
// instaluje, a nie opisowo.
func (b *BrakUslugi) opisPakietow() string {
	if b.Usluga == UslugaDlaObrazu {
		return "`torch`, `transformers` i `pillow`"
	}
	return "`torch` i `transformers`"
}

// kluczKatalogu oddaje nazwę ustawienia wskazującego katalog wag tej
// usługi, w którym leżą pliki modeli.
func (b *BrakUslugi) kluczKatalogu() string {
	switch b.Usluga {
	case UslugaDlaPrzesiewu:
		return KluczKatalogPrzesiewu
	case UslugaDlaObrazu:
		return KluczKatalogObrazu
	default:
		return KluczKatalogModeli
	}
}

// kluczModelu oddaje nazwę ustawienia wskazującego model tej usługi,
// którego dotyczy zgłoszony brak wag.
func (b *BrakUslugi) kluczModelu() string {
	switch b.Usluga {
	case UslugaDlaPrzesiewu:
		return KluczModelPrzesiewu
	case UslugaDlaObrazu:
		return KluczModelObrazu
	default:
		return KluczModel
	}
}

// opisNaprawy mówi, co dokładnie zrobić — z nazwą pakietu do zainstalowania
// i nazwą ustawienia do poprawienia.
func (b *BrakUslugi) opisNaprawy() string {
	if b.Usluga != "" {
		return b.opisNaprawyDolozonej()
	}
	switch b.Rodzaj {
	case brakModelu:
		return "dać maszynie dostęp do sieci przy pierwszym budowaniu wskaźnika " +
			"albo przenieść pobrane wagi do katalogu ustawienia `" + KluczKatalogModeli + "`"
	case brakWagStojacych:
		return "uzupełnić przy wagach to, czego pomocnik nie znalazł (powód wyżej nazywa " +
			"plik) — wykaz warstw modelu `modules.json` wraz z opisem warstwy łączącej " +
			"tokeny w jeden wektor niosą sposób łączenia, normalizację i wymiar, których " +
			"pomocnik nie zgaduje; albo wskazać ustawieniem `" + KluczKatalogModeli +
			"` katalog pusty i pozwolić bibliotece pobrać własne wydanie modelu `" +
			KluczModel + "`"
	default:
		return "instalacja serwera jest niepełna — w interpreterze wskazanym " +
			"ustawieniem `" + KluczProgram + "` brakuje biblioteki `fastembed` " +
			"(pusta wartość znaczy `python3` ze ścieżki wyszukiwania systemu); " +
			"wykonać `pip install fastembed` dla tego interpretera"
	}
}

// opisNaprawyDolozonej mówi, co zrobić, żeby dołożona usługa ruszyła. Trzy
// drogi, bo trzy różne przyczyny: brak wag, wagi nieczytelne, brak bibliotek.
func (b *BrakUslugi) opisNaprawyDolozonej() string {
	switch b.Rodzaj {
	case brakModelu:
		return "dać maszynie dostęp do sieci przy pierwszym użyciu albo przenieść " +
			"pobrane wagi do katalogu ustawienia `" + b.kluczKatalogu() + "`"
	case brakWagStojacych:
		return "sprawdzić, czy w katalogu ustawienia `" + b.kluczKatalogu() +
			"` leży komplet wydania modelu `" + b.kluczModelu() + "` — plik wag " +
			"`model.safetensors` wraz z ustrojem `config.json` i opisem podziału na " +
			"tokeny; albo wskazać tym ustawieniem katalog pusty i pozwolić bibliotece " +
			"pobrać wydanie własne"
	default:
		return "instalacja serwera jest niepełna — w interpreterze wskazanym " +
			"ustawieniem `" + KluczProgram + "` brakuje bibliotek " +
			b.pakietyDoInstalacji() + " (pusta wartość znaczy `python3` ze ścieżki " +
			"wyszukiwania systemu)"
	}
}

// pakietyDoInstalacji wymienia pakiety w postaci, w której idą do polecenia
// instalacji — bez znaków wyróżnienia, bo wchodzą do polecenia, nie do zdania.
func (b *BrakUslugi) pakietyDoInstalacji() string {
	if b.Usluga == UslugaDlaObrazu {
		return "torch transformers pillow"
	}
	return "torch transformers"
}

// liczba wypisuje liczbę całkowitą bez sięgania po strconv — pakiet i tak nie
// formatuje niczego innego.
func liczba(wartosc int) string {
	if wartosc == 0 {
		return "0"
	}
	cyfry := []byte{}
	for wartosc > 0 {
		cyfry = append([]byte{byte('0' + wartosc%10)}, cyfry...)
		wartosc /= 10
	}
	return string(cyfry)
}

// liczbaZPrzecinkiem przelicza megabajty na gigabajty z jedną cyfrą po
// przecinku — „około 1,0 GB" czyta się lepiej niż „około 1000 MB".
func liczbaZPrzecinkiem(megabajty int) string {
	return liczba(megabajty/1000) + "," + liczba((megabajty%1000)/100)
}

// skroc przycina cudzy komunikat, żeby ślad stosu Pythona nie przesłonił
// odmowy. Cięcie cofa się do początku znaku UTF-8, bo granica liczona jest
// w bajtach i wypadłaby w środku litery.
func skroc(tekst string, granica int) string {
	tekst = strings.TrimSpace(tekst)
	if len(tekst) <= granica {
		return tekst
	}
	for granica > 0 && tekst[granica]&0xC0 == 0x80 {
		granica--
	}
	return tekst[:granica] + "…"
}
