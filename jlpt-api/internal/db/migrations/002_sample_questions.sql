INSERT INTO questions (jlpt_level, type, stem, options, correct_idx, source) VALUES
(5, 'vocab_meaning', 'What does 「りんご」 mean?', '[{"text":"Apple","index":0},{"text":"Orange","index":1},{"text":"Banana","index":2},{"text":"Grape","index":3}]'::jsonb, 0, 'manual'),
(5, 'vocab_meaning', 'What does 「本」 mean?', '[{"text":"Book","index":0},{"text":"Pen","index":1},{"text":"Desk","index":2},{"text":"Chair","index":3}]'::jsonb, 0, 'manual'),
(5, 'grammar_choose', '私＿＿学生です。', '[{"text":"は","index":0},{"text":"が","index":1},{"text":"を","index":2},{"text":"に","index":3}]'::jsonb, 0, 'manual');
