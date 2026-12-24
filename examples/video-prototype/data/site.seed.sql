-- Source of data/site.sqlite. Every channel, video, person and comment here is invented.
-- Rebuild the database with (run from the project folder):
--   python -c "import sqlite3,os; os.path.exists('data/site.sqlite') and os.remove('data/site.sqlite'); sqlite3.connect('data/site.sqlite').executescript(open('data/site.seed.sql', encoding='utf-8').read())"
-- All display text ("1.2M views", "3 days ago", "12:48") is written here already,
-- because yamldom has no value formatting.

CREATE TABLE channels (
  position    INTEGER PRIMARY KEY,
  slug        TEXT NOT NULL UNIQUE,
  name        TEXT NOT NULL,
  handle      TEXT NOT NULL,
  subscribers TEXT NOT NULL,
  subscribed  INTEGER NOT NULL, -- 1 = in the viewer's subscriptions at first visit
  about       TEXT NOT NULL
);

CREATE TABLE topics (
  position INTEGER PRIMARY KEY,
  slug     TEXT NOT NULL UNIQUE,
  label    TEXT NOT NULL,
  symbol   TEXT NOT NULL
);

CREATE TABLE videos (
  position    INTEGER PRIMARY KEY,
  slug        TEXT NOT NULL UNIQUE,
  title       TEXT NOT NULL,
  channel     TEXT NOT NULL REFERENCES channels(slug),
  topic       TEXT NOT NULL REFERENCES topics(slug),
  duration    TEXT,            -- NULL for a live stream
  views       TEXT NOT NULL,
  age         TEXT NOT NULL,
  published   TEXT NOT NULL,   -- ISO date
  date_label  TEXT NOT NULL,   -- the same date as display text
  badge       TEXT,            -- 'Live', 'New' or NULL
  likes       INTEGER NOT NULL,
  dislikes    INTEGER NOT NULL,
  tag1        TEXT NOT NULL,
  tag2        TEXT,
  tag3        TEXT,
  description TEXT NOT NULL
);

-- At most three per video: the watch query pivots them into columns.
CREATE TABLE comments (
  video    TEXT NOT NULL REFERENCES videos(slug),
  position INTEGER NOT NULL CHECK (position BETWEEN 1 AND 3),
  author   TEXT NOT NULL,
  avatar   TEXT NOT NULL,
  age      TEXT NOT NULL,
  body     TEXT NOT NULL,
  likes    INTEGER NOT NULL,
  PRIMARY KEY (video, position)
);

INSERT INTO channels VALUES
  (1, 'saltmarsh-kitchen', 'Saltmarsh Kitchen', '@saltmarshkitchen', '412K', 1, 'Slow food from a small coastal kitchen: breads, broths and things that keep.'),
  (2, 'hollow-oak-bench', 'Hollow Oak Bench', '@hollowoakbench', '188K', 1, 'Hand-tool woodworking for people with one bench and not much room.'),
  (3, 'nightjar-sky', 'Nightjar Sky Notes', '@nightjarsky', '96.4K', 0, 'What is up there this month, and how to see it without expensive gear.'),
  (4, 'cobalt-solder', 'Cobalt Solder Club', '@cobaltsolder', '231K', 1, 'Small electronics projects, explained with every mistake left in.'),
  (5, 'pellmell-sessions', 'Pellmell Sessions', '@pellmellsessions', '1.1M', 0, 'Live takes, one room, no overdubs. New session every other week.'),
  (6, 'tarn-and-scree', 'Tarn & Scree', '@tarnandscree', '64.8K', 1, 'Long walks, short huts and honest kit reports.'),
  (7, 'moss-desk', 'Moss Desk', '@mossdesk', '153K', 0, 'Growing things indoors, on balconies and on windowsills that face the wrong way.');

