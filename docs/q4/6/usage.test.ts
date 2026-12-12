import assert from 'node:assert/strict';
import { test } from 'node:test';
import { getTotalUsageMB } from './usage.ts';

test('returns zero when there are no records', () => {
  assert.equal(getTotalUsageMB([]), 0);
});

test('returns the usage from a single record', () => {
  assert.equal(getTotalUsageMB([{ dataUsageMB: 10 }]), 10);
});

test('adds up the usage from multiple records', () => {
  const records = [{ dataUsageMB: 10 }, { dataUsageMB: 20 }];
  assert.equal(getTotalUsageMB(records), 30);
});
