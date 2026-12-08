ALTER TABLE users ADD COLUMN preferred_language text
    CHECK (preferred_language ~ '^[a-z]{2,3}$');

UPDATE users SET preferred_language = 'tr'
WHERE id IN ('seed-case-edge', 'seed-case-multi', 'seed-case-bought');

UPDATE users SET city = 'Antalya', preferred_language = CASE id
    WHEN 'seed-2' THEN 'tr'
    WHEN 'seed-4' THEN 'fr'
    WHEN 'seed-6' THEN 'it'
    ELSE NULL
END WHERE id IN ('seed-2', 'seed-4', 'seed-6', 'seed-10');
