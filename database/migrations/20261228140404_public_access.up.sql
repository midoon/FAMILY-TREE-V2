BEGIN;

ALTER TABLE persons           ENABLE ROW LEVEL SECURITY;
ALTER TABLE family_settings   ENABLE ROW LEVEL SECURITY;
ALTER TABLE parentage_groups  ENABLE ROW LEVEL SECURITY;
ALTER TABLE group_children    ENABLE ROW LEVEL SECURITY;
ALTER TABLE adoptions         ENABLE ROW LEVEL SECURITY;
ALTER TABLE marriages         ENABLE ROW LEVEL SECURITY;
ALTER TABLE code_history      ENABLE ROW LEVEL SECURITY;
-- tabel bawaan golang-migrate
ALTER TABLE schema_migrations ENABLE ROW LEVEL SECURITY;

CREATE VIEW public_persons AS
SELECT p.public_id,
       p.family_code,
       p.full_name,
       p.family_role,
       p.full_name
         || CASE WHEN s.id IS NULL AND p.family_role IS NOT NULL
                 THEN ' (' || p.family_role || ')' ELSE '' END
         || CASE WHEN p.is_deceased THEN ' (Alm)' ELSE '' END AS display_name,
       p.city,
       p.is_deceased,
       p.generation,
       s.id IS NOT NULL AS is_root
FROM persons p
LEFT JOIN family_settings s ON s.root_person_id = p.id;

CREATE VIEW public_parentage AS
SELECT ch.public_id AS child_id,
       p1.public_id AS parent_1_id,
       p2.public_id AS parent_2_id,
       l.public_id  AS lineage_parent_id,
       c.child_order
FROM group_children c
JOIN parentage_groups g ON g.id = c.parentage_group_id
JOIN persons ch ON ch.id = c.child_id
JOIN persons p1 ON p1.id = g.parent_1_id
LEFT JOIN persons p2 ON p2.id = g.parent_2_id
LEFT JOIN persons l  ON l.id  = g.lineage_parent_id;

CREATE VIEW public_adoptions AS
SELECT p.public_id AS parent_id,
       c.public_id AS child_id,
       a.is_display_parent,
       a.display_order
FROM adoptions a
JOIN persons p ON p.id = a.parent_id
JOIN persons c ON c.id = a.child_id
WHERE a.status = 'active';

CREATE VIEW public_marriages AS
SELECT p1.public_id AS person_1_id,
       p2.public_id AS person_2_id,
       m.person_1_order,
       m.person_2_order,
       m.status,
       an.public_id AS code_anchor_person_id
FROM marriages m
JOIN persons p1 ON p1.id = m.person_1_id
JOIN persons p2 ON p2.id = m.person_2_id
LEFT JOIN persons an ON an.id = m.code_anchor_person_id;

REVOKE ALL ON persons, family_settings, parentage_groups, group_children,
    adoptions, marriages, code_history, schema_migrations
    FROM anon, authenticated;
REVOKE ALL ON public_persons, public_parentage, public_adoptions, public_marriages
    FROM anon, authenticated;
GRANT SELECT ON public_persons, public_parentage, public_adoptions, public_marriages
    TO anon, authenticated;

COMMIT;