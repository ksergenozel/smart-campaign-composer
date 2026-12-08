UPDATE users u
SET phone = 'demo-sms:' || lpad(i::text, 4, '0')
FROM generate_series(1, 2992) i
WHERE u.id = 'seed-' || i AND u.phone = '+1202555' || lpad((100+i%100)::text, 4, '0');

UPDATE users u
SET phone = phones.new_phone
FROM (VALUES
    ('seed-case-edge', '+12025550101', 'demo-sms:2993'),
    ('seed-case-bought', '+12025550103', 'demo-sms:2994')
) AS phones(id, old_phone, new_phone)
WHERE u.id = phones.id AND u.phone = phones.old_phone;
