DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS stickers;
CREATE TABLE users(
    id INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL,
    username VARCHAR(50) NOT NULL,
    tempPass VARCHAR(25) NOT NULL,
    stickers_total INTEGER NOT NULL
);
CREATE TABLE stickers(
    id INTEGER PRIMARY KEY AUTOINCREMENT NOT NULL,
    filename VARCHAR(50) NULL,
    storedName VARCHAR(25) NOT NULL,
    data TEXT DEFAULT "16616" 
);
INSERT INTO users (username, tempPass, stickers_total) VALUES ('MyName', 'Mypass', 18);