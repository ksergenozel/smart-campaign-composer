ALTER TABLE delivery_jobs ADD COLUMN variant text CHECK (variant IN ('A', 'B'));
