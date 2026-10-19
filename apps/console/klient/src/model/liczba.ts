/* Liczba dziesiętna wpisana przez Operatora w polu tekstowym. Polszczyzna pisze
   ułamek z przecinkiem („0,5"), a `Number.parseFloat` i `Number` zatrzymują się
   na nim: pierwsze oddaje 0, drugie nie-liczbę, i obie wartości wychodziły
   dalej jako parametr operacji (albo znikały z żądania bez śladu). */

/** Liczba z zapisu z kropką albo przecinkiem; zapis niebędący liczbą daje `NaN`. */
export function liczbaDziesietna(tekst: string): number {
  return Number.parseFloat(tekst.trim().replace(',', '.'));
}

/** Liczba z zapisu z kropką albo przecinkiem w całości; reszta po liczbie (np. „2x") to `NaN`. */
export function liczbaDziesietnaScisle(tekst: string): number {
  const zapis = tekst.trim().replace(',', '.');
  if (!/^[+-]?(\d+\.?\d*|\.\d+)(e[+-]?\d+)?$/i.test(zapis)) return Number.NaN;
  return Number(zapis);
}
