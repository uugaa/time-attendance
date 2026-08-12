# Архитектур — §53-ийн гаралт

Энэ баримт нь master prompt §53 "Эхний даалгавар"-ын хариу. Код бичихийн өмнөх эцсийн шийдвэрүүд.

Эх сурвалж: [Master Development Prompt](../prompt/Цаг%20бүртгэлийн%20систем%20—%20Master%20Development%20Prompt.md) · [data-model.md](data-model.md) · [api-map.md](api-map.md)

---

## 1. Архитектурын хураангуй

```text
┌──────────────┐   ┌──────────────┐   ┌────────────────────┐
│ web/ (Nuxt4) │   │ field/ (PWA) │   │ Биометр төхөөрөмж  │
│ админ, ХН    │   │ offline queue│   │ ZKTeco / Hikvision │
└──────┬───────┘   └──────┬───────┘   └─────────┬──────────┘
       │ POST /api/v1     │ /mobile/sync        │ /device/push (HMAC)
       └──────────────────┴─────────────────────┘
                          │  Nginx (TLS)
                 ┌────────▼─────────┐
                 │  Go API (Fiber3) │
                 │ handler→service  │
                 │      →model      │
                 └───┬────┬────┬────┘
        ┌────────────┘    │    └────────────┐
   ┌────▼─────┐    ┌──────▼──────┐   ┌──────▼──────┐
   │PostgreSQL│    │    Redis    │   │    MinIO    │
   │ эх сурв. │    │ токен,кэш,  │   │ зураг,файл  │
   │          │    │ дараалал    │   │             │
   └──────────┘    └──────┬──────┘   └─────────────┘
                          │
                   ┌──────▼───────┐
                   │  worker-үүд  │ recompute · device-sync
                   │ (нэг binary) │ timesheet-build · report
                   └──────────────┘
```

### Гурван зарчим

**1. Event ledger** — `attendance_event` (INSERT only) → цэвэр функц `ComputeDay` → `attendance_day` (дахин бодогддог) → `timesheet_line` (Т-12). Ямар ч тоог түүхий бүртгэл рүү мөшгих боломжтой.

**2. Дүрэм нь өгөгдөл** — Хуулийн коэффициент `pay_rule_set`-д, хувилбартай. Код нь дүрмийг **тайлбарлана**, агуулахгүй.

**3. Түгжээ нь эцсийн** — `timesheet_period.status = locked` болсны дараа тухайн хугацаа өөрчлөгдөхгүй. Хожуу залруулга нь дараагийн үеийн `timesheet_adjustment` мөр.

### Давхаргын урсгал

```text
HTTP → handler (route бүртгэл)
     → service (эрх, транзакц, аудит, DB query)
     → model  (entity, DTO, цэвэр дүрмийн функц)
     → core   (домэйн мэдэхгүй дэд бүтэц)
```

Импортын чиглэл: `handler → service → model → core`. Буцаж импортлохгүй.
Цорын ганц үл хамаарах зүйл: `core/queue` нь job төлөвийг DB-д хадгалахын тулд `model`-ийн `job` entity-г мэднэ.

---

## 2. Хавтасны бүтэц

```text
/
├── backend/
│   ├── main.go                  bootstrap, migrate, seed, worker, graceful shutdown
│   ├── pkg/
│   │   ├── conf/                viper тохиргоо (env override)
│   │   ├── config/config.yml    анхдагч тохиргоо
│   │   ├── core/
│   │   │   ├── api/             fiber server, Scan, CORS, request_id
│   │   │   ├── auth/            ECDSA JWT, opaque access token, RBAC middleware
│   │   │   ├── pgsqlgorm/       GORM холболт, Tx, Pagination
│   │   │   ├── redism/          Redis клиент
│   │   │   ├── util/            ResponseWrapper, алдааны код, цаг
│   │   │   ├── zaplogger/       структурт лог
│   │   │   └── filter/          динамик шүүлтүүр
│   │   ├── model/               entity + DTO + цэвэр функц + generic repo
│   │   ├── service/             бизнес логик, actor/RBAC, seed
│   │   └── handler/             route бүртгэл
│   └── log/
├── web/                         Nuxt 4 — админ/менежер
├── field/                       Nuxt 4 PWA — талбай (Үе 3)
├── infra/{nginx,docker,migrations}/
├── docs/
├── prompt/
└── docker-compose.yml
```

