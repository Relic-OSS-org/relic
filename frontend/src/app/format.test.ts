import { test } from 'node:test';
import assert from 'node:assert/strict';
import { bytes, count, plural, greeting } from './format.ts';

test('bytes uses decimal units with one decimal under 100', () => {
  assert.equal(bytes(28_300_000_000), '28.3 GB');
  assert.equal(bytes(14_200_000_000), '14.2 GB');
  assert.equal(bytes(412_000_000_000), '412 GB');
  assert.equal(bytes(1_500_000), '1.5 MB');
  assert.equal(bytes(999), '999 bytes');
  assert.equal(bytes(1_000), '1.0 KB');
  assert.equal(bytes(2_000_000_000_000_000), '2000 TB');
});

test('bytes treats nothing, negatives and NaN as zero', () => {
  assert.equal(bytes(0), '0 GB');
  assert.equal(bytes(-5), '0 GB');
  assert.equal(bytes(Number.NaN), '0 GB');
});

test('count and plural', () => {
  assert.equal(count(13097), '13,097');
  assert.equal(plural(1, 'item'), '1 item');
  assert.equal(plural(1637, 'item'), '1,637 items');
  assert.equal(plural(2, 'photo and video', 'photos and videos'), '2 photos and videos');
});

test('greeting follows the clock', () => {
  assert.equal(greeting(9), 'Good morning');
  assert.equal(greeting(14), 'Good afternoon');
  assert.equal(greeting(20), 'Good evening');
  assert.equal(greeting(2), 'Good evening');
});
