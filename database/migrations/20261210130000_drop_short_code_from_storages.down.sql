ALTER TABLE storages ADD COLUMN IF NOT EXISTS short_code VARCHAR(8);
UPDATE storages SET short_code = SUBSTRING(REPLACE(gen_random_uuid()::text, '-', '') FROM 1 FOR 8) WHERE short_code IS NULL;
ALTER TABLE storages ALTER COLUMN short_code SET NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS storages_short_code_uq ON storages (short_code);
COMMENT ON COLUMN storages.short_code IS 'โค้ดสั้นสำหรับลิงก์สาธารณะของไฟล์ (6-8 ตัวอักษร)';
