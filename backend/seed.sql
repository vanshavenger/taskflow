INSERT INTO users (id, name, email, password) VALUES
  ('a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'Test User', 'test@example.com', '$2a$12$6/i1aWgVbJYSxbIuTr5rE.OYYWRTioDYQAQZ03lBgctG010mEThdu'),
  ('a1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'Jane Smith', 'jane@example.com', '$2a$12$lHDsrS13eBWsI6dSPI5A5eyPls9sksydVvCafOJ03t9GHyQoJjir2')
ON CONFLICT (email) DO NOTHING;

INSERT INTO projects (id, name, description, owner_id) VALUES
  ('b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 'Website Redesign', 'Q2 redesign project for the company website', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11'),
  ('b2eebc99-9c0b-4ef8-bb6d-6bb9bd380a23', 'Mobile App', 'React Native app for iOS and Android', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11'),
  ('b3eebc99-9c0b-4ef8-bb6d-6bb9bd380a24', 'API v2', 'Next-gen REST API with GraphQL support', 'a1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12')
ON CONFLICT DO NOTHING;

INSERT INTO tasks (id, title, description, status, priority, project_id, assignee_id, creator_id, due_date) VALUES
  ('c1eebc99-9c0b-4ef8-bb6d-6bb9bd380a31', 'Design homepage mockup', 'Create wireframes and high-fidelity mockups for the new homepage', 'todo', 'high', 'b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', '2026-04-20'),
  ('c2eebc99-9c0b-4ef8-bb6d-6bb9bd380a32', 'Implement navigation bar', 'Build responsive navigation component with mobile menu', 'in_progress', 'medium', 'b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', '2026-04-25'),
  ('c3eebc99-9c0b-4ef8-bb6d-6bb9bd380a33', 'Set up CI/CD pipeline', 'Configure GitHub Actions for automated testing and deployment', 'done', 'low', 'b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', NULL, 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', NULL),
  ('c4eebc99-9c0b-4ef8-bb6d-6bb9bd380a34', 'Footer redesign', 'Update footer with new links and social icons', 'todo', 'low', 'b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 'a1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', '2026-05-01'),
  ('c5eebc99-9c0b-4ef8-bb6d-6bb9bd380a35', 'SEO audit', 'Run Lighthouse and fix critical SEO issues', 'in_progress', 'high', 'b1eebc99-9c0b-4ef8-bb6d-6bb9bd380a22', 'a1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'a1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', '2026-04-22'),
  ('d1eebc99-9c0b-4ef8-bb6d-6bb9bd380a41', 'Set up React Native project', 'Initialize Expo project with TypeScript template', 'done', 'high', 'b2eebc99-9c0b-4ef8-bb6d-6bb9bd380a23', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', '2026-04-10'),
  ('d2eebc99-9c0b-4ef8-bb6d-6bb9bd380a42', 'Authentication screens', 'Build login, register, and forgot password screens', 'in_progress', 'high', 'b2eebc99-9c0b-4ef8-bb6d-6bb9bd380a23', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', '2026-04-28'),
  ('d3eebc99-9c0b-4ef8-bb6d-6bb9bd380a43', 'Push notifications', 'Integrate Firebase Cloud Messaging for push notifications', 'todo', 'medium', 'b2eebc99-9c0b-4ef8-bb6d-6bb9bd380a23', NULL, 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', '2026-05-15'),
  ('d4eebc99-9c0b-4ef8-bb6d-6bb9bd380a44', 'App Store submission', 'Prepare screenshots, description, and submit to App Store', 'todo', 'low', 'b2eebc99-9c0b-4ef8-bb6d-6bb9bd380a23', 'a1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', '2026-06-01'),
  ('e1eebc99-9c0b-4ef8-bb6d-6bb9bd380a51', 'Design API schema', 'Define OpenAPI 3.0 spec for all endpoints', 'done', 'high', 'b3eebc99-9c0b-4ef8-bb6d-6bb9bd380a24', 'a1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'a1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', '2026-04-05'),
  ('e2eebc99-9c0b-4ef8-bb6d-6bb9bd380a52', 'Rate limiting middleware', 'Implement token bucket rate limiter with Redis', 'in_progress', 'medium', 'b3eebc99-9c0b-4ef8-bb6d-6bb9bd380a24', 'a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11', 'a1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', '2026-04-30'),
  ('e3eebc99-9c0b-4ef8-bb6d-6bb9bd380a53', 'GraphQL layer', 'Add GraphQL resolver on top of existing REST handlers', 'todo', 'high', 'b3eebc99-9c0b-4ef8-bb6d-6bb9bd380a24', 'a1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', 'a1eebc99-9c0b-4ef8-bb6d-6bb9bd380a12', '2026-05-20')
ON CONFLICT DO NOTHING;
