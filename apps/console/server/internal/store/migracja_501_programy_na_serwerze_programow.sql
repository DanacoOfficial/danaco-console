-- Migracja 501 — wagi modeli wiedzy i mowy leżą w katalogu modeli na serwerze
-- programów (danaco-nexus), a interpretery wiedzy i mowy są programami z katalogu.
--
-- Do tej pory nastawy katalogów wag wskazywały `/opt/danaco-modele/...` na maszynie
-- rdzenia, a nastawy `wiedza_program` i `mowa_program` bywały wpisane wprost jako
-- ścieżki środowisk pythonowych stojących obok rdzenia. Po przeniesieniu programów
-- i modeli na serwer programów żadne z tych miejsc nie istnieje.
--
-- Migracji 075, 115, 401, 402, 403 i 404 się nie zmienia: ich sumy kontrolne stoją
-- w rejestrze `migracja` każdej założonej bazy. Zmiana wartości domyślnych jest
-- osobnym krokiem, tak samo jak w migracji 404.
--
-- Zapis Operatora zostaje nietknięty. Wyjątkiem są wyłącznie zapisy `wiedza_program`
-- i `mowa_program` wskazujące katalog `srodowiska`: to środowiska usuwane z maszyny
-- rdzenia, więc taki zapis wskazywałby plik, którego nie ma. Po jego zdjęciu nastawa
-- wraca do wartości domyślnej, czyli pustej, a pusta oznacza program z katalogu
-- programów na serwerze programów.

UPDATE definicja_ustawienia
   SET wartosc_domyslna = '/danaco-nexus/danaco-programs/modele/tekst/bge-m3',
       podpowiedz = '/danaco-nexus/danaco-programs/modele/tekst/bge-m3',
       opis = 'Katalog wag modelu osadzeń na serwerze programów. Domyślnie wskazuje wagi z katalogu modeli — leżą tam gotowe, więc nic się nie pobiera. Zmiana modelu osadzeń unieważnia dotychczasowe wektory, więc po niej trzeba przebudować wskaźnik.'
 WHERE klucz = 'wiedza_katalog_modeli';

UPDATE definicja_ustawienia
   SET wartosc_domyslna = '/danaco-nexus/danaco-programs/modele/tekst/bge-reranker-v2-m3',
       podpowiedz = '/danaco-nexus/danaco-programs/modele/tekst/bge-reranker-v2-m3',
       opis = 'Katalog wag krzyżowego kodera układającego kandydatów po trafności. Domyślnie wskazuje wagi z katalogu modeli na serwerze programów — leżą tam gotowe, więc nic się nie pobiera.'
 WHERE klucz = 'wiedza_katalog_przesiewu';

UPDATE definicja_ustawienia
   SET wartosc_domyslna = '/danaco-nexus/danaco-programs/modele/obraz/clip-vit-large-patch14',
       podpowiedz = '/danaco-nexus/danaco-programs/modele/obraz/clip-vit-large-patch14',
       opis = 'Katalog wag modelu osi obrazu. Domyślnie wskazuje wagi z katalogu modeli na serwerze programów — leżą tam gotowe, więc nic się nie pobiera. Katalog jest osobny od katalogów osadzarki i przesiewu, bo to trzy różne modele.'
 WHERE klucz = 'wiedza_katalog_obrazu';

UPDATE definicja_ustawienia
   SET wartosc_domyslna = '/danaco-nexus/danaco-programs/modele/mowa',
       podpowiedz = '/danaco-nexus/danaco-programs/modele/mowa',
       opis = 'Katalog wag modelu rozpoznawania mowy na serwerze programów. Domyślnie wskazuje model small z katalogu modeli — leży tam gotowy, więc nic się nie pobiera. Model w układzie płaskim (plik model.bin w katalogu) jest ładowany wprost, a rozmiar wskazany nastawą mowa_model nie wybiera wtedy innych wag.'
 WHERE klucz = 'mowa_katalog_modeli';

UPDATE definicja_ustawienia
   SET wartosc_domyslna = ''
 WHERE klucz IN ('wiedza_program', 'mowa_program')
   AND wartosc_domyslna LIKE '%/srodowiska/%';

DELETE FROM ustawienie
 WHERE klucz IN ('wiedza_program', 'mowa_program')
   AND wartosc LIKE '%/srodowiska/%';
