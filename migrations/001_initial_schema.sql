-- ============================================================
-- Migration: 001_initial_schema.sql
-- Run this against your SQL Server database ONCE before
-- starting the API.
--
-- Connect with: sqlcmd -S localhost -U sa -P YourPass -d ProductsDB
-- Run with:     sqlcmd -S localhost -U sa -P YourPass -d ProductsDB -i migrations/001_initial_schema.sql
-- ============================================================

-- Create database if it doesn't exist (run as master)
-- IF NOT EXISTS (SELECT name FROM sys.databases WHERE name = 'ProductsDB')
--     CREATE DATABASE ProductsDB;
-- GO

USE ProductsDB;
GO

-- ── Users table (for JWT auth) ─────────────────────────────────────────────
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'users')
BEGIN
    CREATE TABLE users (
        id          INT IDENTITY(1,1) PRIMARY KEY,
        name        NVARCHAR(100)  NOT NULL,
        email       NVARCHAR(255)  NOT NULL,
        password    NVARCHAR(255)  NOT NULL,          -- bcrypt hash
        role        NVARCHAR(20)   NOT NULL DEFAULT 'user', -- 'user' | 'admin'
        is_active   BIT            NOT NULL DEFAULT 1,
        created_at  DATETIME2      NOT NULL DEFAULT GETUTCDATE(),
        updated_at  DATETIME2      NOT NULL DEFAULT GETUTCDATE(),

        CONSTRAINT UQ_users_email UNIQUE (email),
        CONSTRAINT CK_users_role  CHECK  (role IN ('user', 'admin'))
    );

    PRINT 'Created table: users';
END
GO

-- ── Categories table ───────────────────────────────────────────────────────
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'categories')
BEGIN
    CREATE TABLE categories (
        id          INT IDENTITY(1,1) PRIMARY KEY,
        name        NVARCHAR(100)  NOT NULL,
        slug        NVARCHAR(100)  NOT NULL,
        description NVARCHAR(500)  NULL,
        created_at  DATETIME2      NOT NULL DEFAULT GETUTCDATE(),

        CONSTRAINT UQ_categories_slug UNIQUE (slug)
    );

    -- Seed default categories
    INSERT INTO categories (name, slug, description) VALUES
        ('Electronics',  'electronics',  'Electronic devices and accessories'),
        ('Books',        'books',        'Physical and digital books'),
        ('Furniture',    'furniture',    'Home and office furniture'),
        ('Clothing',     'clothing',     'Apparel and fashion'),
        ('Sports',       'sports',       'Sports and outdoor equipment');

    PRINT 'Created table: categories';
END
GO

-- ── Products table ─────────────────────────────────────────────────────────
IF NOT EXISTS (SELECT * FROM sys.tables WHERE name = 'products')
BEGIN
    CREATE TABLE products (
        id            INT IDENTITY(1,1) PRIMARY KEY,
        name          NVARCHAR(200)    NOT NULL,
        description   NVARCHAR(MAX)    NULL,
        price         DECIMAL(10, 2)   NOT NULL,
        stock         INT              NOT NULL DEFAULT 0,
        sku           NVARCHAR(100)    NOT NULL,         -- Stock Keeping Unit
        category_id   INT              NOT NULL,
        is_active     BIT              NOT NULL DEFAULT 1,
        created_at    DATETIME2        NOT NULL DEFAULT GETUTCDATE(),
        updated_at    DATETIME2        NOT NULL DEFAULT GETUTCDATE(),

        CONSTRAINT UQ_products_sku      UNIQUE (sku),
        CONSTRAINT FK_products_category FOREIGN KEY (category_id)
            REFERENCES categories(id) ON DELETE NO ACTION,
        CONSTRAINT CK_products_price    CHECK (price >= 0),
        CONSTRAINT CK_products_stock    CHECK (stock >= 0)
    );

    -- Index for category filtering (common query pattern)
    CREATE INDEX IX_products_category_id ON products(category_id);
    -- Index for active product listing
    CREATE INDEX IX_products_is_active   ON products(is_active);
    -- Full-text index alternative: index for LIKE name search
    CREATE INDEX IX_products_name        ON products(name);

    PRINT 'Created table: products';
END
GO

-- ── Trigger: auto-update updated_at on products ────────────────────────────
IF NOT EXISTS (SELECT * FROM sys.triggers WHERE name = 'TR_products_updated_at')
BEGIN
    EXEC('
    CREATE TRIGGER TR_products_updated_at
    ON products
    AFTER UPDATE
    AS
    BEGIN
        SET NOCOUNT ON;
        UPDATE products
        SET updated_at = GETUTCDATE()
        FROM products p
        INNER JOIN inserted i ON p.id = i.id;
    END
    ');
    PRINT 'Created trigger: TR_products_updated_at';
END
GO

-- ── Trigger: auto-update updated_at on users ──────────────────────────────
IF NOT EXISTS (SELECT * FROM sys.triggers WHERE name = 'TR_users_updated_at')
BEGIN
    EXEC('
    CREATE TRIGGER TR_users_updated_at
    ON users
    AFTER UPDATE
    AS
    BEGIN
        SET NOCOUNT ON;
        UPDATE users
        SET updated_at = GETUTCDATE()
        FROM users u
        INNER JOIN inserted i ON u.id = i.id;
    END
    ');
    PRINT 'Created trigger: TR_users_updated_at';
END
GO

PRINT '✅ Migration 001 complete.';
GO
