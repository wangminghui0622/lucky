INSERT INTO gacha_ops.roles (tenant_id, code, name, enabled, version, created_by)
VALUES (1, 'operator', '运营管理员', 1, 1, 0)
ON DUPLICATE KEY UPDATE name=VALUES(name), enabled=VALUES(enabled);

INSERT INTO gacha_ops.role_permissions
  (role_id, resource, action, data_scope, approval_mode, condition_expr, allowed_fields, denied_fields, tenant_id)
SELECT r.id, x.resource, x.action, 6, 1, '', '[]', '[]', 1
FROM gacha_ops.roles r
JOIN (
  SELECT 'gacha.pool' AS resource, 'read' AS action UNION ALL
  SELECT 'gacha.pool', 'write' UNION ALL
  SELECT 'gacha.pool', 'publish' UNION ALL
  SELECT 'gacha.match', 'read' UNION ALL
  SELECT 'campaign', 'read' UNION ALL
  SELECT 'campaign', 'write' UNION ALL
  SELECT 'users', 'read' UNION ALL
  SELECT 'reports', 'read'
) x
WHERE r.tenant_id=1 AND r.code='operator'
ON DUPLICATE KEY UPDATE role_id=VALUES(role_id);

INSERT INTO gacha_ops.roles (tenant_id, code, name, enabled, version, created_by)
VALUES (1, 'auditor', '审计员', 1, 1, 0)
ON DUPLICATE KEY UPDATE name=VALUES(name), enabled=VALUES(enabled);

INSERT INTO gacha_ops.role_permissions
  (role_id, resource, action, data_scope, approval_mode, condition_expr, allowed_fields, denied_fields, tenant_id)
SELECT r.id, x.resource, x.action, 6, 1, '', '[]', '[]', 1
FROM gacha_ops.roles r
JOIN (
  SELECT 'reports' AS resource, 'read' AS action UNION ALL
  SELECT 'users', 'read' UNION ALL
  SELECT 'authorization.role', 'read'
) x
WHERE r.tenant_id=1 AND r.code='auditor'
ON DUPLICATE KEY UPDATE role_id=VALUES(role_id);
