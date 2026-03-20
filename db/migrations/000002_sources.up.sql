INSERT INTO sources (type, name, value_multiplier) VALUES
    ('streaming', 'Netflix',      1.200000),
    ('streaming', 'Spotify',      0.800000),
    ('streaming', 'Apple Music',  0.900000),
    ('radio',     'BBC Radio 1',  1.000000),
    ('radio',     'BBC Radio 2',  0.950000)
ON CONFLICT (name) DO NOTHING;
