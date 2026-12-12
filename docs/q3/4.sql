SELECT s.id, s.name, SUM(u.data_usage_mb) as sum_data_usage_mb
FROM subscribers as s JOIN usages as u ON s.id = u.subscriber_id
GROUP BY s.id ORDER BY sum_data_usage_mb DESC LIMIT 3;