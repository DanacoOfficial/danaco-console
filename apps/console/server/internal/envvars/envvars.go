// Pakiet envvars czyta zmienne środowiska rdzenia pod nazwą obowiązującą,
// a przez okres przejścia także pod nazwą dawną: jednostki systemd i pliki
// środowiska wdrożone przed zmianą nazw w danaco-config niosą jeszcze nazwy
// dawne. Wpis znika z tabeli, gdy konfiguracja serwerów przejdzie na nazwy
// obowiązujące.
package envvars

import "os"

// dawne odwzorowuje nazwę obowiązującą na nazwę dawną, czytaną tylko wtedy,
// gdy nazwy obowiązującej w środowisku nie ma.
var dawne = map[string]string{
	"DANACO_ADDRESS":                  "DANACO_ADRES",
	"DANACO_INTERFACE_ADDRESS":        "DANACO_ADRES_INTERFEJSU",
	"DANACO_CONSOLE_ADDRESS":          "DANACO_ADRES_KONSOLI",
	"DANACO_TEST_ADDRESS":             "DANACO_ADRES_PROBY",
	"DANACO_TEST_GATE":                "DANACO_BRAMA_PROBY",
	"DANACO_NO_SHELL":                 "DANACO_BEZ_POWLOKI",
	"DANACO_NO_SPEECH_WEIGHTS":        "DANACO_BEZ_WAG_MOWY",
	"DANACO_GATE_DISABLED":            "DANACO_BRAMKA_ZNIESIONA",
	"DANACO_CORE_HOST":                "DANACO_HOST_RDZENIA",
	"DANACO_DEPLOY_HOST":              "DANACO_HOST_WDROZENIA",
	"DANACO_DEPLOY_PORT":              "DANACO_PORT_WDROZENIA",
	"DANACO_TORCH_INDEX":              "DANACO_INDEKS_TORCH",
	"DANACO_RELEASE_CHANNEL_PASSWORD": "DANACO_KANAL_HASLO",
	"DANACO_RELEASE_CHANNEL_USER":     "DANACO_KANAL_UZYTKOWNIK",
	"DANACO_CLIENT_DIR":               "DANACO_KATALOG_KLIENTA",
	"DANACO_MODEL_DIR":                "DANACO_KATALOG_MODELI",
	"DANACO_PROFILES_DIR":             "DANACO_KATALOG_PROFILI",
	"DANACO_FACE_WEIGHTS_DIR":         "DANACO_KATALOG_WAG_TWARZY",
	"DANACO_RELEASE_DIR":              "DANACO_KATALOG_WYDANIA",
	"DANACO_TEST_KEY":                 "DANACO_KLUCZ_SPRAWDZIANU",
	"DANACO_TEST_ACCOUNT":             "DANACO_KONTO_PROBY",
	"DANACO_CONTRASTS":                "DANACO_KONTRASTY",
	"DANACO_MODELS_DIR":               "DANACO_MODELE",
	"DANACO_MCP_SERVER_ROOTS":         "DANACO_MOST_KORZENIE",
	"DANACO_MCP_SERVER_LIMIT":         "DANACO_MOST_LIMIT",
	"DANACO_MCP_SERVER_SCRIPT":        "DANACO_MOST_SKRYPT",
	"DANACO_MCP_SERVER_MODE":          "DANACO_MOST_TRYB",
	"DANACO_SPEECH_RECORDING":         "DANACO_MOWA_NAGRANIE",
	"DANACO_SENDER_ADDRESS":           "DANACO_NADAWCA_ADRES",
	"DANACO_SENDER_HOST":              "DANACO_NADAWCA_HOST",
	"DANACO_SENDER_NAME":              "DANACO_NADAWCA_NAZWA",
	"DANACO_SENDER_PORT":              "DANACO_NADAWCA_PORT",
	"DANACO_SENDER_SECRET":            "DANACO_NADAWCA_SEKRET",
	"DANACO_SENDER_STARTTLS":          "DANACO_NADAWCA_STARTTLS",
	"DANACO_SENDER_USER":              "DANACO_NADAWCA_UZYTKOWNIK",
	"DANACO_FACE_WRAPPER":             "DANACO_OPAKOWANIE_TWARZY",
	"DANACO_PIPER_VOICES":             "DANACO_PIPER_GLOSY",
	"DANACO_DOWNLOAD_LOCAL_ADDRESSES": "DANACO_POBIERANIE_ADRESY_LOKALNE",
	"DANACO_ORIGINS":                  "DANACO_POCHODZENIA",
	"DANACO_MAIL_ADDRESS":             "DANACO_POCZTA_ADRES",
	"DANACO_MAIL_IMAP":                "DANACO_POCZTA_IMAP",
	"DANACO_MAIL_IMAP_PORT":           "DANACO_POCZTA_IMAP_PORT",
	"DANACO_MAIL_PLAINTEXT":           "DANACO_POCZTA_JAWNY_TEKST",
	"DANACO_MAIL_SMTP":                "DANACO_POCZTA_SMTP",
	"DANACO_MAIL_SMTP_PORT":           "DANACO_POCZTA_SMTP_PORT",
	"DANACO_MAIL_USER":                "DANACO_POCZTA_UZYTKOWNIK",
	"DANACO_SIGNING":                  "DANACO_PODPIS",
	"DANACO_TOOLS_CREDENTIAL":         "DANACO_POSWIADCZENIE_NARZEDZI",
	"DANACO_PROGRAMS_INTERPRETER":     "DANACO_PROGRAMY_INTERPRETER",
	"DANACO_PROGRAMS_CATALOG":         "DANACO_PROGRAMY_KATALOG",
	"DANACO_PROGRAMS_MODELS":          "DANACO_PROGRAMY_MODELE",
	"DANACO_PROGRAMS_REFERENCE":       "DANACO_PROGRAMY_ODNIESIENIE",
	"DANACO_TEST_PYTHON":              "DANACO_PYTHON_PROBY",
	"DANACO_CORE":                     "DANACO_RDZEN",
	"DANACO_ROLE":                     "DANACO_ROLA",
	"DANACO_CORE_SCHEME":              "DANACO_SCHEMAT_RDZENIA",
	"DANACO_DEPLOY_SCHEME":            "DANACO_SCHEMAT_WDROZENIA",
	"DANACO_HANDSHAKE_SECRET":         "DANACO_SEKRET_NAWIAZANIA",
	"DANACO_CONTAINER_RUNTIME":        "DANACO_SILNIK_KONTENEROW",
	"DANACO_TEST_IMAGE_KEY":           "DANACO_SPRAWDZIAN_KLUCZ_OBRAZOW",
	"DANACO_SPEECH_ENV":               "DANACO_SRODOWISKO_MOWY",
	"DANACO_FACE_ENV":                 "DANACO_SRODOWISKO_TWARZY",
	"DANACO_KNOWLEDGE_ENV":            "DANACO_SRODOWISKO_WIEDZY",
	"DANACO_TLS_CERTIFICATE":          "DANACO_TLS_CERTYFIKAT",
	"DANACO_TLS_KEY":                  "DANACO_TLS_KLUCZ",
	"DANACO_VERSION":                  "DANACO_WERSJA",
	"DANACO_ALL_INTERFACES":           "DANACO_WSZYSTKIE_INTERFEJSY",
	"DANACO_SPEECH_CATALOG_FILE":      "DANACO_WYKAZ_MOWY_PLIK",
	"DANACO_REQUIRE_WEIGHTS":          "DANACO_WYMAGAJ_WAG",
	"DANACO_CATALOG_FILE":             "DANACO_WYKAZ_PLIK",
}

// LookupEnv oddaje wartość zmiennej i to, czy była ustawiona; brak nazwy
// obowiązującej kieruje odczyt do nazwy dawnej.
func LookupEnv(nazwa string) (string, bool) {
	if wartosc, jest := os.LookupEnv(nazwa); jest {
		return wartosc, true
	}
	if dawna, jest := dawne[nazwa]; jest {
		return os.LookupEnv(dawna)
	}
	return "", false
}

// Getenv oddaje wartość zmiennej albo pusty tekst, tą samą drogą co LookupEnv.
func Getenv(nazwa string) string {
	wartosc, _ := LookupEnv(nazwa)
	return wartosc
}
