CREATE TABLE ingredients (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 name text NOT NULL UNIQUE,
 unit text NOT NULL CHECK (unit IN ('г','мл','шт.'))
);
INSERT INTO ingredients(name,unit) VALUES ('Молоко','мл'),('Яйца','шт.'),('Томаты','г'),('Шпинат','г');
