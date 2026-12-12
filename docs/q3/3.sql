SELECT SUM(u.data_usage_mb) as sum_data_usage_mb
FROM subscribers as s LEFT JOIN usages as u ON s.id = u.subscriber_id
WHERE s.plan = 'Premium';