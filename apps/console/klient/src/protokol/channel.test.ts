// Testy kanału na sztucznym transporcie: korelacja odpowiedzi, odmowy przy
// zerwaniu i porzuceniu ramki, odsiew komend spoza wykazu rdzenia.
import { afterEach, beforeEach, mock, test } from 'node:test';
import assert from 'node:assert/strict';
import { Command, EnvelopeStatus, ErrorCode } from '../../../shared/contract.ts';
import type { PowodPorzucenia, Transport } from '../polaczenie/socket.ts';
import { utworzMagistrale } from '../polaczenie/magistrala-zdarzen.ts';
import type { StanPolaczenia } from '../polaczenie/stan-polaczenia.ts';
import { utworzKanal, type Wynik } from './channel.ts';
import { TERMIN_ODPOWIEDZI_MS } from './korelacja.ts';
import { sesjaKlienta } from './sesja.ts';

function sztucznyTransport() {
  const ramki = utworzMagistrale<string>();
  const porzucone = utworzMagistrale<{ ramka: string; powod: PowodPorzucenia }>();
  const stany = utworzMagistrale<StanPolaczenia>();
  let stan: StanPolaczenia = 'rozlaczony';
  const wyslane: string[] = [];
  const powitania: string[] = [];
  const transport: Transport = {
    polacz: () => undefined,
    wznow: () => undefined,
    wyslij: (ramka) => void wyslane.push(ramka),
    wyslijPowitanie: (ramka) => void powitania.push(ramka),
    zwolnijWstrzymanie: () => undefined,
    naRamke: (s) => ramki.subskrybuj(s),
    naPorzucona: (s) => porzucone.subskrybuj((p) => s(p.ramka, p.powod)),
    naStan: (s) => {
      s(stan);
      return stany.subskrybuj(s);
    },
    stan: () => stan,
    oczekujace: () => 0,
    rozlacz: () => undefined,
  };
  return {
    transport,
    wyslane,
    powitania,
    odbierz: (koperta: object) => ramki.oglos(JSON.stringify(koperta)),
    odbierzSurowo: (ramka: string) => ramki.oglos(ramka),
    porzuc: (ramka: string, powod: PowodPorzucenia) => porzucone.oglos({ ramka, powod }),
    ustawStan: (nowy: StanPolaczenia) => {
      stan = nowy;
      stany.oglos(nowy);
    },
  };
}

beforeEach(() => {
  mock.timers.enable({ apis: ['setTimeout', 'Date'], now: 1_000_000 });
});

afterEach(() => {
  mock.timers.reset();
});

function idOstatniej(wyslane: string[]): string {
  const ramka = wyslane.at(-1);
  assert.ok(ramka, 'nic nie wysłano');
  return (JSON.parse(ramka) as { id: string }).id;
}

test('odpowiedź trafia do wołającego po identyfikatorze koperty', () => {
  const swiat = sztucznyTransport();
  const kanal = utworzKanal(swiat.transport, sesjaKlienta());
  const wyniki: Wynik<unknown>[] = [];
  kanal.wyslij(Command.ModuleList, {}, (wynik) => wyniki.push(wynik));
  const id = idOstatniej(swiat.wyslane);
  swiat.odbierz({
    type: Command.ModuleList,
    id,
    status: EnvelopeStatus.Ok,
    payload: { modules: [] },
    timestamp: 1,
  });
  assert.equal(wyniki.length, 1);
  assert.equal(wyniki[0].udany, true);
});

test('powitanie idzie osobną drogą transportu', () => {
  const swiat = sztucznyTransport();
  const kanal = utworzKanal(swiat.transport, sesjaKlienta());
  kanal.wyslij(Command.ConnectionHello, {
    clientId: 'k',
    clientVersion: '1',
    protocolVersion: '1.0',
  });
  assert.equal(swiat.powitania.length, 1);
  assert.equal(swiat.wyslane.length, 0);
});

