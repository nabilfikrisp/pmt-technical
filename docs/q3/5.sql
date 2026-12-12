SELECT sub_table.id, sub_table.name, sub_table.avg_call_minutes
FROM (
    SELECT s.id, s.name, AVG(u.call_minutes) as avg_call_minutes
    FROM subscribers as s JOIN usages as u ON s.id = u.subscriber_id
    GROUP BY s.id 
) as sub_table
WHERE avg_call_minutes <= 30;