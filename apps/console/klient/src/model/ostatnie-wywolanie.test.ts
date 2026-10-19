import { test } from 'node:test';
import assert from 'node:assert/strict';
import { utworzGuardOdswiezen } from './ostatnie-wywolanie.ts';

test('wypełnia tylko ostatnie z odświeżeń będących w locie', () => {
  const guard = utworzGuardOdswiezen();
  const pierwsze = guard.zacznij();
  const drugie = guard.zacznij();
  assert.equal(pierwsze(), false);
  assert.equal(drugie(), true);
});

test('odświeżenie samotne zostaje aktualne po odpowiedzi', () => {
  const guard = utworzGuardOdswiezen();
  const jedyne = guard.zacznij();
  assert.equal(jedyne(), true);
  assert.equal(jedyne(), true);
});

test('wykaz odświeżany dwa razy naraz dostaje wiersze raz', async () => {
  const wykaz: string[] = [];
  const guard = utworzGuardOdswiezen();
  async function odswiez(): Promise<void> {
    const aktualne = guard.zacznij();
    wykaz.length = 0;
    await Promise.resolve();
    if (!aktualne()) return;
    wykaz.push('a', 'b');
  }
  await Promise.all([odswiez(), odswiez(), odswiez()]);
  assert.deepEqual(wykaz, ['a', 'b']);
});
