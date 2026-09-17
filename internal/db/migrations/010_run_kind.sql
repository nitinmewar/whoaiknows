-- weekly: the Monday scheduler. manual: started from the dashboard, capped at
-- three a week. The one-run-a-day rule applies to both (spec/20).
ALTER TABLE runs ADD COLUMN kind text NOT NULL DEFAULT 'weekly';
