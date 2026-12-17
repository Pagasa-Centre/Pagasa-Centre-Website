INSERT INTO ministry_leaders (ministry_id, name, email) VALUES
    ('wildsons', 'Lionel Wilson', 'lionel_wilson@outlook.com')
ON CONFLICT (ministry_id, email) DO NOTHING;
