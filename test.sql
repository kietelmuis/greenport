-- 1. Lookup tables
INSERT INTO target_groups (name) VALUES
  ('MBO'),
  ('basisschool')
ON CONFLICT (name) DO NOTHING;

INSERT INTO sub_target_groups (target_group_id, name) VALUES
  ((SELECT id FROM target_groups WHERE name = 'MBO'), 'niveau 2 - 4'),
  ((SELECT id FROM target_groups WHERE name = 'MBO'), 'niveau 3 - 4'),
  ((SELECT id FROM target_groups WHERE name = 'basisschool'), 'bovenbouw')
ON CONFLICT (name) DO NOTHING;

INSERT INTO themes (name) VALUES
  ('tuinbouw'),
  ('bodem'),
  ('voedselketen'),
  ('bollenteelt'),
  ('voeding')
ON CONFLICT (name) DO NOTHING;

INSERT INTO format_types (name) VALUES
  ('workshop'),
  ('spel')
ON CONFLICT (name) DO NOTHING;

INSERT INTO duration_buckets (label, min_minutes, max_minutes) VALUES
  ('20 - 30 min', 20, 30),
  ('1 - 2 uur', 60, 120),
  ('> 2 uur', 120, NULL)
ON CONFLICT (label) DO NOTHING;

INSERT INTO organizers (name) VALUES
  ('Yuverta Aalsmeer/Vonk'),
  ('Vonk'),
  ('Vonk/ BEET'),
  ('Fieldlab Bol')
ON CONFLICT (name) DO NOTHING;

-- 2. Eerste 5 activiteiten in het Nederlands
INSERT INTO activities (
  card_code,
  title,
  description,
  requirements,
  url,
  contact_person,
  contact_email,
  organizer_id,
  target_group_id,
  sub_target_group_id,
  theme_id,
  format_type_id,
  duration_bucket_id
) VALUES
(
  'workshop drones - MBO - tuinbouw - 20 - 30 min',
  'workshop drones',
  'Tijdens deze workshop verken je een groene omgeving met een drone en leer je insecten herkennen in de land- en tuinbouw. Je lokaliseert met de drone insecten en bepaalt met een insectengids of het gaat om een ''vriend'' of een ''vijand'' van de plant. De workshop duurt circa 30 minuten en is geschikt voor beurzen, events en het onderwijs.',
  'drones, controler, groene (planten) omgeving, insecten, boekjes, laptop/ipad(scherm), ruimte (5m2), ervaren begeleider.',
  NULL,
  'Tim Snijders',
  NULL,
  (SELECT id FROM organizers WHERE name = 'Yuverta Aalsmeer/Vonk'),
  (SELECT id FROM target_groups WHERE name = 'MBO'),
  NULL,
  (SELECT id FROM themes WHERE name = 'tuinbouw'),
  (SELECT id FROM format_types WHERE name = 'workshop'),
  (SELECT id FROM duration_buckets WHERE label = '20 - 30 min')
),
(
  'bodem battle - MBO - bodem - 1 - 2 uur',
  'bodem battle',
  'De BodemBattle is een spel waarin jongeren elkaar in teams uitdagen met hun kennis van de bodem via de categorieën Battle, Dilemma, Vragen, Tekenen en Pech of Kans. Zo krijgen zij inzicht in verdichting, organische stof, pH-waardes en verzilting. Het spel duurt 2 uur.',
  'Spelbord met diverse activiteiten, ruimte (klaslokaal), begeleider. Spel is in eigendom van Vonk.',
  NULL,
  NULL,
  NULL,
  (SELECT id FROM organizers WHERE name = 'Vonk'),
  (SELECT id FROM target_groups WHERE name = 'MBO'),
  (SELECT id FROM sub_target_groups WHERE name = 'niveau 2 - 4'),
  (SELECT id FROM themes WHERE name = 'bodem'),
  (SELECT id FROM format_types WHERE name = 'spel'),
  (SELECT id FROM duration_buckets WHERE label = '1 - 2 uur')
),
(
  'Lot van Laagland - MBO - voedselketen - > 2 uur',
  'Lot van Laagland',
  'In ''Het lot van Laagland'' kies je een rol binnen het voedselsysteem: consument, boer, supermarkt, verwerker, haven of toeleverancier. Door onderhandelen, samenwerken en verduurzamen probeer je met 9 tot 20 spelers in drie uur te zorgen voor gezonde mensen, een sterke economie en mooie natuur.',
  'Koffer met het spel, meerdere (getrainde) begeleiders. 9 tot 20 mensen. Spel is verkrijgbaar bij Vonk.',
  'https://hotspotduurzaamvoedselsysteem.nl/themas/het-lot-van-laagland',
  NULL,
  NULL,
  (SELECT id FROM organizers WHERE name = 'Vonk/ BEET'),
  (SELECT id FROM target_groups WHERE name = 'MBO'),
  NULL,
  (SELECT id FROM themes WHERE name = 'voedselketen'),
  (SELECT id FROM format_types WHERE name = 'spel'),
  (SELECT id FROM duration_buckets WHERE label = '> 2 uur')
),
(
  'Bloom en Trade spel - MBO - bollenteelt - 1 - 2 uur',
  'Bloom en Trade spel',
  'In Bloom en Trade run je een onderneming in de tulpensector en kies je tussen schaal en efficiëntie of waarde en biologische teelt. Elke ronde reageer je op invloeden van buitenaf en maak je strategische keuzes tussen direct verdienen, investeren en samenwerken in de keten.',
  'Spel, spelleider.',
  NULL,
  'Sijbren Mulder',
  'sijbren@reflexgamechanger.nl',
  (SELECT id FROM organizers WHERE name = 'Fieldlab Bol'),
  (SELECT id FROM target_groups WHERE name = 'MBO'),
  (SELECT id FROM sub_target_groups WHERE name = 'niveau 3 - 4'),
  (SELECT id FROM themes WHERE name = 'bollenteelt'),
  (SELECT id FROM format_types WHERE name = 'spel'),
  (SELECT id FROM duration_buckets WHERE label = '1 - 2 uur')
),
(
  'Agrivoed - basisschool - voeding - 20 - 30 min',
  'Agrivoed',
  'Agrivoed is een interactieve serious game waarin jongeren van 10 tot 12 jaar in 3 teams ontdekken welke gewassen in Noord-Holland groeien en hoe voedselproductie werkt. Door verwonderingsvragen te beantwoorden bewegen ze richting de finish en leren ze samenwerken onder druk.',
  'Spelbord + spelmaterialen, begeleider, handleiding. Contact via de website.',
  NULL,
  NULL,
  NULL,
  (SELECT id FROM organizers WHERE name = 'Vonk'),
  (SELECT id FROM target_groups WHERE name = 'basisschool'),
  (SELECT id FROM sub_target_groups WHERE name = 'bovenbouw'),
  (SELECT id FROM themes WHERE name = 'voeding'),
  (SELECT id FROM format_types WHERE name = 'spel'),
  (SELECT id FROM duration_buckets WHERE label = '20 - 30 min')
)
ON CONFLICT (card_code) DO NOTHING;

-- 3. Standaard pagina-editor (organisatie Vonk), wachtwoord: wachtwoord
INSERT INTO page_editors (email, password_hash, organizer_id) VALUES
  ('editor@example.test', '$2b$10$dRPgDvCX6qU.IN9oqQDVi.AWjVDyVgncMG6HA77zWqW.GNy.Hhyzm', (SELECT id FROM organizers WHERE name = 'Vonk'))
ON CONFLICT (email) DO NOTHING;
