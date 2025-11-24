-- Library Database Schema
-- This script creates all tables, indexes, and constraints for the library management system

-- CREATE DATABASE library;

-- Create schema for library tables
CREATE SCHEMA IF NOT EXISTS library;

-- Set search path to use the library schema
SET search_path TO library;

-- Create ENUM type for loan_type (must be in the schema)
CREATE TYPE library.loan_type AS ENUM ('borrow', 'reserve');

-- Create roles table
CREATE TABLE library.roles (
    id SERIAL PRIMARY KEY,
    role_name VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

-- Create access table
CREATE TABLE library.access (
    id SERIAL PRIMARY KEY,
    access_name VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

-- Create users table
CREATE TABLE library.users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    role_id INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_users_role FOREIGN KEY (role_id) REFERENCES library.roles(id)
);

-- Create books table
CREATE TABLE library.books (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    author VARCHAR(255) NOT NULL,
    cover TEXT,
    isbn VARCHAR(20) UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ
);

-- Create inventory table
CREATE TABLE library.inventory (
    book_id INTEGER PRIMARY KEY,
    quantity INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_inventory_book FOREIGN KEY (book_id) REFERENCES library.books(id) ON DELETE CASCADE
);

-- Create loans table
CREATE TABLE library.loans (
    id SERIAL PRIMARY KEY,
    book_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    loan_type library.loan_type NOT NULL,
    start_date TIMESTAMPTZ NOT NULL,
    due_date TIMESTAMPTZ NOT NULL,
    returned_date TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_loans_book FOREIGN KEY (book_id) REFERENCES library.books(id) ON DELETE CASCADE,
    CONSTRAINT fk_loans_user FOREIGN KEY (user_id) REFERENCES library.users(id) ON DELETE CASCADE
);

-- Create role_access table (many-to-many relationship)
CREATE TABLE library.role_access (
    role_id INTEGER NOT NULL,
    access_id INTEGER NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (role_id, access_id),
    CONSTRAINT fk_role_access_role FOREIGN KEY (role_id) REFERENCES library.roles(id) ON DELETE CASCADE,
    CONSTRAINT fk_role_access_access FOREIGN KEY (access_id) REFERENCES library.access(id) ON DELETE CASCADE
);

-- Insert mock data
INSERT INTO library.roles (role_name) VALUES
    ('librarian'),
    ('user'),
    ('guest')
ON CONFLICT (role_name) DO NOTHING;

INSERT INTO library.users (name, email, role_id) VALUES
    ('Ana Bibliotecaria', 'admin@lib.com', (SELECT id FROM library.roles WHERE role_name = 'librarian')),
    ('Carlos Lector', 'carlos@user.com', (SELECT id FROM library.roles WHERE role_name = 'user')),
    ('Maria Estudiante', 'maria@user.com', (SELECT id FROM library.roles WHERE role_name = 'user'))
ON CONFLICT (email) DO NOTHING;

INSERT INTO library.books (title, author, cover) VALUES
    ('Cien Años de Soledad', 'Gabriel García Márquez', 'https://picsum.photos/seed/macondo/300/450'),
    ('1984', 'George Orwell', 'https://picsum.photos/seed/1984/300/450'),
    ('El Principito', 'Antoine de Saint-Exupéry', 'https://picsum.photos/seed/princ/300/450')
ON CONFLICT DO NOTHING;

INSERT INTO library.inventory (book_id, quantity) VALUES
    ((SELECT id FROM library.books WHERE title = 'Cien Años de Soledad'), 3),
    ((SELECT id FROM library.books WHERE title = '1984'), 2),
    ((SELECT id FROM library.books WHERE title = 'El Principito'), 5)
ON CONFLICT (book_id) DO NOTHING;

-- Insert access permissions
INSERT INTO library.access (access_name) VALUES
    ('view_users'),
    ('create_book'),
    ('update_book'),
    ('delete_book'),
    ('view_books'),
    ('view_own_book_loans'),
    ('reserve_book'),
    ('loan_book'),
    ('lend_own_book'),
    ('return_own_loan')
ON CONFLICT (access_name) DO NOTHING;

-- Assign access permissions to roles
-- Librarian gets all permissions
INSERT INTO library.role_access (role_id, access_id) VALUES
    ((SELECT id FROM library.roles WHERE role_name = 'librarian'), (SELECT id FROM library.access WHERE access_name = 'view_users')),
    ((SELECT id FROM library.roles WHERE role_name = 'librarian'), (SELECT id FROM library.access WHERE access_name = 'create_book')),
    ((SELECT id FROM library.roles WHERE role_name = 'librarian'), (SELECT id FROM library.access WHERE access_name = 'update_book')),
    ((SELECT id FROM library.roles WHERE role_name = 'librarian'), (SELECT id FROM library.access WHERE access_name = 'delete_book')),
    ((SELECT id FROM library.roles WHERE role_name = 'librarian'), (SELECT id FROM library.access WHERE access_name = 'view_books')),
    ((SELECT id FROM library.roles WHERE role_name = 'librarian'), (SELECT id FROM library.access WHERE access_name = 'view_own_book_loans')),
    ((SELECT id FROM library.roles WHERE role_name = 'librarian'), (SELECT id FROM library.access WHERE access_name = 'reserve_book')),
    ((SELECT id FROM library.roles WHERE role_name = 'librarian'), (SELECT id FROM library.access WHERE access_name = 'loan_book')),
    ((SELECT id FROM library.roles WHERE role_name = 'librarian'), (SELECT id FROM library.access WHERE access_name = 'lend_own_book')),
    ((SELECT id FROM library.roles WHERE role_name = 'librarian'), (SELECT id FROM library.access WHERE access_name = 'return_own_loan'))
ON CONFLICT (role_id, access_id) DO NOTHING;

-- User gets limited permissions
INSERT INTO library.role_access (role_id, access_id) VALUES
    ((SELECT id FROM library.roles WHERE role_name = 'user'), (SELECT id FROM library.access WHERE access_name = 'view_users')),
    ((SELECT id FROM library.roles WHERE role_name = 'user'), (SELECT id FROM library.access WHERE access_name = 'view_books')),
    ((SELECT id FROM library.roles WHERE role_name = 'user'), (SELECT id FROM library.access WHERE access_name = 'view_own_book_loans')),
    ((SELECT id FROM library.roles WHERE role_name = 'user'), (SELECT id FROM library.access WHERE access_name = 'reserve_book')),
    ((SELECT id FROM library.roles WHERE role_name = 'user'), (SELECT id FROM library.access WHERE access_name = 'loan_book')),
    ((SELECT id FROM library.roles WHERE role_name = 'user'), (SELECT id FROM library.access WHERE access_name = 'lend_own_book')),
    ((SELECT id FROM library.roles WHERE role_name = 'user'), (SELECT id FROM library.access WHERE access_name = 'return_own_loan'))
ON CONFLICT (role_id, access_id) DO NOTHING;

-- Guest gets minimal permissions (for public routes)
INSERT INTO library.role_access (role_id, access_id) VALUES
    ((SELECT id FROM library.roles WHERE role_name = 'guest'), (SELECT id FROM library.access WHERE access_name = 'view_users'))
ON CONFLICT (role_id, access_id) DO NOTHING;
