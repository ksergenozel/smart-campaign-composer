package audience

import (
	"context"
	"database/sql"
	"time"
)

func Seed(ctx context.Context, db *sql.DB, at time.Time) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Reserve a few stable users for catalog boundary cases; never reuse demo-* IDs.
	if _, err = tx.ExecContext(ctx, `
  INSERT INTO users (id,first_name,last_name,email,phone,city,sms_opt_in,email_opt_in,preferred_language)
  SELECT 'seed-'||i, (ARRAY['Ece','Emir','Deniz','Ayşe Nur','Mehmet Ali','Gülşah','Abdurrahman'])[1+i%7] || ' ' || i,
         (ARRAY['Ak','Demir','Özdemir','Yıldırım','Karaosmanoğlu'])[1+i%5], 'user-'||i||'@example.invalid',
         'demo-sms:'||lpad(i::text,4,'0'),
         CASE WHEN i IN (2,4,6,10) THEN 'Antalya' WHEN i BETWEEN 101 AND 220 THEN 'Eskişehir'
              WHEN i BETWEEN 221 AND 364 THEN 'Kocaeli' WHEN i BETWEEN 401 AND 460 THEN 'İstanbul'
              WHEN i BETWEEN 3001 AND 3350 THEN 'Samsun' ELSE (ARRAY['Bursa','Adana','Konya'])[1+i%3] END,
         CASE WHEN i BETWEEN 3001 AND 3350 THEN i <= 3250 WHEN i BETWEEN 101 AND 364 THEN i%4<>0 ELSE i%2=0 END,
         CASE WHEN i BETWEEN 3001 AND 3350 THEN i BETWEEN 3026 AND 3325 WHEN i BETWEEN 101 AND 364 THEN i%6<>0 ELSE i%4>=2 END,
         CASE WHEN i BETWEEN 101 AND 220 THEN 'tr' WHEN i BETWEEN 221 AND 364 THEN (ARRAY['tr','fr','it','de',NULL])[1+i%5]
              WHEN i=2 OR i BETWEEN 401 AND 460 OR i >= 3001 THEN 'tr' WHEN i=4 THEN 'fr' WHEN i=6 THEN 'it' END
  FROM generate_series(1,5000) i WHERE i NOT BETWEEN 2993 AND 3000
  ON CONFLICT (id) DO NOTHING;
  INSERT INTO users (id,first_name,last_name,email,phone,city,sms_opt_in,email_opt_in,preferred_language) VALUES
   ('seed-case-edge','Deniz','Özdemir',NULL,'demo-sms:2993','İstanbul',true,false,'tr'),
   ('seed-case-multi','Ece','Yılmaz','ece@example.invalid',NULL,'İstanbul',false,true,'tr'),
   ('seed-case-bought','Can','Demir','can@example.invalid','demo-sms:2994','İstanbul',true,true,'tr'),
   ('seed-case-past','Ada','Demir',NULL,NULL,'İstanbul',false,false,NULL),
   ('seed-case-no-history','Ege','Demir',NULL,NULL,'İstanbul',false,false,NULL),
   ('seed-case-no-event','Su','Demir',NULL,NULL,'İstanbul',false,false,NULL),
   ('seed-case-ankara','Arda','Demir',NULL,NULL,'Ankara',false,false,NULL),
   ('seed-case-izmir','İpek','Demir',NULL,NULL,'İzmir',false,false,NULL)
  ON CONFLICT (id) DO NOTHING`); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `
  INSERT INTO events (id,user_id,type,occurred_at)
  -- Keep fresh carts off the exact 30-day start so the first preview matches the seed reference.
  SELECT 'seed-cart-'||i, 'seed-'||i, 'cart_add', $1::timestamptz - (CASE WHEN i%45=29 THEN 29 ELSE 1+i%45 END)*interval '1 day'
  FROM generate_series(1,5000) i WHERE i NOT BETWEEN 2993 AND 3000 AND i%3<>0
  UNION ALL
  SELECT 'seed-purchase-'||i, 'seed-'||i, 'purchase', $1::timestamptz - (1+i%40)*interval '1 day'
  FROM generate_series(1,5000) i WHERE i NOT BETWEEN 2993 AND 3000 AND i%4=0
  UNION ALL
  SELECT 'seed-case-event-'||suffix, 'seed-case-'||person, kind, $1::timestamptz + shift
  FROM (VALUES
   ('edge','edge','cart_add',interval '-29 days'),
   ('multi-edge','multi','cart_add',interval '-12 hours'),
   ('multi-cart','multi','cart_add',interval '-2 hours'),
   ('multi-old','multi','purchase',interval '-31 days'),
   ('bought-cart','bought','cart_add',interval '-5 days'),
   ('bought-purchase','bought','purchase',interval '-2 days'),
   ('past','past','cart_add',interval '-31 days')
  ) AS cases(suffix,person,kind,shift)
  ON CONFLICT (id) DO NOTHING`, at.UTC().Truncate(time.Microsecond)); err != nil {
		return err
	}
	return tx.Commit()
}
