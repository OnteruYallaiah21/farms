ALTER TABLE milk_entries DROP CONSTRAINT milk_entries_session_chk;
ALTER TABLE milk_entries
    ADD CONSTRAINT milk_entries_session_chk
    CHECK (session IN ('MORNING', 'MIDDAY', 'LUNCH', 'EVENING', 'OTHER'));

ALTER TABLE feed_entries DROP CONSTRAINT feed_entries_session_chk;
ALTER TABLE feed_entries
    ADD CONSTRAINT feed_entries_session_chk
    CHECK (session IN ('MORNING', 'MIDDAY', 'LUNCH', 'EVENING', 'OTHER'));

ALTER TABLE daily_activities DROP CONSTRAINT daily_activities_session_chk;
ALTER TABLE daily_activities
    ADD CONSTRAINT daily_activities_session_chk
    CHECK (session IN ('MORNING', 'MIDDAY', 'LUNCH', 'EVENING', 'OTHER'));