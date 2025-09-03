-- Add device_id column to users table for one account per device validation
-- This migration is for existing databases that already have the users table

ALTER TABLE users ADD COLUMN device_id VARCHAR(255);
CREATE UNIQUE INDEX device_id_UNIQUE ON users (device_id);

-- Note: Existing users will need to update their device_id when they next login
-- or you can run a script to assign temporary device_ids