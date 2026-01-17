-- Restore variation_id NOT NULL constraint and foreign key
ALTER TABLE rules ADD CONSTRAINT rules_variation_id_fkey FOREIGN KEY (variation_id) REFERENCES variations(id);
ALTER TABLE rules ALTER COLUMN variation_id SET NOT NULL;
