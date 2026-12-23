CREATE TABLE users (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 email text NOT NULL UNIQUE, name text NOT NULL, timezone text NOT NULL,
 salt text NOT NULL, password_hash bytea NOT NULL
);
CREATE TABLE sessions (
 digest bytea PRIMARY KEY,
 user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 expires_at timestamptz NOT NULL
);
CREATE TABLE pantry_lots (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 ingredient_id bigint NOT NULL REFERENCES ingredients,
 quantity numeric CHECK(quantity>0),
 approximate boolean NOT NULL DEFAULT false,
 expires_on date,
 CHECK(quantity IS NOT NULL OR NOT approximate)
);
CREATE INDEX lots_owner_date ON pantry_lots(user_id,expires_on);
INSERT INTO ingredients(name,unit) VALUES ('Творог','г'),('Мука','г'),('Пенне','г'),('Шампиньоны','г'),('Сливки','мл'),('Огурцы','г'),('Фета','г'),('Черника','г'),('Сметана','г') ON CONFLICT DO NOTHING;
