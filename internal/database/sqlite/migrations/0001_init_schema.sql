-- +goose Up
CREATE TABLE channels (
    channel_id TEXT PRIMARY KEY,
    channel_name TEXT DEFAULT "" NOT NULL
);

CREATE TABLE events (
    event_id INTEGER PRIMARY KEY AUTOINCREMENT,
    channel_id TEXT REFERENCES channels(channel_id) ON DELETE CASCADE ON UPDATE CASCADE,
    start_at DATETIME NOT NULL,
    stops_at DATETIME NOT NULL,
    content BLOB NOT NULL
);

-- +goose Down
DROP TABLE events;
DROP TABLE channels;
