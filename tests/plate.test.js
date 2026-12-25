import test from 'node:test';
import assert from 'node:assert/strict';
import { normalizePlate, validPlate } from '../src/plate.js';

test('normalizes lookalike letters and preserves region zeroes', () => {
  assert.equal(normalizePlate('х 123 xX-05'), 'Х123ХХ05');
  for (const p of ['А001ОО01', 'x123xx05', 'Е777КХ77', 'Х123ХХ777']) assert.ok(validPlate(p), p);
  for (const p of ['А000ОО77','Х123ХХ00','X123XX077','Х123ХХ7','Х123ХХ7777','Q123OO01','А1234А77']) assert.ok(!validPlate(p),p);
});
