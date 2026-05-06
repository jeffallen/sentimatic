ALTER TABLE sentiments ADD COLUMN api_request TEXT NOT NULL DEFAULT '';
ALTER TABLE sentiments ADD COLUMN api_response TEXT NOT NULL DEFAULT '';

INSERT OR IGNORE INTO migrations (migration_number, migration_name)
VALUES (003, '003-api-debug');
