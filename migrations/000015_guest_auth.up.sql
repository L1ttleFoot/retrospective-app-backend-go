ALTER TABLE users
    ALTER COLUMN username DROP NOT NULL;

ALTER TABLE users
    DROP CONSTRAINT check_auth_method;

ALTER TABLE users
    ADD CONSTRAINT check_auth_method
    CHECK (
        (username IS NOT NULL AND password IS NOT NULL)
        OR
        (telegram_id IS NOT NULL)
        OR
        (is_guest = TRUE)
    );