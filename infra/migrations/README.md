# Migration

| Хавтас | Хэзээ ажиллах | Хэн ажиллуулах |
|---|---|---|
| `init/` | Өгөгдлийн сан **анх** үүсэхэд нэг удаа | PostgreSQL контейнер (`docker-entrypoint-initdb.d`) |
| `backend/pkg/model/migrations/` | `AutoMigrate` **дараа** бүр удаа (idempotent) | Go binary (`-migrate` flag, `go:embed`) |
| энэ хавтас, дугаартай `.sql` | Production-д гарахаас өмнө | Гараар / CI |

## MVP-ийн горим (§37)

Схемийг GORM `AutoMigrate` хариуцна:

```bash
cd backend && go run . -migrate        # схем үүсгэх/шинэчлэх
cd backend && go run . -migrate -seed  # + анхны өгөгдөл
```

`AutoMigrate` хийж чадахгүй зүйлс (partial unique index, шалгалтын constraint,
partition, generated column) нь `backend/pkg/model/migrations/*.sql` дотор.
Эдгээр нь binary дотор шингэсэн (`go:embed`) тул Docker дотор ч ажиллана.
Файл бүр **дахин ажиллуулахад аюулгүй** байх ёстой (`IF NOT EXISTS`).

## Production руу шилжих үед

Үе 5-аас өмнө: одоогийн схемийг `pg_dump --schema-only`-оор гаргаж,
энэ хавтарт `0001_initial.sql` болгон тогтоогоод, цаашид дугаартай
migration файлаар явна. `AutoMigrate` унтраана.