---

## 3. `pkg/core` модулийн хил хязгаар (§53.4)

Дүрэм: **`core` нь домэйныг мэдэхгүй.** "Ажилтан", "ирц", "объект" гэсэн үг `core` дотор гарахгүй.

| Модуль | Эзэмших зүйл | Хилээс гадуур (өөр давхаргад) |
|---|---|---|
| `api` | Fiber server амьдралын мөчлөг, CORS, `request_id`, `Scan(c, &req)` = body bind + validate, `safe()` panic барих | Route тодорхойлолт (`handler`), эрхийн шийдвэр (`service`) |
| `auth` | ECDSA түлхүүр, JWT sign/parse, opaque access token ↔ Redis, `Authenticated()` / `AllowRoles()` middleware | Роль тус бүрийн бизнес утга, объектын хамрах хүрээ (`service.actor`) |
| `pgsqlgorm` | Холболтын сан, `Tx(ctx, fn)`, `Pagination[T]`, `TablePrefix` | Entity тодорхойлолт, query агуулга |
| `redism` | Клиент, түлхүүрийн угтвар, `Lock/Unlock`, `Cache` helper | Юуг кэшлэх шийдвэр |
| `util` | `ResponseWrapper`, алдааны код, `NowUTC/Location/LocalDate` | Алдааны текстийн домэйн утга |
| `zaplogger` | zap + lumberjack, JSON гаралт, `With(request_id)` | Юуг логлох |
| `filter` | `[]string fields` + `[]any values` → GORM `Where` | Талбарын нэр (`model` DTO өгнө) |
| `queue` (Үе 2) | Redis дараалал, worker сан, idempotency, backoff, deadletter | Job-ийн агуулга (`service` бүртгүүлнэ) |
| `storage` (Үе 3) | MinIO, presigned URL, төрөл шалгах | Bucket-ийн домэйн бүтэц |
| `device` (Үе 4) | `Adapter` интерфэйс, ZKTeco/Hikvision протокол | Punch → event хөрвүүлэлт (`service`) |
| `export` (Үе 5) | excelize/PDF үүсгэгч, `Sheet` абстракц | Т-12 маягтын байрлал (`service`) |

### Тохиролцоо: хариултын хэлбэр

`core/util.ResponseWrapper` нь **бүх** endpoint-ийн цорын ганц гаралт:

```json
{ "code": 200, "status": "success", "message": "Амжилттай", "result": {}, "valid_error": null }
```

`service` метод бүр `*util.ResponseWrapper` буцаана, `api.Safe()` түүнийг HTTP болгоно. Handler дотор `c.JSON(...)` шууд дуудахгүй.

### Тохиролцоо: токен

```text
POST /auth/login
  → JWT (ECDSA ES256) үүсгэнэ — сервер талд үлдэнэ
  → opaque UUID үүсгэнэ → Redis: TA_TOKEN:{uuid} = JWT (TTL = access_ttl)
  → клиентэд зөвхөн uuid буцаана

Хүсэлт: Authorization: Bearer {uuid}
  → Redis-ээс JWT татна → parse → claims → fiber.Locals("claims")
```

Ингэснээр серверээс токеныг нэн даруй хүчингүй болгох боломжтой (Redis-ээс устгах). Redis унасан үед хэрэглэгч дахин нэвтэрнэ — цаг бүртгэлийн өгөгдөл алдагдахгүй.

---

## 4. Өгөгдлийн модель — Үе 1-ийн DDL

Бүрэн загвар [data-model.md](data-model.md)-д. Үе 1-д дараах 9 хүснэгт үүснэ (GORM `AutoMigrate`, угтвар `t_`):

```sql
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Reference
t_position              (code pk, name, category, is_operator, default_pay_rule_set_id)

-- Байгууллага
t_organization          (id pk, name, register_no, code uniq, timezone, settings jsonb, status)
t_department            (id pk, organization_id, parent_id → t_department, name, code, head_employee_id, status)
t_site                  (id pk, organization_id, code uniq, name, contract_no, site_type,
                         lat, lng, geofence_type, geofence_radius_m, geofence_polygon jsonb,
                         corridor_width_m, start_date, end_date, manager_employee_id, status)
t_brigade               (id pk, site_id, name, code, foreman_employee_id, brigade_type, status)

-- Хүн
t_employee              (id pk, employee_no uniq, last_name, first_name, register_no uniq,
                         birth_date, gender, phone, email, address jsonb, emergency_contact jsonb,
                         photo_key, blood_type, status)
t_employment            (id pk, employee_id, contract_no, contract_type, position_code,
                         department_id, site_id, brigade_id, start_date, end_date,
                         pay_type, base_rate, shift_template_code, pay_rule_set_id,
                         vahta_pattern, termination_reason)
t_employee_assignment   (id pk, employee_id, site_id, brigade_id, from_date, to_date, reason)
t_user                  (id pk, username uniq, password_hash, role, employee_id,
                         is_active, last_login_at, must_change_password)
```

