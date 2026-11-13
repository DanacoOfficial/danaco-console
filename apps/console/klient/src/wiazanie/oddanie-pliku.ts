/* Plik wydany Operatorowi przez przeglądarkę okna. Odsyłacz stoi w dokumencie na
   czas kliknięcia (część przeglądarek ignoruje kliknięcie w odsyłacz spoza drzewa),
   a adres bloku żyje jeszcze chwilę po nim: przeglądarka zaczyna odczyt bloku
   dopiero po kliknięciu, więc cofnięcie adresu od razu mogło zostawić plik pusty. */

const CZAS_ZYCIA_ADRESU_MS = 60_000;

/** Oddaje treść jako pobrany plik o podanej nazwie i typie. */
export function oddajPlikPrzegladarce(nazwa: string, tresc: BlobPart, typ: string): void {
  const adres = URL.createObjectURL(new Blob([tresc], { type: typ }));
  const odsylacz = document.createElement('a');
  odsylacz.href = adres;
  odsylacz.download = nazwa;
  odsylacz.hidden = true;
  document.body.appendChild(odsylacz);
  odsylacz.click();
  odsylacz.remove();
  globalThis.setTimeout(() => {
    URL.revokeObjectURL(adres);
  }, CZAS_ZYCIA_ADRESU_MS);
}
