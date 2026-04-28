UPDATE users SET username = lower(username);

UPDATE users
SET username = ''
WHERE username != ''
  AND id NOT IN (
    SELECT MIN(id)
    FROM users
    WHERE username != ''
    GROUP BY lower(username)
  );

DROP INDEX IF EXISTS idx_users_username;
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username ON users(username COLLATE NOCASE) WHERE username != '';
