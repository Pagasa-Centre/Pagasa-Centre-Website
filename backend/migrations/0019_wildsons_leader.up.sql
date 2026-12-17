INSERT INTO ministry_leaders (ministry_id, name, email) VALUES
    ('wildsons', 'Gosh Ambat', 'gian.ambat@hotmail.com')
ON CONFLICT (ministry_id, email) DO NOTHING;