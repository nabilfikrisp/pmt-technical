-- +goose Up
CREATE SEQUENCE subscriber_id_seq;

CREATE TABLE subscribers (
    id TEXT COLLATE "C" PRIMARY KEY DEFAULT (
        'SUB' || regexp_replace(nextval('subscriber_id_seq')::text, '^([0-9])$', E'0\\1')
    ),
    name TEXT NOT NULL,
    plan TEXT NOT NULL CHECK (plan IN ('Basic', 'Premium', 'Family')),
    activation_date DATE NOT NULL
);

CREATE TABLE usages (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    subscriber_id TEXT NOT NULL CHECK (btrim(subscriber_id) <> ''),
    call_minutes BIGINT NOT NULL CHECK (call_minutes >= 0),
    sms_count BIGINT NOT NULL CHECK (sms_count >= 0),
    data_usage_mb BIGINT NOT NULL CHECK (data_usage_mb >= 0),
    "timestamp" TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT usages_subscriber_id_fkey
        FOREIGN KEY (subscriber_id) REFERENCES subscribers (id) ON DELETE RESTRICT
);

CREATE INDEX usages_subscriber_id_id_idx ON usages (subscriber_id, id);

INSERT INTO subscribers (name, plan, activation_date)
SELECT name, plan, activation_date
FROM (VALUES
    (1, 'Amir', 'Basic', DATE '2023-01-12'),
    (2, 'Sari', 'Premium', DATE '2022-05-03'),
    (3, 'Budi', 'Basic', DATE '2024-09-20'),
    (4, 'Dewi', 'Family', DATE '2021-02-15'),
    (5, 'Rian', 'Premium', DATE '2023-08-08'),
    (6, 'Nia', 'Basic', DATE '2024-11-30')
) AS seed (seed_order, name, plan, activation_date)
ORDER BY seed_order;

INSERT INTO usages (subscriber_id, call_minutes, sms_count, data_usage_mb, "timestamp") VALUES
    ('SUB01', 40, 10, 1500, '2025-08-01 08:00:00+00'),
    ('SUB01', 35, 8, 1200, '2025-08-01 12:00:00+00'),
    ('SUB02', 90, 20, 6000, '2025-08-01 08:00:00+00'),
    ('SUB02', 85, 18, 5800, '2025-08-01 12:00:00+00'),
    ('SUB03', 20, 5, 500, '2025-08-01 08:00:00+00'),
    ('SUB04', 150, 30, 9000, '2025-08-01 08:00:00+00'),
    ('SUB05', 70, 15, 5000, '2025-08-01 08:00:00+00'),
    ('SUB06', 25, 6, 700, '2025-08-01 08:00:00+00');

-- +goose Down
DROP TABLE usages;
DROP TABLE subscribers;
DROP SEQUENCE subscriber_id_seq;
