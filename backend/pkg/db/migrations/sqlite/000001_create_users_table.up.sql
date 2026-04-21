CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    email TEXT UNIQUE,
    password TEXT,
    firstName TEXT,
    lastName TEXT,
    dob TEXT,
    nickname TEXT,
    about TEXT,
    avatar TEXT,
    is_private BOOLEAN DEFAULT FALSE
);
