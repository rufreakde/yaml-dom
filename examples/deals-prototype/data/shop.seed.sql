-- Source of data/shop.sqlite. Every brand and product here is invented.
-- Rebuild the database with:
--   python -c "import sqlite3,os; os.path.exists('data/shop.sqlite') and os.remove('data/shop.sqlite'); sqlite3.connect('data/shop.sqlite').executescript(open('data/shop.seed.sql', encoding='utf-8').read())"
CREATE TABLE departments (
  position INTEGER PRIMARY KEY,
  slug     TEXT NOT NULL UNIQUE,
  label    TEXT NOT NULL
);

CREATE TABLE deals (
  position    INTEGER PRIMARY KEY,
  slug        TEXT NOT NULL UNIQUE,
  title       TEXT NOT NULL,
  department  TEXT NOT NULL REFERENCES departments(slug),
  price       TEXT NOT NULL,     -- display text; yamldom has no value formatting
  was         TEXT NOT NULL,
  price_value REAL NOT NULL,     -- the same price as a number, for filtering
  discount    INTEGER NOT NULL,
  rating      REAL NOT NULL,
  reviews     INTEGER NOT NULL,
  claimed     INTEGER NOT NULL,  -- percent
  hours_left  INTEGER NOT NULL,
  label       TEXT NOT NULL,
  description TEXT NOT NULL
);

INSERT INTO departments (position, slug, label) VALUES
  (1, 'kitchen', 'Kitchen'),
  (2, 'home', 'Home'),
  (3, 'garden', 'Garden'),
  (4, 'electronics', 'Electronics'),
  (5, 'sports', 'Sports & outdoors'),
  (6, 'toys', 'Toys & games');

INSERT INTO deals (position, slug, title, department, price, was, price_value, discount, rating, reviews, claimed, hours_left, label, description) VALUES
  (1,  'tavolin-kettle',      'Tavolin gooseneck kettle, 1 litre, matt steel',          'kitchen',     '34.99',  '49.99',  34.99,  30, 4.6, 1284, 62, 5,  'Limited time deal', 'A slim spout for slow, even pouring, a wooden handle that stays cool, and a base that works on every hob.'),
  (2,  'tavolin-knife-set',   'Tavolin three-piece knife set with beech block',         'kitchen',     '59.00',  '99.00',  59.00,  40, 4.4, 512,  41, 11, 'Limited time deal', 'Chef, bread and paring knife, forged from a single piece of steel, with a block that takes little room.'),
  (3,  'brumelle-press',      'Brumelle coffee press, 800 ml, double wall',             'kitchen',     '22.49',  '29.99',  22.49,  25, 4.2, 2301, 78, 3,  'Deal of the day',   'Keeps coffee hot for an hour and the outside cool to the touch. Dishwasher safe.'),
  (4,  'velkano-throw',       'Velkano wool-blend throw, 130 x 180 cm, moss',           'home',        '44.90',  '89.90',  44.90,  50, 4.7, 876,  55, 20, 'Limited time deal', 'Heavy enough for winter and soft enough for a sofa, woven in a herringbone pattern.'),
  (5,  'velkano-lamp',        'Velkano desk lamp with dimmer and warm light',           'home',        '27.99',  '39.99',  27.99,  30, 4.3, 1940, 33, 9,  'Limited time deal', 'Three brightness levels, a weighted base and a head that turns through 270 degrees.'),
  (6,  'lumenka-string',      'Lumenka outdoor string lights, 10 m, 50 bulbs',          'garden',      '18.69',  '21.99',  18.69,  15, 4.1, 3312, 12, 30, 'Limited time deal', 'Weatherproof, shatterproof bulbs on a dark green cable, with a timer that switches off after six hours.'),
  (7,  'fjellmark-secateurs', 'Fjellmark bypass secateurs with replaceable blade',      'garden',      '16.49',  '21.99',  16.49,  25, 4.8, 640,  69, 7,  'Deal of the day',   'Cuts branches up to 20 mm cleanly. Every part can be replaced, so they last for decades.'),
  (8,  'fjellmark-planter',   'Fjellmark raised planter, larch, 120 x 40 cm',           'garden',      '79.00',  '119.00', 79.00,  34, 4.5, 221,  24, 44, 'Limited time deal', 'Untreated larch that weathers to silver. Assembles without tools in ten minutes.'),
  (9,  'okaru-earbuds',       'Okaru wireless earbuds with 30-hour case',               'electronics', '39.99',  '79.99',  39.99,  50, 4.0, 5123, 84, 2,  'Limited time deal', 'Six hours on a charge and four more charges in the case. Fits small ears.'),
  (10, 'okaru-speaker',       'Okaru portable speaker, splash proof, sand',             'electronics', '54.00',  '72.00',  54.00,  25, 4.4, 1412, 47, 16, 'Limited time deal', 'Twelve hours of playback, a loop for hanging, and two can be paired for stereo.'),
  (11, 'zephra-powerbank',    'Zephra power bank, 20000 mAh, two ports',                'electronics', '25.19',  '35.99',  25.19,  30, 4.5, 2876, 58, 12, 'Deal of the day',   'Charges a phone four times. Shows the remaining charge as a number, not as dots.'),
  (12, 'pindle-mat',          'Pindle exercise mat, 6 mm, non-slip, slate',             'sports',      '19.99',  '33.99',  19.99,  41, 4.3, 1765, 36, 26, 'Limited time deal', 'Dense enough for knees, light enough to carry, and it lies flat from the first day.'),
  (13, 'pindle-bottle',       'Pindle insulated bottle, 750 ml, keeps cold 24 h',       'sports',      '14.39',  '17.99',  14.39,  20, 4.6, 4102, 21, 35, 'Limited time deal', 'A wide mouth for ice, a lid that does not leak in a bag, and a finish that does not chip.'),
  (14, 'fjellmark-daypack',   'Fjellmark day pack, 22 litres, with rain cover',         'sports',      '48.75',  '75.00',  48.75,  35, 4.7, 934,  73, 6,  'Limited time deal', 'A back panel that lets air through, a sleeve for a laptop or a water bladder, and a whistle on the chest strap.'),
  (15, 'brumelle-blocks',     'Brumelle wooden building blocks, 100 pieces',            'toys',        '23.99',  '31.99',  23.99,  25, 4.9, 1503, 49, 18, 'Deal of the day',   'Solid beech in eight shapes, with a cotton bag for tidying up. From 18 months.'),
  (16, 'quillo-cards',        'Quillo card game for 2 to 6 players, family edition',    'toys',        '8.99',   '14.99',  8.99,   40, 4.2, 2210, 66, 4,  'Limited time deal', 'Explained in two minutes and played in twenty. Small enough for a coat pocket.');
