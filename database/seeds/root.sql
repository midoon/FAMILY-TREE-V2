BEGIN;
WITH root AS (
    INSERT INTO persons (full_name, family_role, generation)
    VALUES ('Kasdho', 'A', 0)
    RETURNING id
)
INSERT INTO family_settings (root_person_id)
SELECT id FROM root;
COMMIT;