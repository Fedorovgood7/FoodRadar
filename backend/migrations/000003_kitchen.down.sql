-- Refuse rollback if custom data would be lost.
DO $$ BEGIN IF EXISTS (SELECT FROM pantry_lots WHERE custom_name IS NOT NULL)
THEN RAISE EXCEPTION 'Custom lots must be migrated first'; END IF; END $$;
ALTER TABLE pantry_lots DROP CONSTRAINT named_lot, DROP COLUMN custom_name, DROP COLUMN custom_unit, ALTER COLUMN ingredient_id SET NOT NULL;
ALTER TABLE users DROP COLUMN equipment;
