CREATE TABLE IF NOT EXISTS sessions (
    token TEXT PRIMARY KEY,
    user_id INTEGER,
    expires DATETIME,
    FOREIGN KEY (user_id) REFERENCES users(id)
);
