DELETE FROM role_permissions rp
USING roles r, modules m, permissions p
WHERE rp.role_id = r.id
  AND rp.module_id = m.id
  AND rp.permission_id = p.id
  AND r.name = 'Doctor'
  AND m.name = 'diagnostic_centre'
  AND p.name = 'view';
