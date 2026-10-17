/**
 * Ogłoszenie dla Operatora. Jedyne miejsce, w którym klient sięga po obiekt globalny powłoki
 * (`dnToast` biblioteki); rodzaj komunikatu nazywa wagę zdarzenia.
 */

/** Rodzaje komunikatu, które rozpoznaje biblioteka okna. */
export type RodzajOgloszenia = 'informacja' | 'ostrzezenie' | 'blad';

/** Czas stania komunikatu na ekranie w milisekundach. */
const CZAS_STANIA = 4200;

/** Ogłasza rzecz Operatorowi. Okno bez wpiętego obiektu globalnego powłoki milczy — brak komunikatu nie zatrzymuje czynności. */
export function oglos(tytul: string, tresc: string, rodzaj: RodzajOgloszenia = 'informacja'): void {
  const globalne = globalThis as {
    dnToast?: (tytul: string, tresc: string, rodzaj: string, ms: number) => void;
  };
  globalne.dnToast?.(tytul, tresc, rodzaj, CZAS_STANIA);
}
