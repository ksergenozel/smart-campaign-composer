UPDATE users
SET first_name = (ARRAY['Ece','Emir','Deniz','Ayşe Nur','Mehmet Ali','Gülşah','Abdurrahman'])[1 + split_part(id, '-', 2)::integer % 7] || ' ' || split_part(id, '-', 2),
    last_name = (ARRAY['Ak','Demir','Özdemir','Yıldırım','Karaosmanoğlu'])[1 + split_part(id, '-', 2)::integer % 5],
    city = CASE WHEN split_part(id, '-', 2)::integer <= 220 THEN 'Eskişehir' ELSE 'Kocaeli' END,
    preferred_language = CASE WHEN split_part(id, '-', 2)::integer <= 220 THEN 'tr'
        ELSE (ARRAY['tr','fr','it','de',NULL])[1 + split_part(id, '-', 2)::integer % 5] END,
    sms_opt_in = split_part(id, '-', 2)::integer % 4 <> 0,
    email_opt_in = split_part(id, '-', 2)::integer % 6 <> 0
WHERE id IN (SELECT 'seed-' || i FROM generate_series(101, 364) i);
