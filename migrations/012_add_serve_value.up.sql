-- Add serve_value column to rules table for inline targeting values
ALTER TABLE rules ADD COLUMN serve_value JSONB;
