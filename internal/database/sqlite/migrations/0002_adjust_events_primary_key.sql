-- +goose Up
CREATE TABLE events_new (
    channel_id TEXT PRIMARY KEY REFERENCES channels(channel_id) ON DELETE CASCADE ON UPDATE CASCADE,
    event_id INTEGER NOT NULL,
    start_at INTEGER NOT NULL,
    stops_at INTEGER NOT NULL,
    content BLOB NOT NULL
);
INSERT INTO events_new (
    channel_id, event_id, start_at, stops_at, content
) SELECT
    channel_id, event_id, start_at, stops_at, content
FROM events;
DROP TABLE events;
ALTER TABLE events_new RENAME TO events;

-- +goose Down
CREATE TABLE events_new (
    event_id INTEGER PRIMARY KEY AUTOINCREMENT,
    channel_id TEXT REFERENCES channels(channel_id) ON DELETE CASCADE ON UPDATE CASCADE,
    start_at INTEGER NOT NULL,
    stops_at INTEGER NOT NULL,
    content BLOB NOT NULL
);
INSERT INTO events_new (
    channel_id, event_id, start_at, stops_at, content
) SELECT
    channel_id, event_id, start_at, stops_at, content
FROM events;
DROP TABLE events;
ALTER TABLE events_new RENAME TO events;