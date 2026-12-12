// @ts-check

/** @typedef {{ dataUsageMB: number }} UsageRecord */

/**
 * @param {UsageRecord[]} records
 * @returns {number}
 */
export function getTotalUsageMB(records) {
  return records.reduce(
    /**
     * @param {number} total
     * @param {UsageRecord} record
     * @returns {number}
     */
    (total, record) => {
      total += record.dataUsageMB;
    },
  );
}
