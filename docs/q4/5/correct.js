function getTotalUsageMB(records) {
  return records.reduce((total, record) => {
    return total + record.dataUsageMB;
  }, 0);
}
