DROP INDEX IF EXISTS storages_short_code_uq;
ALTER TABLE storages DROP COLUMN IF EXISTS short_code;