test('odpowiedź po terminie nie dociera drugi raz do nikogo, a obietnica padła odmową', () => {
  const swiat = sztucznyTransport();
  const kanal = utworzKanal(swiat.transport, sesjaKlienta());
  const wyniki: Wynik<unknown>[] = [];
  const dowolne: string[] = [];
  kanal.naDowolny((koperta) => dowolne.push(koperta.type));
  kanal.wyslij(Command.ModuleList, {}, (wynik) => wyniki.push(wynik));
  const id = idOstatniej(swiat.wyslane);
  mock.timers.tick(TERMIN_ODPOWIEDZI_MS + 1);
  assert.equal(wyniki.length, 1);
  assert.equal(wyniki[0].udany, false);
  assert.equal(wyniki[0].blad?.code, ErrorCode.ChannelUnavailable);
  swiat.odbierz({ type: Command.ModuleList, id, status: EnvelopeStatus.Ok, timestamp: 2 });
  assert.equal(wyniki.length, 1);
  assert.deepEqual(dowolne, []);
  assert.equal(kanal.dziennikNieznanych().liczba(), 1);
});

test('zerwanie po pierwszym połączeniu odmawia wszystkim oczekującym, a stan przed połączeniem nie', () => {
  const swiat = sztucznyTransport();
  const kanal = utworzKanal(swiat.transport, sesjaKlienta());
  const wyniki: Wynik<unknown>[] = [];
  swiat.ustawStan('laczenie');
  kanal.wyslij(Command.ModuleList, {}, (wynik) => wyniki.push(wynik));
  assert.equal(wyniki.length, 0);
  swiat.ustawStan('polaczony');
  swiat.ustawStan('ponawianie');
  assert.equal(wyniki.length, 1);
  assert.equal(wyniki[0].udany, false);
  assert.equal(wyniki[0].blad?.retryable, true);
});

test('porzucenie ramki odmawia od razu, a nie po terminie', () => {
  const swiat = sztucznyTransport();
  const kanal = utworzKanal(swiat.transport, sesjaKlienta());
  const wyniki: Wynik<unknown>[] = [];
  kanal.wyslij(Command.ModuleList, {}, (wynik) => wyniki.push(wynik));
  swiat.porzuc(swiat.wyslane.at(-1) ?? '', 'przepelnienie');
  assert.equal(wyniki.length, 1);
  assert.equal(wyniki[0].udany, false);
  assert.equal(wyniki[0].blad?.code, ErrorCode.ChannelUnavailable);
});

test('komenda spoza wykazu rdzenia wraca odmową bez wysyłki, wykaz pusty niczego nie odsiewa', () => {
  const swiat = sztucznyTransport();
  const kanal = utworzKanal(swiat.transport, sesjaKlienta());
  const wyniki: Wynik<unknown>[] = [];
  kanal.wyslij(Command.ModuleList, {}, (wynik) => wyniki.push(wynik));
  assert.equal(swiat.wyslane.length, 1);
  kanal.zapamietajKomendy([Command.SessionList]);
  kanal.wyslij(Command.ModuleList, {}, (wynik) => wyniki.push(wynik));
  assert.equal(swiat.wyslane.length, 1);
  assert.equal(wyniki.at(-1)?.udany, false);
  assert.equal(wyniki.at(-1)?.blad?.code, ErrorCode.NotFound);
});

test('ramka nieczytelna nie zrywa kanału i ląduje w dzienniku nierozpoznanych', () => {
  const swiat = sztucznyTransport();
  const kanal = utworzKanal(swiat.transport, sesjaKlienta());
  swiat.odbierzSurowo('to nie jest json');
  swiat.odbierzSurowo(JSON.stringify([1, 2, 3]));
  swiat.odbierz({ id: 'bez-typu' });
  assert.equal(kanal.dziennikNieznanych().liczba(), 3);
});
