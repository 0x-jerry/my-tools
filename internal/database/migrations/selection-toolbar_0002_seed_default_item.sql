DROP TABLE IF EXISTS selection_toolbar_settings;

INSERT INTO selection_toolbar_items (position, label, icon, link, enabled)
SELECT 0, '加入生词本', 'book', 'mytools://tool/vocab?action=add&word={selection}', 1
WHERE NOT EXISTS (SELECT 1 FROM selection_toolbar_items);
