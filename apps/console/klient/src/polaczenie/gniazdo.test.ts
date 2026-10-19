// Testy transportu na sztucznym WebSocket i sztucznych zegarach: nie wymagają
// przeglądarki. Uruchomienie: `npm test` (Node ≥ 22.18 zdejmuje typy sam).
import { afterEach, beforeEach, mock, test } from 'node:test';
import assert from 'node:assert/strict';
import { utworzTransport, type PowodPorzucenia, type Transport } from './gniazdo.ts';
import type { PolitykaPonawiania } from './ponawianie.ts';

type Sluchacz = (zdarzenie: unknown) => void;

class SztucznyWebSocket {
  static CONNECTING = 0;
  static OPEN = 1;
  static CLOSING = 2;
  static CLOSED = 3;
  static instancje: SztucznyWebSocket[] = [];

  readyState = SztucznyWebSocket.CONNECTING;
  wyslane: string[] = [];
  private sluchacze = new Map<string, Sluchacz[]>();

  readonly url: string;

  constructor(url: string) {
    this.url = url;
    SztucznyWebSocket.instancje.push(this);
  }

  addEventListener(typ: string, sluchacz: Sluchacz): void {
    this.sluchacze.set(typ, [...(this.sluchacze.get(typ) ?? []), sluchacz]);
  }

  send(ramka: string): void {
    if (this.readyState !== SztucznyWebSocket.OPEN) throw new Error('InvalidStateError');
    this.wyslane.push(ramka);
  }

  close(): void {
    if (this.readyState === SztucznyWebSocket.CLOSED) return;
    this.readyState = SztucznyWebSocket.CLOSED;
    this.emituj('close', {});
  }

  otworz(): void {
    this.readyState = SztucznyWebSocket.OPEN;
    this.emituj('open', {});
  }

  zerwij(): void {
    this.readyState = SztucznyWebSocket.CLOSED;
    this.emituj('close', {});
  }

  odbierz(dane: unknown): void {
    this.emituj('message', { data: dane });
  }

  private emituj(typ: string, zdarzenie: unknown): void {
    for (const sluchacz of this.sluchacze.get(typ) ?? []) sluchacz(zdarzenie);
  }
}

const bezRozproszenia: PolitykaPonawiania = { opoznienie: (numer) => 100 * numer };

const globalny = globalThis as Record<string, unknown>;
const zachowane: Record<string, unknown> = {};
let widocznosc = 'visible';
let nasluchyOkna = new Map<string, Set<Sluchacz>>();
let nasluchyDokumentu = new Map<string, Set<Sluchacz>>();

function rejestr(mapa: Map<string, Set<Sluchacz>>) {
  return {
    addEventListener(typ: string, s: Sluchacz) {
      mapa.set(typ, (mapa.get(typ) ?? new Set()).add(s));
    },
    removeEventListener(typ: string, s: Sluchacz) {
      mapa.get(typ)?.delete(s);
    },
  };
}

beforeEach(() => {
  SztucznyWebSocket.instancje = [];
  widocznosc = 'visible';
  nasluchyOkna = new Map();
  nasluchyDokumentu = new Map();
  for (const klucz of ['WebSocket', 'document', 'addEventListener', 'removeEventListener']) {
    zachowane[klucz] = globalny[klucz];
  }
  globalny['WebSocket'] = SztucznyWebSocket;
  Object.assign(globalny, rejestr(nasluchyOkna));
  globalny['document'] = {
    get visibilityState() {
      return widocznosc;
    },
    ...rejestr(nasluchyDokumentu),
  };
  mock.timers.enable({ apis: ['setTimeout', 'setInterval', 'Date'], now: 1_000_000 });
});

afterEach(() => {
  mock.timers.reset();
  for (const [klucz, wartosc] of Object.entries(zachowane)) {
    if (wartosc === undefined) delete globalny[klucz];
    else globalny[klucz] = wartosc;
  }
});

function ostatnie(): SztucznyWebSocket {
  const ws = SztucznyWebSocket.instancje.at(-1);
  assert.ok(ws, 'brak gniazda');
  return ws;
}

function zapisujPorzucone(transport: Transport): Array<[string, PowodPorzucenia]> {
  const porzucone: Array<[string, PowodPorzucenia]> = [];
  transport.naPorzucona((ramka, powod) => porzucone.push([ramka, powod]));
  return porzucone;
}

test('ramka zwykła czeka na zwolnienie wstrzymania, powitanie wychodzi od razu po otwarciu', () => {
  const transport = utworzTransport('ws://rdzen/ws', bezRozproszenia);
  transport.polacz();
  transport.wyslij('komenda-1');
  transport.wyslijPowitanie('powitanie');
  ostatnie().otworz();
  assert.deepEqual(ostatnie().wyslane, ['powitanie']);
  transport.zwolnijWstrzymanie();
  assert.deepEqual(ostatnie().wyslane, ['powitanie', 'komenda-1']);
  transport.wyslij('komenda-2');
  assert.deepEqual(ostatnie().wyslane, ['powitanie', 'komenda-1', 'komenda-2']);
});

