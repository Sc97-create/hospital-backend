INSERT INTO role_permissions (id, role_id, permission_id, module_id, organisation_id, is_admin, created_at, updated_at)
SELECT gen_random_uuid(), r.id, p.id, m.id, r.organisation_id, false, now(), now()
FROM roles r
JOIN modules m ON m.name = 'diagnostic_centre'
JOIN permissions p ON p.name = 'view'
WHERE r.name = 'Doctor'
  AND r.deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1
      FROM role_permissions rp
      WHERE rp.role_id = r.id
        AND rp.permission_id = p.id
        AND rp.module_id = m.id
        AND rp.organisation_id = r.organisation_id
  );
