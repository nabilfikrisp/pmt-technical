const assert = require('node:assert/strict');
const { test } = require('node:test');

function getTotalUsageMB(records) {
  return records.reduce((total, record) => {
    total += record.dataUsageMB;
  });
}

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
