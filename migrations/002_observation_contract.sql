DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'ranging_reports' AND column_name = 'value'
    ) THEN
        ALTER TABLE ranging_reports RENAME COLUMN value TO risk_score;
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'ranging_reports' AND column_name = 'unit'
    ) THEN
        ALTER TABLE ranging_reports RENAME COLUMN unit TO scale;
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'ranging_reports' AND column_name = 'limit_value'
    ) THEN
        ALTER TABLE ranging_reports RENAME COLUMN limit_value TO alert_threshold;
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'ranging_reports' AND column_name = 'measured_at'
    ) THEN
        ALTER TABLE ranging_reports RENAME COLUMN measured_at TO observed_at;
    END IF;
END $$;

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ranging_reports_risk_score_nonnegative') THEN
        ALTER TABLE ranging_reports
            ADD CONSTRAINT ranging_reports_risk_score_nonnegative CHECK (risk_score >= 0);
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ranging_reports_alert_threshold_nonnegative') THEN
        ALTER TABLE ranging_reports
            ADD CONSTRAINT ranging_reports_alert_threshold_nonnegative CHECK (alert_threshold >= 0);
    END IF;
END $$;

ALTER TABLE conjunction_incidents DROP CONSTRAINT IF EXISTS conjunction_incidents_kind_check;
UPDATE conjunction_incidents SET kind = 'reassess' WHERE kind = 'retask';
ALTER TABLE conjunction_incidents
    ADD CONSTRAINT conjunction_incidents_kind_check CHECK (kind IN ('reassess', 'repeat_orbital_station', 'safety_adjustment', 'close_record'));
