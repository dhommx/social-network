UPDATE users SET nickname = '' WHERE nickname != '' AND id NOT IN (
    SELECT MIN(id) FROM users WHERE nickname != '' GROUP BY nickname
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_nickname ON users(nickname) WHERE nickname != '';
