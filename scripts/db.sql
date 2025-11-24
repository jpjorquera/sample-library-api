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
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- Create access table
CREATE TABLE library.access (
    id SERIAL PRIMARY KEY,
    access_name VARCHAR(100) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- Create users table
CREATE TABLE library.users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL UNIQUE,
    role_id INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT fk_users_role FOREIGN KEY (role_id) REFERENCES library.roles(id)
);

-- Create books table
CREATE TABLE library.books (
    id SERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    author VARCHAR(255) NOT NULL,
    cover TEXT,
    isbn VARCHAR(20) UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);

-- Create inventory table
CREATE TABLE library.inventory (
    book_id INTEGER PRIMARY KEY,
    quantity INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_inventory_book FOREIGN KEY (book_id) REFERENCES library.books(id) ON DELETE CASCADE
);

-- Create loans table
CREATE TABLE library.loans (
    id SERIAL PRIMARY KEY,
    book_id INTEGER NOT NULL,
    user_id INTEGER NOT NULL,
    loan_type library.loan_type NOT NULL,
    start_date TIMESTAMP NOT NULL,
    due_date TIMESTAMP NOT NULL,
    returned_date TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP,
    CONSTRAINT fk_loans_book FOREIGN KEY (book_id) REFERENCES library.books(id) ON DELETE CASCADE,
    CONSTRAINT fk_loans_user FOREIGN KEY (user_id) REFERENCES library.users(id) ON DELETE CASCADE
);

-- Create role_access table (many-to-many relationship)
CREATE TABLE library.role_access (
    role_id INTEGER NOT NULL,
    access_id INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (role_id, access_id),
    CONSTRAINT fk_role_access_role FOREIGN KEY (role_id) REFERENCES library.roles(id) ON DELETE CASCADE,
    CONSTRAINT fk_role_access_access FOREIGN KEY (access_id) REFERENCES library.access(id) ON DELETE CASCADE
);
