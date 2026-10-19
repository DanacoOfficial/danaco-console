import { test } from 'node:test';
import assert from 'node:assert/strict';
import { liczbaDziesietna, liczbaDziesietnaScisle } from './liczba.ts';

test('przecinek polski jest równoprawny z kropką', () => {
  assert.equal(liczbaDziesietna('0,5'), 0.5);
  assert.equal(liczbaDziesietna(' 1,25 '), 1.25);
  assert.equal(liczbaDziesietna('2.5'), 2.5);
  assert.equal(liczbaDziesietnaScisle('0,5'), 0.5);
});

test('zapis niebędący liczbą daje NaN, a nie zero', () => {
  assert.ok(Number.isNaN(liczbaDziesietna('')));
  assert.ok(Number.isNaN(liczbaDziesietna('abc')));
  assert.ok(Number.isNaN(liczbaDziesietnaScisle('')));
  assert.ok(Number.isNaN(liczbaDziesietnaScisle('abc')));
});

test('wariant ścisły odrzuca resztę po liczbie i zapisy szesnastkowe', () => {
  assert.ok(Number.isNaN(liczbaDziesietnaScisle('2x')));
  assert.ok(Number.isNaN(liczbaDziesietnaScisle('0x10')));
  assert.ok(Number.isNaN(liczbaDziesietnaScisle('1,2,3')));
  assert.ok(Number.isNaN(liczbaDziesietnaScisle('Infinity')));
  assert.equal(liczbaDziesietnaScisle('-3'), -3);
  assert.equal(liczbaDziesietnaScisle('1e3'), 1000);
  assert.equal(liczbaDziesietna('2x'), 2);
});
