CREATE TABLE IF NOT EXISTS baby (
    id           TEXT    PRIMARY KEY,
    name         TEXT    NOT NULL,
    dob          TEXT    NOT NULL,
    pic          TEXT,
    last_awoken  INTEGER
);

CREATE TABLE IF NOT EXISTS sleep (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    baby_id    TEXT    NOT NULL REFERENCES baby(id),
    start_time INTEGER NOT NULL,
    end_time   INTEGER
);
