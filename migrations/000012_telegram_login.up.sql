ALTER TABLE users
ALTER COLUMN password DROP NOT NULL;

ALTER TABLE users
ADD COLUMN telegram_id BIGINT UNIQUE;

ALTER TABLE users
ADD CONSTRAINT check_auth_method
CHECK (
    (username IS NOT NULL AND password IS NOT NULL)
    OR
    (telegram_id IS NOT NULL)
);
