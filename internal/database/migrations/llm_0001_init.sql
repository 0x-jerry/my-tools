CREATE TABLE llm_providers (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	base_url TEXT NOT NULL,
	api_key TEXT NOT NULL DEFAULT '',
	model TEXT NOT NULL DEFAULT '',
	thinking_level TEXT NOT NULL DEFAULT 'none',
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
);

CREATE TABLE llm_prompts (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	agent TEXT NOT NULL,
	name TEXT NOT NULL,
	icon TEXT NOT NULL DEFAULT '',
	instruction TEXT NOT NULL DEFAULT '',
	provider_id INTEGER NOT NULL DEFAULT 0,
	model_override TEXT NOT NULL DEFAULT '',
	thinking_level TEXT NOT NULL DEFAULT '',
	sort_order INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
);

CREATE UNIQUE INDEX llm_prompts_agent ON llm_prompts(agent COLLATE NOCASE);

CREATE TABLE llm_chats (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	prompt_id INTEGER NOT NULL DEFAULT 0,
	provider_id INTEGER NOT NULL DEFAULT 0,
	created_at INTEGER NOT NULL,
	updated_at INTEGER NOT NULL
);

CREATE INDEX llm_chats_updated ON llm_chats(updated_at DESC, id DESC);

CREATE TABLE llm_messages (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	chat_id INTEGER NOT NULL,
	role TEXT NOT NULL,
	content TEXT NOT NULL DEFAULT '',
	reasoning TEXT NOT NULL DEFAULT '',
	created_at INTEGER NOT NULL
);

CREATE INDEX llm_messages_chat ON llm_messages(chat_id, id);

INSERT INTO llm_providers (name, base_url, api_key, model, thinking_level, created_at, updated_at)
VALUES ('OpenAI', 'https://api.openai.com/v1', '', 'gpt-4o-mini', 'none', strftime('%s','now'), strftime('%s','now'));

INSERT INTO llm_prompts (agent, name, icon, instruction, provider_id, model_override, thinking_level, sort_order, created_at, updated_at)
VALUES ('explain', 'Explain', 'sparkles', 'Explain the following text clearly and concisely.', (SELECT id FROM llm_providers ORDER BY id LIMIT 1), '', '', 1, strftime('%s','now'), strftime('%s','now'));
