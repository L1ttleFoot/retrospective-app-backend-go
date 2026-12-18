DELETE FROM users 
WHERE is_guest = TRUE OR username IS NULL;

ALTER TABLE users
DROP CONSTRAINT IF EXISTS check_auth_method;

ALTER TABLE users
ADD CONSTRAINT check_auth_method
CHECK (
    (username IS NOT NULL AND password IS NOT NULL)
    OR
    (telegram_id IS NOT NULL)
);

ALTER TABLE users
ALTER COLUMN username SET NOT NULL;