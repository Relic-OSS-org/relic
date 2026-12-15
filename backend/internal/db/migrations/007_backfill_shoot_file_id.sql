-- Rows archived before shoot_file_id existed stored the staging path in `path`.
-- Link them to their upload so the shoot page still finds them.
UPDATE archived_files
SET shoot_file_id = (
    SELECT sf.id FROM shoot_files sf
    WHERE sf.staging_path = archived_files.path AND sf.shoot_id = archived_files.shoot_id
)
WHERE shoot_file_id = ''
  AND EXISTS (
    SELECT 1 FROM shoot_files sf
    WHERE sf.staging_path = archived_files.path AND sf.shoot_id = archived_files.shoot_id
);
