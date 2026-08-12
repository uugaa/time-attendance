# Хөгжүүлэлтийн заавар

## Шаардлага

Go 1.25+ · Node 22+ · Docker Compose

---

## 1. Дэд бүтэц асаах

```bash
cp .env.example .env
```

Порт давхцвал `.env`-д өөрчилнө (`POSTGRES_PORT`, `REDIS_PORT`, `MINIO_PORT`,
`TA_API_PORT` ба тэдгээрт харгалзах `TA_POSTGRE_PORT`, `TA_REDIS_ADDRESS`,
`TA_STORAGE_S3_ENDPOINT`).

```bash
docker compose up -d postgres redis minio
docker compose ps          # гурвуулаа healthy байх ёстой
```

## 2. Backend

```bash
cd backend

go run . -migrate -seed    # схем + байгууллага + албан тушаал + админ
go run .                   # сервер
go run . -gen-keys         # ECDSA түлхүүр гараар үүсгэх (production)
```

| Флаг | Утга |
|---|---|
| `-p` | HTTP порт (`TA_API_PORT` env-ээр ч болно) |
| `-cp` | config файлын зам |
| `-ll` | лог түвшин: `debug` / `info` / `warning` / `error` |
| `-migrate` | `AutoMigrate` + `pkg/model/migrations/*.sql` |
| `-drop` | ⚠ хүснэгтүүдийг устгаад дахин үүсгэх (production-д хориотой) |
| `-seed` | лавлах өгөгдөл + админ хэрэглэгч |
| `-seed-admin` | `username:password` хэлбэрээр админ |
| `-gen-keys` | ECDSA түлхүүрийн хос үүсгээд гарах |

Шалгах:

```bash
curl localhost:8080/health
curl localhost:8080/ready     # postgres + redis
```

## 3. Frontend

```bash
cd web
npm install
npm run dev        # http://localhost:3000
```

API хаягийг `web/.env`-ээс:

```
NUXT_PUBLIC_API_BASE=http://localhost:8080/api/v1
```

⚠ API-ийн `TA_CORS_ALLOW_ORIGINS` дотор frontend-ийн origin байх ёстой.
Credentials-тэй тул wildcard (`*`) хориотой (§42).

## 4. Бүрэн угсралт (Docker)

```bash
docker compose --profile app up -d --build
```

---

## Тест

```bash
cd backend
go test ./...
go test ./pkg/model/ -run TestEmployment -v
go vet ./...
gofmt -l .          # хоосон гарах ёстой
```

Тестийн бүрэн жагсаалт [architecture.md §6](architecture.md#6-тестийн-кейсийн-жагсаалт-536)-д.

---

## Шинэ модуль нэмэх дараалал

Үе шат бүрт ижил дараалал давтагдана:

1. **Entity** — `pkg/model/<домэйн>.go`, дараа нь `migrate.go`-ийн
   `migrationOrder()`-т бүртгэнэ (гадаад түлхүүрийн дарааллаар).
   AutoMigrate хийж чадахгүй индекс/constraint нь `pkg/model/migrations/00N_*.sql`.
2. **DTO** — `pkg/model/dto_<домэйн>.go`, `validate` таг заавал.
   Жагсаалтын хүсэлт `GetQueries() ([]string, []any)` хэрэгжүүлнэ.
3. **Цэвэр функц** — тооцоолол байвал `pkg/model/<домэйн>_rule.go` + unit тест.
   ⚠ DB-д хандахгүй, `time.Now()` дуудахгүй (§17, §51.4).
4. **Service** — `pkg/service/<домэйн>_service.go`.
   Метод бүр: `safe(c, func() *util.ResponseWrapper { … })`,
   `api.Scan` → `currentActor` → эрх шалгах → логик → `audit`.
5. **Handler** — `pkg/handler/routes.go`-д Group + Post, `pkg/handler/main.go`-ийн
   `RegisterAll` дотор бүртгэнэ.
6. **Frontend төрөл** — `web/shared/types/api.ts`, дараа нь дэлгэц.

---

## Тогтмол дүрмүүд

| Дүрэм | Шалтгаан |
|---|---|
| `TableName()` метод бичихгүй | GORM-д NamingStrategy-г дардаг → `t_` угтвар үйлчлэхээ болино |
| `bool` талбарт `default:true` тавихгүй | GORM `false`-ыг INSERT-ээс хасдаг → худал утга хадгалагдана |
| Хамрах хүрээнд `InStrict` ашиглана | `In` нь хоосон жагсаалтад БҮГДИЙГ нээнэ → эрхийн цоорхой |
| Хэрэглэгчийн `sort`-ыг шууд `Order()`-т өгөхгүй | `pgsqlgorm.SanitizeSort` дамжина (SQL тарилга) |
| Мөнгө/цагт `float64` ашиглахгүй | минут = `int`, мөнгө = `numeric(18,2)` (§51.5) |
| Timestamp UTC, `work_date` нь `date` | Шөнийн ээлж буруу өдөрт орохоос сэргийлнэ (§44) |
| `attendance_event`-д UPDATE/DELETE хийхгүй | Event ledger — засварыг `correction` event-ээр (§9, §52) |

Эдгээрийн эхний гурвыг `pkg/model/schema_test.go` ба
`pkg/core/filter/filter_test.go` автоматаар хамгаална.

---

## Түгээмэл асуудал

**`relation "t_xxx" does not exist`** — entity-г `migrationOrder()`-т бүртгээгүй,
эсвэл `TableName()` метод үлдсэн байна.

**Хугацаа `+08:00`-оор буцаж байна** — `main.go` дахь `time.Local = time.UTC`
арилсан байна. pgx нь `timestamptz`-ийг `time.Local`-д буулгадаг.

**Нэвтэрсэн боловч 401 буцаж байна** — Redis дахин асаж токен алдагдсан.
Redis нь бүртгэлийн эх сурвалж биш — дахин нэвтэрнэ (§40).

**CORS алдаа** — `TA_CORS_ALLOW_ORIGINS`-д frontend-ийн origin нэмнэ.
