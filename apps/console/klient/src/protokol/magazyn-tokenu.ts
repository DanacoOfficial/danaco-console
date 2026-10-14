// Magazyn tokenu sesji bramki między uruchomieniami strony.
//
// Token trzymany wyłącznie w pamięci modułu ginął przy każdym przeładowaniu
// dokumentu. Na telefonie przeładowanie nie jest wyborem Operatora: system
// odrzuca kartę odłożoną w tle i przy powrocie wczytuje ją od nowa, więc
// aplikacja startowała od bramki, choć sesja po stronie rdzenia trwała dalej.
//
// Trwałość idzie za rozstrzygnięciem Operatora, które rdzeń oddaje w czasie
// wygaśnięcia sesji: sesja długa („nie wylogowuj mnie na tym urządzeniu") leży
// w magazynie trwałym, sesja zwykła w magazynie karty. Obie przeżywają
// przeładowanie; druga kończy się razem z kartą, tak jak Operator wskazał.

/** Klucz zapisu tokenu sesji bramki. */
const KLUCZ = 'dn-token-bramki';

/** Próg, powyżej którego sesję uznaje się za wskazaną jako trwała. */
const PROG_SESJI_DLUGIEJ_MS = 24 * 60 * 60 * 1000;

interface ZapisTokenu {
  token: string;
  urzadzenie: string;
  wygasa: number;
}

function magazyny(): Storage[] {
  const wykaz: Storage[] = [];
  try {
    if (globalThis.localStorage) wykaz.push(globalThis.localStorage);
  } catch {
    // Magazyn odmówiony przez przeglądarkę zostawia sesję na czas uruchomienia.
  }
  try {
    if (globalThis.sessionStorage) wykaz.push(globalThis.sessionStorage);
  } catch {
    // Jak wyżej.
  }
  return wykaz;
}

function trwaly(wygasa: number): boolean {
  return wygasa - Date.now() > PROG_SESJI_DLUGIEJ_MS;
}

/** Odkłada token; sesja długa idzie do magazynu trwałego, zwykła do magazynu karty. */
export function odlozToken(token: string, urzadzenie: string, wygasa: number): void {
  zapomnijToken();
  const zapis: ZapisTokenu = { token, urzadzenie, wygasa };
  const [trwalyMagazyn, magazynKarty] = magazyny();
  const cel = trwaly(wygasa) ? trwalyMagazyn : (magazynKarty ?? trwalyMagazyn);
  try {
    cel?.setItem(KLUCZ, JSON.stringify(zapis));
  } catch {
    // Zapis odmówiony zostawia sesję na czas uruchomienia.
  }
}

/** Token odłożony przy poprzednim uruchomieniu; pustka, gdy go nie ma albo wygasł. */
export function podjetyToken(): ZapisTokenu | null {
  for (const magazyn of magazyny()) {
    let zapisane: string | null = null;
    try {
      zapisane = magazyn.getItem(KLUCZ);
    } catch {
      continue;
    }
    if (zapisane === null || zapisane === '') continue;
    const zapis = rozbierz(zapisane);
    if (zapis === null || zapis.wygasa <= Date.now()) {
      try {
        magazyn.removeItem(KLUCZ);
      } catch {
        // Bez skutku: wpis nieczytelny i tak nie zostanie użyty.
      }
      continue;
    }
    return zapis;
  }
  return null;
}

/** Zdejmuje token ze wszystkich magazynów; woła się przy wylogowaniu i unieważnieniu. */
export function zapomnijToken(): void {
  for (const magazyn of magazyny()) {
    try {
      magazyn.removeItem(KLUCZ);
    } catch {
      // Bez skutku.
    }
  }
}

function rozbierz(zapisane: string): ZapisTokenu | null {
  try {
    const wartosc: unknown = JSON.parse(zapisane);
    if (typeof wartosc !== 'object' || wartosc === null) return null;
    const { token, urzadzenie, wygasa } = wartosc as Partial<ZapisTokenu>;
    if (typeof token !== 'string' || token === '') return null;
    if (typeof wygasa !== 'number') return null;
    return { token, urzadzenie: typeof urzadzenie === 'string' ? urzadzenie : '', wygasa };
  } catch {
    return null;
  }
}
