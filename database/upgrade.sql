-- Stop the previous server and back up the database before applying once.
ALTER TABLE users
 ADD COLUMN pending_telegram_id VARCHAR(255) DEFAULT NULL,
 ADD COLUMN telegram_verified_at DATETIME DEFAULT NULL;
-- Existing IDs remain unverified. Ask their owners to verify again.