INSERT INTO topics VALUES
  (1, 'music', 'Music', '♪'),
  (2, 'cooking', 'Cooking', '♨'),
  (3, 'woodworking', 'Woodworking', '⚒'),
  (4, 'space', 'Space', '✦'),
  (5, 'electronics', 'Electronics', '⌁'),
  (6, 'hiking', 'Hiking', '▲'),
  (7, 'gardening', 'Gardening', '❀');

INSERT INTO videos VALUES
  (1, 'overnight-rye', 'Overnight rye with almost no kneading', 'saltmarsh-kitchen', 'cooking', '12:48', '1.2M', '3 days ago', '2026-12-21', '21 December 2026', 'New', 48210, 312, 'bread', 'rye', 'baking', 'A dense, sweet rye that does its work while you sleep. Mix in five minutes, bake in the morning. Quantities are for one long tin.'),
  (2, 'rooftop-strings', 'Rooftop session: three strings and a borrowed drum', 'pellmell-sessions', 'music', '24:05', '883K', '1 week ago', '2026-12-17', '17 December 2026', NULL, 39102, 204, 'live take', 'strings', 'percussion', 'Recorded on a flat roof in one afternoon. The wind is part of the arrangement, whether we liked it or not.'),
  (3, 'dovetails-by-hand', 'Your first dovetail joint, cut entirely by hand', 'hollow-oak-bench', 'woodworking', '31:17', '642K', '2 weeks ago', '2026-12-10', '10 December 2026', NULL, 27544, 188, 'joinery', 'hand tools', 'beginner', 'Saw, chisel, marking gauge and patience. We cut three joints so you can watch the third one actually fit.'),
  (4, 'winter-sky-guide', 'The winter sky from a city balcony', 'nightjar-sky', 'space', '18:32', '214K', '5 days ago', '2026-12-19', '19 December 2026', 'New', 11870, 61, 'stargazing', 'winter', 'binoculars', 'Seven things you can find with street lights all around you. No telescope needed, binoculars help.'),
  (5, 'bench-supply-build', 'Building a quiet little bench power supply', 'cobalt-solder', 'electronics', '27:44', '305K', '4 days ago', '2026-12-20', '20 December 2026', NULL, 15403, 142, 'power', 'soldering', 'diy', 'An adjustable supply in a tin box. Includes the part where the first regulator got very warm.'),
  (6, 'ridge-in-fog', 'Two days on a ridge we never actually saw', 'tarn-and-scree', 'hiking', '41:09', '97K', '6 days ago', '2026-12-18', '18 December 2026', NULL, 6230, 40, 'ridge walk', 'fog', 'overnight', 'Navigation in thick cloud, a cold hut and a very good flask of soup.'),
  (7, 'windowsill-herbs', 'Herbs that survive a north-facing window', 'moss-desk', 'gardening', '09:56', '468K', '3 weeks ago', '2026-12-03', '3 December 2026', NULL, 19877, 233, 'herbs', 'indoors', 'low light', 'Mint, chives, parsley and one surprise. What failed is listed too.'),
  (8, 'harbour-broth', 'A clear fish broth from the parts people throw away', 'saltmarsh-kitchen', 'cooking', '16:20', '356K', '2 weeks ago', '2026-12-09', '9 December 2026', NULL, 14020, 97, 'broth', 'seafood', 'low waste', 'Heads, frames and patience. Keep it below a simmer and it stays clear.'),
  (9, 'night-bench-live', 'Live: sharpening chisels and answering questions', 'hollow-oak-bench', 'woodworking', NULL, '1.4K watching', 'started 2 hours ago', '2026-12-24', '24 December 2026', 'Live', 912, 4, 'sharpening', 'live', NULL, 'Bring your dull tools. Stones, strops and a mug of something hot.'),
  (10, 'tape-loop-garden', 'An hour of tape loops for working late', 'pellmell-sessions', 'music', '1:02:13', '2.3M', '2 months ago', '2026-10-22', '22 October 2026', NULL, 91355, 540, 'ambient', 'tape', 'focus', 'Four loops of different lengths that never line up the same way twice.'),
  (11, 'meteor-shower-night', 'Counting meteors until our fingers gave up', 'nightjar-sky', 'space', '14:41', '151K', '10 days ago', '2026-12-14', '14 December 2026', NULL, 8804, 55, 'meteors', 'night sky', 'field notes', 'How to count, what to wear, and why lying down matters more than the lens you bring.'),
  (12, 'weather-station', 'A garden weather station that runs on two cells', 'cobalt-solder', 'electronics', '22:03', '188K', '3 weeks ago', '2026-12-02', '2 December 2026', NULL, 10233, 88, 'sensors', 'low power', 'weather', 'Temperature, humidity and pressure, logged every ten minutes. Sleep current is the whole game.'),
  (13, 'hut-to-hut-packing', 'Everything in a 28 litre pack for five days', 'tarn-and-scree', 'hiking', '19:27', '232K', '1 month ago', '2026-11-20', '20 November 2026', NULL, 12019, 160, 'packing', 'huts', 'kit', 'Item by item, with the two things I wish I had left at home.'),
  (14, 'seed-tray-spring', 'Sowing in midwinter: what is worth starting now', 'moss-desk', 'gardening', '11:12', '73K', '1 day ago', '2026-12-23', '23 December 2026', 'New', 4120, 19, 'seeds', 'winter', 'planning', 'A short list, because most things are better off waiting.'),
  (15, 'pickled-everything', 'Five quick pickles from the bottom of the crate', 'saltmarsh-kitchen', 'cooking', '08:34', '720K', '1 month ago', '2026-11-18', '18 November 2026', NULL, 30871, 225, 'pickles', 'preserving', 'quick', 'One brine, five vegetables, ready by dinner.'),
  (16, 'small-workbench', 'A folding workbench for a very small flat', 'hollow-oak-bench', 'woodworking', '36:50', '1.5M', '4 months ago', '2026-08-14', '14 August 2026', NULL, 62044, 701, 'workbench', 'small space', 'plans', 'It folds to the depth of a bookshelf and does not wobble. Mostly.'),
  (17, 'choir-in-stairwell', 'Twelve voices in an empty stairwell', 'pellmell-sessions', 'music', '06:48', '410K', '2 days ago', '2026-12-22', '22 December 2026', 'New', 25660, 73, 'voices', 'acoustics', 'live take', 'Five floors of concrete make a generous reverb. No microphones above the third landing.'),
  (18, 'moon-sketching', 'Sketching the moon with a pencil and a cheap scope', 'nightjar-sky', 'space', '13:05', '58K', '2 months ago', '2026-10-05', '5 October 2026', NULL, 3911, 22, 'moon', 'sketching', 'telescope', 'You look longer when you draw. A gentle way to learn the craters.'),
  (19, 'synth-from-scraps', 'A noisy little synth from the scrap drawer', 'cobalt-solder', 'electronics', '17:59', '527K', '5 months ago', '2026-07-09', '9 July 2026', NULL, 24190, 301, 'synth', 'audio', 'salvage', 'Two oscillators, one filter and far too many knobs.'),
  (20, 'balcony-tomatoes-live', 'Live: repotting the balcony jungle', 'moss-desk', 'gardening', NULL, '386 watching', 'started 25 minutes ago', '2026-12-24', '24 December 2026', 'Live', 241, 1, 'repotting', 'live', NULL, 'Soil everywhere. Ask what you like while we work.');

