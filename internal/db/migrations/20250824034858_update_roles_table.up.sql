ALTER TABLE roles
    ALTER COLUMN name SET NOT NULL;

ALTER TABLE roles
    ADD CONSTRAINT roles_name_unique UNIQUE (name);
