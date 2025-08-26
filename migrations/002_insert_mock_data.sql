INSERT INTO contacts (id, name, email, phone, created_at, updated_at) VALUES
('550e8400-e29b-41d4-a716-446655440001', 'John Doe', 'john.doe@example.com', '+1234567890', now(), now()),
('550e8400-e29b-41d4-a716-446655440002', 'Jane Smith', 'jane.smith@example.com', '+1234567891', now(), now()),
('550e8400-e29b-41d4-a716-446655440003', 'Bob Johnson', 'bob.johnson@example.com', '+1234567892', now(), now()),
('550e8400-e29b-41d4-a716-446655440004', 'Alice Brown', 'alice.brown@example.com', '+1234567893', now(), now()),
('550e8400-e29b-41d4-a716-446655440005', 'Charlie Wilson', 'charlie.wilson@example.com', '+1234567894', now(), now()),
('550e8400-e29b-41d4-a716-446655440006', 'Diana Davis', 'diana.davis@example.com', '+1234567895', now(), now()),
('550e8400-e29b-41d4-a716-446655440007', 'Edward Miller', 'edward.miller@example.com', '+1234567896', now(), now()),
('550e8400-e29b-41d4-a716-446655440008', 'Fiona Garcia', 'fiona.garcia@example.com', '+1234567897', now(), now()),
('550e8400-e29b-41d4-a716-446655440009', 'George Martinez', 'george.martinez@example.com', '+1234567898', now(), now()),
('550e8400-e29b-41d4-a716-446655440010', 'Helen Anderson', 'helen.anderson@example.com', '+1234567899', now(), now())
ON CONFLICT (email) DO NOTHING;
