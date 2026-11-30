INSERT INTO permissions (name, description) VALUES
  ('users:read',  'Read user data'),
  ('users:write', 'Write user data'),
  ('roles:manage','Manage role')
ON CONFLICT (name) DO NOTHING;

INSERT INTO roles (name, description) VALUES
  ('admin', 'Full Access'),
  ('user',  'Base Access')
ON CONFLICT (name) DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p WHERE r.name = 'admin'
ON CONFLICT DO NOTHING;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r, permissions p
WHERE r.name = 'user' AND p.name = 'users:read'
ON CONFLICT DO NOTHING;
