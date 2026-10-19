/* Odświeżenie wykazu czyści go przed pytaniem rdzenia, a wypełnia po odpowiedzi.
   Dwa odświeżenia w locie (seria zdarzeń `*.changed`, kliknięcie w trakcie
   ładowania) czyściły go oba, zanim którekolwiek wypełniło, i oba dopisywały
   swoje wiersze — wykaz stał podwojony. Odpowiedź starsza niż ostatnie pytanie
   nie ma czego już wypełniać: wiersze stawia tylko ostatnie z odświeżeń. */

/** Guard odświeżeń jednego wykazu. */
export interface GuardOdswiezen {
  /** Zaczyna odświeżenie; zwrócona funkcja mówi, czy żadne nowsze nie zaczęło się od tej pory. */
  zacznij(): () => boolean;
}

export function utworzGuardOdswiezen(): GuardOdswiezen {
  let ostatnie = 0;
  return {
    zacznij() {
      ostatnie += 1;
      const moje = ostatnie;
      return () => moje === ostatnie;
    },
  };
}
