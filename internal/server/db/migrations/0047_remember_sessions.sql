-- "Keep me signed in for 30 days": such a session skips the idle timeout and lives 30 days.
ALTER TABLE sessions ADD COLUMN remember INTEGER NOT NULL DEFAULT 0;
