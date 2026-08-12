-- +migrate Up

INSERT INTO roles(name, description)
VALUES
    ('owner', 'System Owner'),
    ('admin', 'System Administrator'),
    ('manager', 'Manager'),
    ('employee', 'Employee')
    ON CONFLICT (name) DO NOTHING;

-- +migrate Down

DELETE FROM roles
WHERE name IN (
               'owner',
               'admin',
               'manager',
               'employee'
    );