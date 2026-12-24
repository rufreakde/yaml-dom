-- Source of data/shop.sqlite. Rebuild the database with:
--   python -c "import sqlite3,os; os.path.exists('data/shop.sqlite') and os.remove('data/shop.sqlite'); sqlite3.connect('data/shop.sqlite').executescript(open('data/shop.seed.sql', encoding='utf-8').read())"
-- price and was are TEXT so that "89.00" stays exactly that: yamldom has no value formatting.
CREATE TABLE products (
  position    INTEGER PRIMARY KEY,
  slug        TEXT NOT NULL UNIQUE,
  name        TEXT NOT NULL,
  image       TEXT NOT NULL,
  price       TEXT NOT NULL,
  was         TEXT,
  badge       TEXT,
  description TEXT NOT NULL
);

INSERT INTO products (position, slug, name, image, price, was, badge, description) VALUES
  (1, 'wool-blanket', 'Wool blanket',     '/assets/wool-blanket.svg', '89.00', '119.00', 'Sale', 'Woven from undyed lambswool. Heavy enough for winter, soft enough for a sofa.'),
  (2, 'oak-tray',     'Oak serving tray', '/assets/oak-tray.svg',     '42.00', NULL,     NULL,   'Turned from a single piece of oak and finished with food-safe oil.'),
  (3, 'stone-mug',    'Stoneware mug',    '/assets/stone-mug.svg',    '18.00', NULL,     'New',  'Thrown by hand, glazed inside, left raw outside.'),
  (4, 'linen-apron',  'Linen apron',      '/assets/linen-apron.svg',  '35.00', NULL,     NULL,   'Washed linen with a crossed back and two deep pockets.');
