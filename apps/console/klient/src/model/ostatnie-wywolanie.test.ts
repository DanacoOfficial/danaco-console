import { test } from 'node:test';
import assert from 'node:assert/strict';
import { utworzStraznikaOdswiezen } from './ostatnie-wywolanie.ts';

test('wypełnia tylko ostatnie z odświeżeń będących w locie', () => {
  const straznik = utworzStraznikaOdswiezen();
  const pierwsze = straznik.zacznij();
  const drugie = straznik.zacznij();
  assert.equal(pierwsze(), false);
  assert.equal(drugie(), true);
});

test('odświeżenie samotne zostaje aktualne po odpowiedzi', () => {
  const straznik = utworzStraznikaOdswiezen();
  const jedyne = straznik.zacznij();
  assert.equal(jedyne(), true);
  assert.equal(jedyne(), true);
});

test('wykaz odświeżany dwa razy naraz dostaje wiersze raz', async () => {
  const wykaz: string[] = [];
  const straznik = utworzStraznikaOdswiezen();
  async function odswiez(): Promise<void> {
    const aktualne = straznik.zacznij();
    wykaz.length = 0;
    await Promise.resolve();
    if (!aktualne()) return;
    wykaz.push('a', 'b');
  }
  await Promise.all([odswiez(), odswiez(), odswiez()]);
  assert.deepEqual(wykaz, ['a', 'b']);
});
