function getTotalUsageMB(records) {
  return records.reduce((total, record) => {
    total += record.dataUsageMB;
  });
}

const records = [{ dataUsageMB: 10 }, { dataUsageMB: 20 }];
console.log(getTotalUsageMB(records));