test('zerwanie po pierwszym połączeniu porzuca ramki oczekujące, a odłożone w ciszy czekają na nowe gniazdo', () => {
  const transport = utworzTransport('ws://rdzen/ws', bezRozproszenia);
  const porzucone = zapisujPorzucone(transport);
  transport.polacz();
  ostatnie().otworz();
  // Wychodzi do wstrzymania: ramka czeka w kolejce i zostaje porzucona przy zerwaniu.
  transport.wyslij('przed-zerwaniem');
  ostatnie().zerwij();
  assert.deepEqual(porzucone, [['przed-zerwaniem', 'zerwanie']]);
  transport.wyslij('w-ciszy');
  assert.equal(transport.oczekujace(), 1);
  mock.timers.tick(100);
  const nowe = ostatnie();
  assert.equal(SztucznyWebSocket.instancje.length, 2);
  nowe.otworz();
  transport.zwolnijWstrzymanie();
  assert.deepEqual(nowe.wyslane, ['w-ciszy']);
  assert.equal(porzucone.length, 1);
});

test('ramka odłożona w ponawianiu nie wychodzi po powrocie łączności, gdy stan zdążył się zmienić', () => {
  const transport = utworzTransport('ws://rdzen/ws', bezRozproszenia);
  const porzucone = zapisujPorzucone(transport);
  transport.polacz();
  ostatnie().otworz();
  transport.zwolnijWstrzymanie();
  ostatnie().zerwij();
  // Operator wymusza ponowienie, zanim minął odstęp: stan przechodzi na `laczenie`.
  transport.wyslij('odlozona');
  transport.wznow();
  assert.equal(transport.stan(), 'laczenie');
  assert.deepEqual(porzucone, [['odlozona', 'zerwanie']]);
});

test('sufit kolejki wypiera najstarszą ramkę jako przepełnienie', () => {
  const transport = utworzTransport('ws://rdzen/ws', bezRozproszenia);
  const porzucone = zapisujPorzucone(transport);
  transport.polacz();
  for (let i = 0; i < 257; i += 1) transport.wyslij(`r${i}`);
  assert.deepEqual(porzucone, [['r0', 'przepelnienie']]);
  assert.equal(transport.oczekujace(), 256);
});

test('ramka starsza niż zapora czasu jest porzucana przy zwolnieniu, nie wysyłana', () => {
  const transport = utworzTransport('ws://rdzen/ws', bezRozproszenia);
  const porzucone = zapisujPorzucone(transport);
  transport.polacz();
  transport.wyslij('stara');
  mock.timers.tick(21_000);
  transport.wyslij('swieza');
  ostatnie().otworz();
  transport.zwolnijWstrzymanie();
  assert.deepEqual(porzucone, [['stara', 'zapora-czasu']]);
  assert.deepEqual(ostatnie().wyslane, ['swieza']);
});

test('numer próby rośnie przy kolejnych zerwaniach i zeruje się po otwarciu', () => {
  const opoznienia: number[] = [];
  const transport = utworzTransport('ws://rdzen/ws', {
    opoznienie: (numer) => {
      opoznienia.push(numer);
      return 100;
    },
  });
  transport.polacz();
  ostatnie().zerwij();
  mock.timers.tick(100);
  ostatnie().zerwij();
  mock.timers.tick(100);
  ostatnie().otworz();
  ostatnie().zerwij();
  assert.deepEqual(opoznienia, [1, 2, 1]);
});

test('uśpienie maszyny (przerwa pulsu) zastępuje gniazdo nowym i nie zostawia starego', () => {
  const transport = utworzTransport('ws://rdzen/ws', bezRozproszenia);
  transport.polacz();
  const pierwsze = ostatnie();
  pierwsze.otworz();
  mock.timers.tick(5_000);
  // Zegar przeskakuje o minutę, jakby maszyna spała, a licznik tyknął dopiero po obudzeniu.
  mock.timers.setTime(Date.now() + 60_000);
  mock.timers.tick(5_000);
  assert.equal(SztucznyWebSocket.instancje.length, 2);
  assert.equal(pierwsze.readyState, SztucznyWebSocket.CLOSED);
});

test('rozlaczenie zdejmuje słuchaczy okna i dokumentu oraz licznik pulsu', () => {
  const transport = utworzTransport('ws://rdzen/ws', bezRozproszenia);
  transport.polacz();
  assert.ok((nasluchyOkna.get('online')?.size ?? 0) > 0);
  assert.ok((nasluchyDokumentu.get('visibilitychange')?.size ?? 0) > 0);
  transport.rozlacz();
  assert.equal(nasluchyOkna.get('online')?.size ?? 0, 0);
  assert.equal(nasluchyOkna.get('offline')?.size ?? 0, 0);
  assert.equal(nasluchyDokumentu.get('visibilitychange')?.size ?? 0, 0);
  assert.equal(transport.stan(), 'rozlaczony');
  // Brak planu ponowienia po rozłączeniu.
  mock.timers.tick(60_000);
  assert.equal(SztucznyWebSocket.instancje.length, 1);
});

test('bez adresu ramki wracają porzucone od razu', () => {
  const transport = utworzTransport('', bezRozproszenia);
  const porzucone = zapisujPorzucone(transport);
  transport.polacz();
  transport.wyslij('x');
  transport.wyslijPowitanie('h');
  assert.deepEqual(porzucone, [['x', 'zerwanie'], ['h', 'zerwanie']]);
  assert.equal(SztucznyWebSocket.instancje.length, 0);
});
