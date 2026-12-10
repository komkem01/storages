-- existing rows were uploaded to the default bucket; adjust before running if S3_BUCKET_NAME differs
ALTER TABLE storages ADD COLUMN IF NOT EXISTS bucket VARCHAR(255) NOT NULL DEFAULT 'storages';
ALTER TABLE storages ALTER COLUMN bucket DROP DEFAULT;
COMMENT ON COLUMN storages.bucket IS 'bucket ที่เก็บไฟล์';