INSERT INTO comments VALUES
  ('overnight-rye', 1, 'Perrin Alder', 'perrin', '2 days ago', 'Made it last night. The kitchen smelled like a bakery at seven in the morning.', 842),
  ('overnight-rye', 2, 'Wren Castellow', 'wren', '2 days ago', 'Swapped a third of the water for dark beer. No regrets.', 310),
  ('overnight-rye', 3, 'Juno Fairbank', 'juno', '1 day ago', 'Does it freeze well? Asking for a household of one.', 41),
  ('rooftop-strings', 1, 'Osric Vane', 'osric', '6 days ago', 'The gull at 11:20 came in exactly on the beat.', 1204),
  ('rooftop-strings', 2, 'Tamsin Holt', 'tamsin', '4 days ago', 'I have played this on every train journey this week.', 388),
  ('dovetails-by-hand', 1, 'Bram Oakes', 'bram', '1 week ago', 'Thank you for keeping the two bad ones in. That is what mine look like.', 956),
  ('dovetails-by-hand', 2, 'Ilse Marrow', 'ilse', '1 week ago', 'Marking the waste with an X saved me from my usual mistake.', 207),
  ('dovetails-by-hand', 3, 'Perrin Alder', 'perrin', '5 days ago', 'What saw is that? It cuts so quietly.', 33),
  ('winter-sky-guide', 1, 'Lark Ivens', 'lark', '4 days ago', 'Found the third one from a car park. Stood there grinning.', 289),
  ('winter-sky-guide', 2, 'Cosmo Reyl', 'cosmo', '3 days ago', 'Please do one for spring too.', 118),
  ('bench-supply-build', 1, 'Ilse Marrow', 'ilse', '3 days ago', 'The thermal section is worth the whole video.', 176),
  ('bench-supply-build', 2, 'Cosmo Reyl', 'cosmo', '2 days ago', 'A biscuit tin as a case is a strong choice.', 92),
  ('ridge-in-fog', 1, 'Tamsin Holt', 'tamsin', '5 days ago', 'Twenty minutes of grey and I could not look away.', 144),
  ('windowsill-herbs', 1, 'Wren Castellow', 'wren', '2 weeks ago', 'My chives have been alive for eleven days. A record.', 521),
  ('windowsill-herbs', 2, 'Juno Fairbank', 'juno', '1 week ago', 'The surprise one really was a surprise.', 63),
  ('harbour-broth', 1, 'Osric Vane', 'osric', '1 week ago', 'The fishmonger gave me the frames for free and looked pleased about it.', 97),
  ('night-bench-live', 1, 'Bram Oakes', 'bram', '12 minutes ago', 'Which grit do you start with for a chipped edge?', 5),
  ('tape-loop-garden', 1, 'Lark Ivens', 'lark', '1 month ago', 'Wrote half a thesis to this.', 4310),
  ('tape-loop-garden', 2, 'Perrin Alder', 'perrin', '3 weeks ago', 'At 48 minutes two loops meet and it is lovely.', 690),
  ('meteor-shower-night', 1, 'Juno Fairbank', 'juno', '9 days ago', 'We got 31 and one very bright one that made everyone shout.', 75),
  ('weather-station', 1, 'Cosmo Reyl', 'cosmo', '2 weeks ago', 'Mine has run since the first of the month on the same cells.', 134),
  ('hut-to-hut-packing', 1, 'Ilse Marrow', 'ilse', '3 weeks ago', 'Leaving the second jumper at home felt illegal. It was fine.', 248),
  ('seed-tray-spring', 1, 'Wren Castellow', 'wren', '20 hours ago', 'Permission to wait, gratefully received.', 58),
  ('pickled-everything', 1, 'Tamsin Holt', 'tamsin', '3 weeks ago', 'The fennel one is the best thing in my fridge.', 402),
  ('small-workbench', 1, 'Osric Vane', 'osric', '2 months ago', '"Mostly." I appreciate the honesty.', 2051),
  ('small-workbench', 2, 'Bram Oakes', 'bram', '1 month ago', 'Built it over three weekends. My neighbour wants one now.', 512),
  ('choir-in-stairwell', 1, 'Lark Ivens', 'lark', '1 day ago', 'Goosebumps at the second landing.', 377),
  ('synth-from-scraps', 1, 'Perrin Alder', 'perrin', '4 months ago', 'My cat has opinions about this design.', 640);
-- moon-sketching and balcony-tomatoes-live have no comments, to show that state.
