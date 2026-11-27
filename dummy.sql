-- 500 dummy activities for testing pagination and filters.
-- Run after test.sql (it relies on its lookup rows): sqlite3 greenport.db < dummy.sql
-- Remove again with: DELETE FROM activities WHERE card_code LIKE 'dummy-%';
WITH RECURSIVE n(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM n WHERE i < 500),
words(k, onderwerp) AS (VALUES
  (0, 'kas'), (1, 'compost'), (2, 'bijen'), (3, 'tulpen'), (4, 'regenwater'),
  (5, 'moestuin'), (6, 'zaden'), (7, 'wormen'), (8, 'kruiden'), (9, 'oogst')),
-- number each lookup table 0..count-1 so rows can be picked with i % count
org AS (SELECT id, row_number() OVER (ORDER BY id) - 1 AS k, count(*) OVER () AS c FROM organizers),
tg  AS (SELECT id, row_number() OVER (ORDER BY id) - 1 AS k, count(*) OVER () AS c FROM target_groups),
stg AS (SELECT id, target_group_id, row_number() OVER (PARTITION BY target_group_id ORDER BY id) - 1 AS k,
               count(*) OVER (PARTITION BY target_group_id) AS c FROM sub_target_groups),
th  AS (SELECT id, row_number() OVER (ORDER BY id) - 1 AS k, count(*) OVER () AS c FROM themes),
ft  AS (SELECT id, row_number() OVER (ORDER BY id) - 1 AS k, count(*) OVER () AS c FROM format_types),
dur AS (SELECT id, row_number() OVER (ORDER BY id) - 1 AS k, count(*) OVER () AS c FROM duration_buckets)
INSERT INTO activities (
  card_code, title, description, requirements, prerequisites, language_code,
  url, contact_person, contact_email,
  organizer_id, target_group_id, sub_target_group_id, theme_id, format_type_id, duration_bucket_id
)
SELECT
  'dummy-' || n.i,
  CASE n.i % 2 WHEN 0 THEN 'Workshop ' ELSE 'Spel ' END || w.onderwerp || ' ' || n.i,
  'Testactiviteit ' || n.i || ' over ' || w.onderwerp || '. Deelnemers gaan zelf aan de slag en ontdekken hoe '
    || w.onderwerp || ' bijdraagt aan een duurzame groene keten. Deze tekst is dummy-inhoud om de lijst en paginering te testen.',
  CASE WHEN n.i % 3 = 0 THEN NULL ELSE 'Lokaal, begeleider, materiaal over ' || w.onderwerp || '.' END,
  CASE WHEN n.i % 4 = 0 THEN 'Geen voorkennis nodig.' ELSE NULL END,
  'nl',
  CASE WHEN n.i % 5 = 0 THEN 'https://example.com/activiteit-' || n.i ELSE NULL END,
  CASE WHEN n.i % 2 = 0 THEN 'Testpersoon ' || n.i ELSE NULL END,
  CASE WHEN n.i % 2 = 0 THEN 'test' || n.i || '@example.com' ELSE NULL END,
  org.id, tg.id,
  CASE WHEN n.i % 3 = 0 THEN NULL ELSE stg.id END,
  th.id, ft.id, dur.id
FROM n
JOIN words w ON w.k = n.i % 10
JOIN org ON org.k = n.i % org.c
JOIN tg  ON tg.k  = n.i % tg.c
JOIN th  ON th.k  = n.i % th.c
JOIN ft  ON ft.k  = (n.i / 2) % ft.c
JOIN dur ON dur.k = n.i % dur.c
LEFT JOIN stg ON stg.target_group_id = tg.id AND stg.k = (n.i / 2) % stg.c
WHERE true
ON CONFLICT (card_code) DO NOTHING;
