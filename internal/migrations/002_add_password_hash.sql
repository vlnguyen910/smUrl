-- Migration 002: Add password_hash to existing users table (if upgrading from stage-04)

ALTER TABLE users ADD COLUMN IF NOT EXISTS password_hash TEXT NOT NULL DEFAULT '';
