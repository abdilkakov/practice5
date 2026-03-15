-- migrations/002_seed.sql
-- Run after 001_init.sql: psql -U postgres -d practice5 -f migrations/002_seed.sql

INSERT INTO users (name, email, gender, birth_date) VALUES
  ('Aibek Dzhaksybekov',   'aibek@kbtu.kz',      'male',   '2001-03-15'),
  ('Zhansaya Kalieva',     'zhansaya@kbtu.kz',    'female', '2000-07-22'),
  ('Nurislam Seitkali',    'nurislam@kbtu.kz',    'male',   '2001-11-05'),
  ('Aigerim Bekova',       'aigerim@kbtu.kz',     'female', '2002-01-30'),
  ('Serik Akhmetov',       'serik@kbtu.kz',       'male',   '2000-05-18'),
  ('Dana Muratova',        'dana@kbtu.kz',         'female', '2001-09-12'),
  ('Dias Suleimenov',      'dias@kbtu.kz',         'male',   '2003-04-07'),
  ('Malika Orazova',       'malika@kbtu.kz',       'female', '2000-12-25'),
  ('Zhassulan Abdilkakov', 'zhassulan@kbtu.kz',    'male',   '2002-06-14'),
  ('Arman Bekzhanov',      'arman@kbtu.kz',        'male',   '2001-08-03'),
  ('Kamila Isayeva',       'kamila@kbtu.kz',       'female', '2002-02-19'),
  ('Timur Nurgaliyev',     'timur@kbtu.kz',        'male',   '2000-10-31'),
  ('Aliya Sarbassova',     'aliya@kbtu.kz',        'female', '2003-03-08'),
  ('Ruslan Kasymov',       'ruslan@kbtu.kz',       'male',   '2001-06-27'),
  ('Darina Bektursynova',  'darina@kbtu.kz',       'female', '2002-11-14'),
  ('Aziz Bekzhan',         'aziz@kbtu.kz',         'male',   '2000-09-09'),
  ('Sholpan Rakhimova',    'sholpan@kbtu.kz',      'female', '2001-04-21'),
  ('Bauyrzhan Yesov',      'bauyrzhan@kbtu.kz',    'male',   '2003-07-16'),
  ('Ainur Zhumagali',      'ainur@kbtu.kz',        'female', '2002-05-02'),
  ('Madi Tulegenov',       'madi@kbtu.kz',          'male',  '2001-01-11'),
  ('Assem Khassenova',     'assem@kbtu.kz',        'female', '2000-08-28'),
  ('Aldiyar Mambetov',     'aldiyar@kbtu.kz',      'male',   '2002-12-04')
ON CONFLICT DO NOTHING;

-- ============================================================
-- Friendships — bidirectional pairs (both directions inserted)
-- Users 1, 2, 3 share 3+ common friends with users 9 (Zhassulan)
-- Common friends of user 1 and user 9: users 3, 5, 10
-- ============================================================

-- Helper: insert both directions
-- Group A: users 1,9 both friends with 3,5,10
INSERT INTO user_friends (user_id, friend_id) VALUES
  (1, 3), (3, 1),
  (1, 5), (5, 1),
  (1, 10),(10,1),
  (9, 3), (3, 9),
  (9, 5), (5, 9),
  (9, 10),(10,9),
  -- users 1 and 9 are also friends with each other
  (1, 9), (9, 1)
ON CONFLICT DO NOTHING;

-- Group B: users 2 and 4 share common friends 6,7,8
INSERT INTO user_friends (user_id, friend_id) VALUES
  (2, 6), (6, 2),
  (2, 7), (7, 2),
  (2, 8), (8, 2),
  (4, 6), (6, 4),
  (4, 7), (7, 4),
  (4, 8), (8, 4),
  (2, 4), (4, 2)
ON CONFLICT DO NOTHING;

-- Extra friendships to make the graph more interesting
INSERT INTO user_friends (user_id, friend_id) VALUES
  (11,12),(12,11),
  (11,13),(13,11),
  (12,14),(14,12),
  (13,15),(15,13),
  (16,17),(17,16),
  (18,19),(19,18),
  (20,21),(21,20),
  (3, 5), (5, 3),
  (6, 9), (9, 6),
  (7, 10),(10,7)
ON CONFLICT DO NOTHING;

-- Soft-delete 2 users to demonstrate that feature
UPDATE users SET deleted_at = NOW() WHERE id IN (21, 22);
