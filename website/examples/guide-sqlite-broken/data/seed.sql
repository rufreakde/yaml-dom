CREATE TABLE cheeses (
  slug     TEXT PRIMARY KEY,
  name     TEXT NOT NULL,
  milk     TEXT NOT NULL,
  price    REAL NOT NULL,
  note     TEXT,
  position INTEGER NOT NULL
);

INSERT INTO cheeses VALUES
  ('ashby',  'Ashby Blue',    'cow',   6.5, 'Aged ten weeks', 1),
  ('marrow', 'Marrow Tomme',  'sheep', 7,   NULL,             2),
  ('pell',   'Pell Fresh',    'goat',  4.2, 'Made on Fridays', 3);
