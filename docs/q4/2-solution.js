function getTotalUsageMB(records) {
  return records.reduce((total, record) => {
    return total + record.dataUsageMB;
  }, 0);
}

const records = [{ dataUsageMB: 10 }, { dataUsageMB: 20 }];
console.log(getTotalUsageMB(records));
