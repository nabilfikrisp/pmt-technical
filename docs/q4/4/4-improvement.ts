type UsageRecord = {
  dataUsageMB: number;
};

export function getTotalUsageMB(records: UsageRecord[]): number {
  return records.reduce<number>((total, record): number => {
    total += record.dataUsageMB;
  });
}
