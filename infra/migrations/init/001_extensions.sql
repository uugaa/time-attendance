-- Өгөгдлийн сан анх үүсэхэд нэг удаа ажиллана (docker-entrypoint-initdb.d).
-- Хүснэгт үүсгэхгүй — тэдгээрийг GORM AutoMigrate хариуцна (§37).

CREATE EXTENSION IF NOT EXISTS pgcrypto;   -- gen_random_uuid()
CREATE EXTENSION IF NOT EXISTS btree_gist; -- ирээдүйд: хугацааны давхцал шалгах constraint

SET TIME ZONE 'UTC';
