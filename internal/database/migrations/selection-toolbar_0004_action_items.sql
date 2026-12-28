ALTER TABLE selection_toolbar_items RENAME TO selection_toolbar_items_legacy;

CREATE TABLE selection_toolbar_items (
  position INTEGER PRIMARY KEY,
  action_id TEXT NOT NULL,
  label TEXT NOT NULL DEFAULT '',
  icon TEXT NOT NULL DEFAULT '',
  config TEXT NOT NULL DEFAULT '{}',
  enabled INTEGER NOT NULL DEFAULT 1
);
