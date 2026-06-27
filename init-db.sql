-- Initialize the database with a dedicated schema for multi-tenancy
CREATE TABLE IF NOT EXISTS tenants (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert sample tenants
INSERT INTO tenants (id, name) VALUES ('tenant-A', 'Acme Corp') ON CONFLICT DO NOTHING;
INSERT INTO tenants (id, name) VALUES ('tenant-B', 'Globex Inc') ON CONFLICT DO NOTHING;
