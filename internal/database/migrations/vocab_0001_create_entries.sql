CREATE TABLE vocab_entries (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  term TEXT NOT NULL COLLATE NOCASE UNIQUE,
  phonetic TEXT NOT NULL DEFAULT '',
  audio_url TEXT NOT NULL DEFAULT '',
  definitions_json TEXT NOT NULL DEFAULT '[]',
  examples_json TEXT NOT NULL DEFAULT '[]',
  adapter_id TEXT NOT NULL,
  looked_up_at INTEGER NOT NULL,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);