`AutoMigrate` хийж чадахгүй зүйлс `infra/migrations/*.sql`-д, `-migrate` дараа гүйцэтгэгдэнэ (partial unique index, шалгалтын constraint).

### Migration-ий дараалал

[data-model.md § Migration-ий дараалал](data-model.md#migration-ий-дараалал)-ыг дагана. Үе 1 нь 1–4 алхмыг хамарна:

```text
1. pgcrypto extension
2. t_position                        (reference, хамааралгүй)
3. t_organization → t_department → t_site → t_brigade
4. t_employee → t_employment → t_employee_assignment → t_user
```

**Мөчлөгт хамаарал:** `t_site.manager_employee_id → t_employee` ба `t_employee` нь `t_employment`-ээр дамжин `t_site`-ыг заана. Тиймээс эдгээр FK-г **GORM constraint-гүй** (`gorm:"-:migration"` биш, зүгээр `uuid` талбар + логик түвшний шалгалт) байлгана. Аппликейшн түвшинд шалгана — DB түвшний FK хийхгүй. Энэ нь seed ба импортыг хялбарчилна.

---

## 5. `ComputeDay` оролт/гаралтын бүтэц (§53.5)

`pkg/model/attendance_rule.go` — **DB-д хандахгүй, `time.Now()` дуудахгүй.** Бүх оролт параметрээр.

```go
// Оролт — тухайн ажилтны тухайн нэг өдрийн БҮХ мэдээлэл
type DayInput struct {
    EmployeeID uuid.UUID
    WorkDate   Date            // локал огноо, цагийн бүсгүй
    Location   *time.Location  // Asia/Ulaanbaatar

    Events     []DayEvent      // occurred_at-аар эрэмбэлэгдсэн, тухайн өдрийн бүх event
    Shift      *ShiftTemplate  // roster-оос; nil = хуваарьгүй өдөр
    Employment EmploymentSnap  // work_date-д хүчинтэй байсан гэрээ (одоогийнх БИШ)
    Holiday    *HolidayInfo    // nil = баяр биш
    Absence    *AbsenceInfo    // батлагдсан чөлөө; nil = байхгүй
    Vahta      *VahtaInfo      // вахтын мөчлөгийн төлөв; nil = вахтгүй
    WeekMinutes int            // тухайн 7 хоногт өмнө нь бодогдсон минут (илүү цагийн долоо хоногийн хязгаарт)
    PrevDayOut  *time.Time     // өмнөх өдрийн сүүлийн гаралт (ээлж хоорондын завсар шалгах)
}

type DayEvent struct {
    ID          uuid.UUID
    EventType   EventType     // check_in | check_out | break_start | break_end | site_change | correction | absence
    Source      Source        // device | mobile | manual | import
    OccurredAt  time.Time     // UTC
    ReceivedAt  time.Time     // UTC
    SiteID      uuid.UUID
    Approved    bool          // manual эх сурвалж батлагдсан эсэх → эвлэрүүлэлтийн тэргүүлэл
    CorrectsID  *uuid.UUID
    Flags       []string
}

// Гаралт — attendance_day-ийн бүх талбар + шийдвэрийн мөр
type DayResult struct {
    SiteID            uuid.UUID
    ShiftTemplateCode string
    FirstIn, LastOut  *time.Time
    WorkedMinutes     int
    RegularMinutes    int
    OvertimeMinutes   int
    NightMinutes      int
    HolidayMinutes    int
    WeekendMinutes    int
    BreakMinutes      int
    LateMinutes       int
    EarlyLeaveMinutes int
    Status            AttendanceStatus
    AbsenceTypeCode   string
    SourcePriority    Source            // аль эх сурвалж сонгогдсон
    HasConflict       bool
    ConflictDetail    map[Source]SourceSummary
    Segments          []DaySegment      // объект тус бүрийн минут (өртгийн хуваарилалтад)
    Flags             []string          // clock_skew, missing_checkout, excessive_duration…
    Warnings          []LawWarning      // хуулийн зөрчлийн анхааруулга (хаахгүй, зөвхөн мэдэгдэнэ)
    RuleVersion       int
}
```

**Гэрээ:** `ComputeDay(in DayInput, rules PayRuleSet) DayResult` нь **алдаа буцаахгүй**. Ямар ч гажиг оролтод үр дүн буцаана — гажгийг `Flags` дотор тэмдэглэнэ. Учир нь тооцоолол зогсох нь ажилтныг цалингүй үлдээнэ (§13).

**Дэд функцүүд** (бүгд цэвэр, тус тусдаа тесттэй):

| Функц | Хариуцлага |
|---|---|
| `PairPunches(events) ([]Interval, []Anomaly)` | in/out хосолгох, дутуу punch барих, давхардал арилгах |
| `ReconcileSources(events, rules) (Source, map[Source]SourceSummary, bool)` | Эх сурвалжийн тэргүүлэл, зөрчил илрүүлэх |
| `ApplyBreak(worked, breaks, rules) int` | Завсарлага хасах (бүртгэлээр эсвэл автомат) |
| `SplitNightMinutes(from, to, nightStart, nightEnd, loc) int` | Шөнийн минут ялгах (22:00–06:00, өдөр дамнасан ч зөв) |
| `ComputeOvertime(dayMin, weekMin, rules) (regular, overtime int)` | Өдрийн ба 7 хоногийн хязгаар |
| `SplitSegments(intervals) []DaySegment` | Объект солилтоор минутыг хуваах |

---

## 6. Тестийн кейсийн жагсаалт (§53.6)

### `ComputeDay` — §17-оос

| # | Кейс | Хүлээгдэх үр дүн |
|---|---|---|
| 1 | Ердийн 8 цагийн өдөр (08:00–17:00, 60 мин завсарлага) | `worked=480 regular=480 overtime=0` |
| 2 | Илүү цагтай өдөр (08:00–19:00) | `regular=480 overtime=120` |
| 3 | Шөнө дундуур гарсан ээлж (20:00→08:00) | `work_date` = эхэлсэн өдөр, `night=480` (22:00–06:00) |
| 4 | Баярын өдөр ажилласан | `holiday_minutes` = бүх ажилласан, `status=holiday` |
| 5 | Амралтын өдөр ажилласан | `weekend_minutes` дүүрнэ |
| 6 | Хоцорсон (grace дотор / гадна) | grace дотор `late=0`, гадна бодит зөрүү |
| 7 | Эрт явсан | `early_leave_minutes` |
| 8 | Гарах punch дутуу | `status=partial`, флаг `missing_checkout`, `worked` = ээлжийн стандартаар |
| 9 | Давхардсан punch (< 5 сек) | Нэгийг нь авна, флаг `rapid_sequence` |
| 10 | Өдөр дундаа объект солисон | 2 `Segment`, нийт минут хадгалагдана |
| 11 | Чөлөөтэй өдөр | `status=leave`, `worked=0`, `absence_type_code` бөглөгдөнө |
| 12 | Вахтын замын өдөр | `status=business_trip` эсвэл тохиргооны дагуу, `travel_days` |
| 13 | Завсарлага гараар бүртгэсэн vs автомат хасалт | Гар бүртгэл давамгайлна, давхар хасахгүй |
| 14 | Хуваарьгүй өдөр | `pay_rule.daily_regular_minutes`-ээс илүүг overtime |
| 15 | 3 эх сурвалж зөрсөн | `has_conflict=true`, `conflict_detail` 3 мөртэй, `source_priority` = батлагдсан manual |
| 16 | 16 цагаас дээш тасралтгүй | Флаг `excessive_duration`, тооцоолол зогсохгүй |
| 17 | `occurred_at` > `received_at` + 5 мин зөрүү | Флаг `clock_skew` |
| 18 | Хоосон өдөр (event байхгүй, хуваарьтай) | `status=absent` |
| 19 | Хоосон өдөр (event байхгүй, амралтын өдөр) | `status=weekend` |

### Үе 1-ийн тест

| Түвшин | Кейс |
|---|---|
| Unit | `Role.Valid()`, `actor.canAccessSite()` — super/hr/site_manager/foreman/employee тус бүр |
| Unit | JSONB `Value()/Scan()` round-trip |
| Unit | `Pagination` — page/page_size/sort хил (0, сөрөг, хэт том) |
| Unit | Нууц үгийн hash/verify |
| Integration | login → me → refresh → logout → хуучин токеноор 401 |
| Integration | Эрхгүй роль 403 (`employee` → `/employees/save`) |
| Integration | `site_manager` нь өөрийн бус объектын ажилтныг харахгүй |
| Integration | AutoMigrate + seed 2 удаа ажиллахад алдаагүй (idempotent) |

---

## 7. Үе 1 — бие даан тестлэгдэх алхмууд (§53.7)

| # | Алхам | Дуусахад юу шалгагдана |
|---|---|---|
| 1.1 | Monorepo, `docker-compose` (postgres, redis, minio), `.env.example` | `docker compose up -d` → 3 сервис healthy |
| 1.2 | `pkg/conf` + `config.yml` + env override | `go run . -print-config` зөв утга харуулна |
| 1.3 | `core/zaplogger`, `core/util.ResponseWrapper` | Unit тест: JSON хэлбэр, алдааны код |
| 1.4 | `core/pgsqlgorm` (холболт, Tx, Pagination), `core/redism` | `/health`, `/ready` 200 |
| 1.5 | `core/api` — Fiber server, `Scan`, `Safe`, CORS, request_id | Буруу body → 400 + `valid_error` |
| 1.6 | `model` — Base, JSONB, enum, generic repo | Unit тест: JSONB round-trip |
| 1.7 | Үе 1-ийн entity-үүд + `AutoMigrate` | `\dt` → 9 хүснэгт, дахин ажиллуулахад алдаагүй |
| 1.8 | `core/auth` — ECDSA түлхүүр, JWT, opaque токен, RBAC middleware | Unit тест: sign→parse, хугацаа дууссан токен |
| 1.9 | `service` — `actor`, `currentActor`, `canAccessSite` | Unit тест: роль бүрийн хамрах хүрээ |
| 1.10 | `/auth/*` endpoint-ууд | Integration: login→me→refresh→logout |
| 1.11 | `seed` — админ, албан тушаал, жишээ объект/бригад | `-seed` → нэвтрэх боломжтой болно |
| 1.12 | `/org/*` — department, site, brigade CRUD + tree | Objект үүсгэж, модоор харна |
| 1.13 | `/employees/*` — employee, employment, assignment | Ажилтан үүсгэж, гэрээ өгнө |
| 1.14 | `web/` Nuxt 4 араг, `useApi`, `useAuth`, нэвтрэх дэлгэц | Хөтчөөс нэвтэрч, dashboard руу орно |
| 1.15 | Nginx + docker-compose бүрэн угсралт | `docker compose up` → бүх систем нэг дор |

**Үе 1 дуусахад:** ажилтан бүртгэж, нэвтэрч болно. Ирц бүртгэл БАЙХГҮЙ — тэр нь Үе 2.

---

## 8. Техникийн гол эрсдэлүүд

| # | Эрсдэл | Нөлөө | Бууруулах арга |
|---|---|---|---|
| 1 | **Дүрмийн хөдөлгүүр эмх замбараагүй болох** — өдөр тутмын онцгой тохиолдол код руу нэвчих | Тестлэх боломжгүй, цалин буруу | `ComputeDay` DB-д хандахгүй гэсэн хатуу хил. Онцгой тохиолдол бүр = шинэ тест + `pay_rule` талбар, шинэ `if` биш |
| 2 | **Recompute-ийн лавлагаа** — event ирэх бүрт дахин тооцоолол, ачаалал огцом өснө | Дараалал бөглөрнө | `TA_RECOMPUTE_LOCK:{emp}:{date}` дебаунс, idempotency key, багц boldoc |
| 3 | **Түгжигдсэн үе рүү өгөгдөл нэвчих** — хожуу ирсэн offline event | Цалин дахин бодогдож, маргаан | `attendance_event` INSERT дээр `timesheet_period.status` шалгах. Түгжигдсэн бол хүлээж авна (ledger!) гэхдээ `attendance_day` дахин бодохгүй, `timesheet_adjustment` санал болгоно |
| 4 | **Offline дараалал алдагдах** — PWA кэш цэвэрлэгдэх, утас солигдох | Ажилтны цаг алга болно | IndexedDB-д тогтвортой хадгалалт, 7 хоногийн синк анхааруулга, бригадирын табель нь нөөц эх сурвалж |
| 5 | **Цагийн бүсийн алдаа** — `work_date` ба `occurred_at` хольцолдох | Шөнийн ээлж буруу өдөрт | `work_date` = `date` төрөл (цагийн бүсгүй), бусад бүх timestamp UTC. Хөрвүүлэлт зөвхөн `util.Location()`-оор. Тест: 23:59 ба 00:01 |
| 6 | **Биометр төхөөрөмжийн цаг тэнэх** | Ирц буруу цагт | `clock_offset_seconds` бүртгэх, `device/time-sync` job, зөрүү > босго үед флаг |
| 7 | **Эх сурвалжийн зөрчил хэт олон** — 3 эх сурвалж өдөр бүр зөрөх | Батлагч ядарч, бүгдийг сохроор батална | `conflict_threshold_minutes` тохируулгатай, зөрчилтэйг эхэнд эрэмбэлэх, bulk approve нь флагтай мөрийг алгасах |
| 8 | **Мото-цагийн тоолуурын залилан** | Түлш, өртөг буруу | `meter_start` = өмнөх `meter_end` шалгалт, `meter_replacement` бүртгэл, `machine.current_meter` гараар засагдахгүй |
| 9 | **`attendance_event` хурдан өсөх** (~500k/жил) | Query удаашрах | `(employee_id, work_date)` индекс, `attendance_day` урьдчилсан тооцоо, 3-4 жилийн дараа партиш |
| 10 | **Fiber v3 + GORM хосолгох туршлага бага** — v3 нь `Ctx` интерфэйс, `Bind()` API өөр | Хөгжүүлэлт удаашрах | `core/api` дотор нимгэн бүрхүүл (`Scan`, `Safe`) — Fiber-ийн API өөрчлөгдөхөд нэг файл засна |
| 11 | **Excel Т-12 маягтын байрлал** — нягтлан бодогч бүр өөр загвартай | Дахин хийх шаардлага | Үе 1-д **нягтлангаас одоогийн Excel-ийг авах** (README "Дараагийн алхам"). Загварыг өгөгдлөөс салгах |
| 12 | **Хуулийн өөрчлөлт** — коэффициент, амралтын хоног шинэчлэгдэх | Өнгөрсөн тооцоо гуйвах | `pay_rule_set` хувилбартай + `effective_from/to`. Түгжигдсэн үе дахин бодогдохгүй (§51.15) |

---

## 9. Явц

**Үе 1 — дууссан.** §7-ийн 1.1–1.15 алхмууд хэрэгжсэн:

- Дэд бүтэц (compose, nginx, Dockerfile), `pkg/core` бүрэн, 10 entity + migration
- ECDSA JWT + opaque токен + refresh rotation, RBAC хоёр шатаар
- `/auth`, `/org`, `/employees`, `/admin` route-ууд, аудит бичилт
- Nuxt 4 админ апп: нэвтрэх, самбар, ажилтан, бүтэц, хэрэглэгч, аудит
- Unit тест: RBAC хамрах хүрээ, JSONB round-trip, sort ариутгал, цагийн бүсийн хил,
  схемийн хамгаалалт (`default:true`, `TableName()`)

Хэрэгжүүлэлтийн явцад илэрсэн, схемд шингэсэн хоёр алдаа:

| Илэрсэн зүйл | Нөлөө | Шийдэл |
|---|---|---|
| `TableName()` нь GORM-ийн NamingStrategy-г дардаг | `t_` угтвар үйлчлэхгүй, config-ийн тохиргоо утгагүй болно | Метод бүрийг устгасан + `TestEntitiesDoNotOverrideTableName` |
| GORM нь `default` таг бүхий багананд Go-гийн тэг утгыг INSERT-ээс хасдаг | `login_failed` нь `success=true` болж аудит худал болно; идэвхгүй хэрэглэгч идэвхтэй болно | `default:true` арилгасан + `TestNoBoolColumnHasTrueDefault` |

**Дараагийнх — Үе 2.** Дүрмийн хөдөлгүүр (§5-ын `ComputeDay` гэрээ),
`attendance_event` ledger, `recompute` job, бригадирын гар табель.
