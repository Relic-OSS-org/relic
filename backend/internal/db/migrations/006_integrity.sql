-- original_sha256: SHA-256 of the bytes the user uploaded. Download and verify
-- decode the archived object and compare against it, so a restored file is
-- proven identical to the original. '' on rows archived before this existed.
ALTER TABLE archived_files ADD COLUMN original_sha256 TEXT NOT NULL DEFAULT '';

-- shoot_file_id: which uploaded file this row archives, so archiving is
-- idempotent and survives a restart.
ALTER TABLE archived_files ADD COLUMN shoot_file_id TEXT NOT NULL DEFAULT '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_archived_files_shoot_file
    ON archived_files(shoot_file_id) WHERE shoot_file_id != '';
