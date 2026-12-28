CREATE TABLE selection_toolbar_settings (
  id INTEGER PRIMARY KEY CHECK (id = 1),
  auto_trigger INTEGER NOT NULL DEFAULT 1,
  mouse_gesture INTEGER NOT NULL DEFAULT 1,
  selection_events INTEGER NOT NULL DEFAULT 1,
  listen_clipboard INTEGER NOT NULL DEFAULT 0,
  shortcut_enabled INTEGER NOT NULL DEFAULT 1,
  shortcut TEXT NOT NULL DEFAULT '',
  updated_at INTEGER NOT NULL
);

CREATE TABLE selection_toolbar_items (
  position INTEGER PRIMARY KEY,
  label TEXT NOT NULL,
  icon TEXT NOT NULL DEFAULT '',
  link TEXT NOT NULL,
  enabled INTEGER NOT NULL DEFAULT 1
);
