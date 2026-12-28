BEGIN;
-- CASCADE ikut menghapus trigger yang memakai fungsi ini
DROP FUNCTION reset_family_check() CASCADE;
DROP FUNCTION validate_family() CASCADE;
DROP FUNCTION sync_group_lineage() CASCADE;
DROP FUNCTION fill_child_lineage() CASCADE;
DROP FUNCTION log_code_change() CASCADE;
DROP FUNCTION set_updated_at() CASCADE;
COMMIT;