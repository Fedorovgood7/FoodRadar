CREATE TABLE shopping_lists (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 name text NOT NULL
);
CREATE INDEX shopping_owner ON shopping_lists(user_id);
CREATE TABLE shopping_items (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 list_id bigint NOT NULL REFERENCES shopping_lists ON DELETE CASCADE,
 name text NOT NULL, amount text NOT NULL, checked boolean NOT NULL DEFAULT false,
 suggestion text, UNIQUE(list_id,suggestion)
);
CREATE TABLE pantry_minimums (
 user_id bigint REFERENCES users ON DELETE CASCADE,
 ingredient bigint REFERENCES ingredients,
 minimum numeric NOT NULL CHECK(minimum>0), PRIMARY KEY(user_id,ingredient)
);
CREATE TABLE nutrition_entries (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 user_id bigint NOT NULL REFERENCES users ON DELETE CASCADE,
 day date NOT NULL, name text NOT NULL, source text NOT NULL,
 quantity numeric NOT NULL CHECK(quantity>0), unit text NOT NULL,
 nutrients jsonb NOT NULL, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX nutrition_owner_day ON nutrition_entries(user_id,day);
CREATE TABLE nutrition_goals (
 user_id bigint REFERENCES users ON DELETE CASCADE,
 day date NOT NULL, nutrients jsonb NOT NULL, PRIMARY KEY(user_id,day)
);
