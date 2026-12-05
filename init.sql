PRAGMA foreign_keys = ON;

CREATE TABLE IF NOT EXISTS store (
    id INTEGER PRIMARY KEY,
    name TEXT UNIQUE,
    emoji TEXT
);

CREATE TABLE IF NOT EXISTS category (
    id INTEGER PRIMARY KEY,
    name TEXT UNIQUE,
    emoji TEXT
);

CREATE TABLE IF NOT EXISTS purchase (
    id INTEGER PRIMARY KEY,
    product_name TEXT,
    quantity REAL,
    price INTEGER,
    date TEXT,
    category_id INTEGER DEFAULT 1,
    store_id INTEGER DEFAULT 1,
    FOREIGN KEY(category_id) REFERENCES category(id) ON DELETE SET DEFAULT,
    FOREIGN KEY(store_id) REFERENCES store(id) ON DELETE SET DEFAULT
);

INSERT INTO store(name, emoji) VALUES('Неизвестный', '👻');
INSERT INTO category(name, emoji) VALUES('Другое', '📚');
