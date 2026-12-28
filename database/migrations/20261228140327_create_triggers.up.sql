BEGIN;

CREATE FUNCTION set_updated_at() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    NEW.updated_at := now();
    RETURN NEW;
END $$;

CREATE TRIGGER trg_persons_updated BEFORE UPDATE ON persons
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_settings_updated BEFORE UPDATE ON family_settings
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_parentage_updated BEFORE UPDATE ON parentage_groups
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE TRIGGER trg_marriages_updated BEFORE UPDATE ON marriages
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Riwayat kode dicatat otomatis
CREATE FUNCTION log_code_change() RETURNS trigger
LANGUAGE plpgsql SET search_path = public AS $$
BEGIN
    INSERT INTO code_history (person_id, old_code, new_code)
    VALUES (NEW.id, OLD.family_code, NEW.family_code);
    RETURN NULL;
END $$;

CREATE TRIGGER trg_persons_code_history AFTER UPDATE OF family_code ON persons
    FOR EACH ROW WHEN (OLD.family_code IS DISTINCT FROM NEW.family_code)
    EXECUTE FUNCTION log_code_change();

-- Salin lineage parent ke group_children
CREATE FUNCTION fill_child_lineage() RETURNS trigger
LANGUAGE plpgsql SET search_path = public AS $$
BEGIN
    SELECT lineage_parent_id INTO NEW.lineage_parent_id
    FROM parentage_groups WHERE id = NEW.parentage_group_id;
    RETURN NEW;
END $$;

CREATE TRIGGER trg_children_lineage BEFORE INSERT OR UPDATE ON group_children
    FOR EACH ROW EXECUTE FUNCTION fill_child_lineage();

CREATE FUNCTION sync_group_lineage() RETURNS trigger
LANGUAGE plpgsql SET search_path = public AS $$
BEGIN
    UPDATE group_children SET lineage_parent_id = NEW.lineage_parent_id
    WHERE parentage_group_id = NEW.id;
    RETURN NULL;
END $$;

CREATE TRIGGER trg_parentage_lineage AFTER UPDATE OF lineage_parent_id ON parentage_groups
    FOR EACH ROW EXECUTE FUNCTION sync_group_lineage();

-- Validasi lintas tabel, dijalankan saat COMMIT
CREATE FUNCTION validate_family() RETURNS trigger
LANGUAGE plpgsql SET search_path = public AS $$
BEGIN
    IF current_setting('kasdho.checked', true) = '1' THEN
        RETURN NULL;
    END IF;

    IF EXISTS (
        SELECT 1 FROM family_settings s JOIN persons p ON p.id = s.root_person_id
        WHERE p.family_role IS DISTINCT FROM 'A'
           OR p.family_code IS NOT NULL
           OR p.generation IS DISTINCT FROM 0
           OR EXISTS (SELECT 1 FROM group_children c WHERE c.child_id = p.id)
    ) THEN
        RAISE EXCEPTION 'Root tidak valid';
    END IF;

    IF EXISTS (
        SELECT 1 FROM parentage_groups g
        JOIN persons p1 ON p1.id = g.parent_1_id
        LEFT JOIN persons p2 ON p2.id = g.parent_2_id
        LEFT JOIN persons l ON l.id = g.lineage_parent_id
        WHERE (g.lineage_parent_id IS NULL
               AND (p1.family_role = 'A' OR p2.family_role = 'A'))
           OR (g.lineage_parent_id IS NOT NULL
               AND l.family_role IS DISTINCT FROM 'A')
    ) THEN
        RAISE EXCEPTION 'Lineage parent tidak valid';
    END IF;

    IF EXISTS (
        SELECT 1 FROM marriages m
        JOIN persons a ON a.id = m.code_anchor_person_id
        JOIN persons s ON s.id = CASE WHEN a.id = m.person_1_id
                                      THEN m.person_2_id ELSE m.person_1_id END
        WHERE a.family_role IS DISTINCT FROM 'A'
           OR s.family_role IS DISTINCT FROM 'M'
    ) THEN
        RAISE EXCEPTION 'Anchor kode pasangan tidak valid';
    END IF;

    IF EXISTS (
        SELECT 1 FROM (
            SELECT person_1_id AS person_id, person_1_order AS ord FROM marriages
            UNION ALL
            SELECT person_2_id, person_2_order FROM marriages
        ) x GROUP BY person_id, ord HAVING count(*) > 1
    ) THEN
        RAISE EXCEPTION 'Urutan pernikahan duplikat';
    END IF;

    IF EXISTS (
        SELECT 1 FROM adoptions a
        JOIN group_children c ON c.child_id = a.child_id
        JOIN parentage_groups g ON g.id = c.parentage_group_id
        WHERE a.parent_id IN (g.parent_1_id, g.parent_2_id)
    ) THEN
        RAISE EXCEPTION 'Orang tua biologis tidak boleh sekaligus orang tua angkat';
    END IF;

    IF EXISTS (
        WITH RECURSIVE edges AS (
            SELECT g.parent_1_id AS parent, c.child_id AS child
            FROM group_children c JOIN parentage_groups g ON g.id = c.parentage_group_id
            UNION ALL
            SELECT g.parent_2_id, c.child_id
            FROM group_children c JOIN parentage_groups g ON g.id = c.parentage_group_id
            WHERE g.parent_2_id IS NOT NULL
            UNION ALL
            SELECT parent_id, child_id FROM adoptions WHERE status = 'active'
        ),
        reach AS (
            SELECT parent, child FROM edges
            UNION
            SELECT r.parent, e.child FROM reach r JOIN edges e ON e.parent = r.child
        )
        SELECT 1 FROM reach WHERE parent = child
    ) THEN
        RAISE EXCEPTION 'Hubungan orang tua-anak membentuk siklus';
    END IF;

    PERFORM set_config('kasdho.checked', '1', true);
    RETURN NULL;
END $$;

CREATE FUNCTION reset_family_check() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    PERFORM set_config('kasdho.checked', '', true);
    RETURN NULL;
END $$;

DO $$
DECLARE t TEXT;
BEGIN
    FOREACH t IN ARRAY ARRAY['persons','family_settings','parentage_groups',
                             'group_children','adoptions','marriages']
    LOOP
        EXECUTE format(
            'CREATE TRIGGER trg_%s_reset AFTER INSERT OR UPDATE OR DELETE ON %I
             FOR EACH STATEMENT EXECUTE FUNCTION reset_family_check()', t, t);
        EXECUTE format(
            'CREATE CONSTRAINT TRIGGER trg_%s_validate AFTER INSERT OR UPDATE OR DELETE ON %I
             DEFERRABLE INITIALLY DEFERRED
             FOR EACH ROW EXECUTE FUNCTION validate_family()', t, t);
    END LOOP;
END $$;

COMMIT;