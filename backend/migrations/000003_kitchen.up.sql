ALTER TABLE users ADD COLUMN equipment text[];
ALTER TABLE pantry_lots ALTER COLUMN ingredient_id DROP NOT NULL,
 ADD COLUMN custom_name text, ADD COLUMN custom_unit text,
 ADD CONSTRAINT named_lot CHECK(ingredient_id IS NOT NULL OR (custom_name IS NOT NULL AND custom_unit IS NOT NULL));
