# API зураглал

Бүх endpoint `/api/v1` доор. **POST-first** — жагсаалт, шүүлт, дэлгэрэнгүй бүгд POST.

Хариулт нэгдсэн хэлбэртэй:

```json
{ "code": 200, "status": "success", "message": "Амжилттай", "result": {}, "valid_error": null }
```

## Ролийн товчлол

| Товчлол | Роль |
|---|---|
| `A` | Нэвтэрсэн дурын хэрэглэгч |
| `SU` | `super` |
| `HR` | `hr` |
| `SM` | `site_manager` |
| `FM` | `foreman` |
| `MC` | `mechanic` |
| `SP` | `supply` (нярав) |
| `AC` | `accountant` |
| `EM` | `employee` |

`super` роль үргэлж зөвшөөрөгдөнө.

---

## `/auth` — нэвтрэлт

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/auth/login` | — | Нэвтрэх |
| POST | `/auth/refresh` | — | Токен сэргээх |
| POST | `/auth/logout` | `A` | Гарах |
| POST | `/auth/me` | `A` | Өөрийн профайл + эрх + харьяалагдах объект |
| POST | `/auth/change-password` | `A` | Нууц үг солих |

---

## `/employees` — ажилтан

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/employees/list` | `HR SM FM AC` | Хуудаслалттай жагсаалт |
| POST | `/employees/get` | `HR SM FM` | Дэлгэрэнгүй |
| POST | `/employees/save` | `HR` | Үүсгэх / засах |
| POST | `/employees/photo` | `HR` | Зураг (multipart) |
| POST | `/employees/terminate` | `HR` | Ажлаас гаргах |
| POST | `/employees/employment/list` | `HR` | Гэрээний түүх |
| POST | `/employees/employment/save` | `HR` | Гэрээ үүсгэх / засах |
| POST | `/employees/assignment/save` | `HR SM` | Түр томилолт объект руу |
| POST | `/employees/device/bind` | `HR SU` | Утас холбох |
| POST | `/employees/device/revoke` | `HR SU` | Утас салгах |
| POST | `/employees/import` | `HR` | Excel-ээс импорт |

**`/employees/list` request:**
```json
{
  "page": { "page": 1, "page_size": 20, "sort": "employee_no asc" },
  "search": "Бат",
  "site_id": "uuid",
  "brigade_id": "uuid",
  "department_id": "uuid",
  "position_code": "operator",
  "status": "active"
}
```

---

## `/org` — байгууллагын бүтэц

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/org/tree` | `A` | Алба/объект/бригадын мод |
| POST | `/org/departments/list` | `A` | |
| POST | `/org/departments/save` | `HR SU` | |
| POST | `/org/sites/list` | `A` | |
| POST | `/org/sites/get` | `A` | |
| POST | `/org/sites/save` | `HR SU` | |
| POST | `/org/sites/geofence` | `HR SU` | Geofence тохируулах |
| POST | `/org/brigades/list` | `A` | |
| POST | `/org/brigades/save` | `HR SM` | |
| POST | `/org/brigades/members` | `A` | Бригадын гишүүд |
| POST | `/org/positions/list` | `A` | Албан тушаалын жагсаалт |

---

## `/attendance` — ирц ⭐

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/attendance/my` | `A` | Өөрийн ирцийн түүх |
| POST | `/attendance/my/today` | `A` | Өнөөдрийн байдал |
| POST | `/attendance/list` | `FM SM HR AC` | Өдрийн ирцийн жагсаалт (`attendance_day`) |
| POST | `/attendance/day` | `FM SM HR` | Нэг өдрийн дэлгэрэнгүй + event-үүд |
| POST | `/attendance/events` | `FM SM HR` | Түүхий event-үүд (аудит) |
| POST | `/attendance/correct` | `FM SM HR` | Засварын event нэмэх ⭐ |
| POST | `/attendance/conflicts` | `FM SM HR` | Зөрчилтэй өдрүүд |
| POST | `/attendance/conflicts/resolve` | `SM HR` | Зөрчил шийдэх |
| POST | `/attendance/flags` | `SM HR` | Анхаарал татсан бүртгэл |
| POST | `/attendance/approve` | `FM SM HR` | Батлах (нэг эсвэл бөөнөөр) |
| POST | `/attendance/reject` | `SM HR` | Буцаах |
| POST | `/attendance/recompute` | `HR SU` | Дахин тооцоолол дуудах |
| POST | `/attendance/summary` | `FM SM HR AC` | Хугацааны хураангуй |

**`/attendance/correct` request:**
```json
{
  "employee_id": "uuid",
  "work_date": "2026-08-12",
  "events": [
    { "event_type": "check_in",  "occurred_at": "2026-08-12T08:00:00+08:00", "site_id": "uuid" },
    { "event_type": "check_out", "occurred_at": "2026-08-12T18:00:00+08:00", "site_id": "uuid" }
  ],
  "reason": "Төхөөрөмж эвдэрсэн, бригадирын бүртгэлээр"
}
```
> Хуучин event устгагдахгүй. `corrects_event_id`-тай шинэ event нэмэгдэж, `recompute` job дуудагдана.

**`/attendance/day` response:**
```json
{
  "day": { "worked_minutes": 630, "overtime_minutes": 120, "status": "present", "has_conflict": true },
  "sources": {
    "device": { "first_in": "…", "last_out": "…", "minutes": 570 },
    "mobile": { "first_in": "…", "last_out": "…", "minutes": 635 },
    "manual": { "first_in": "…", "last_out": "…", "minutes": 600, "approved": true }
  },
  "events": [ /* түүхий event-үүд, флагтай */ ],
  "segments": [ { "site_id": "uuid", "minutes": 380 }, { "site_id": "uuid2", "minutes": 250 } ],
  "approvals": [ /* батламжлалын түүх */ ]
}
```

---

## `/mobile` — талбайн PWA ⭐

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/mobile/bootstrap` | `A` | Offline кэш: бригадын ажилтан, объект, geofence, машин |
| POST | `/mobile/sync` | `A` | Event багц илгээх (idempotent) ⭐ |
| POST | `/mobile/check-in` | `A` | Онлайн үед шууд ирц |
| POST | `/mobile/check-out` | `A` | |
| POST | `/mobile/photo/presign` | `A` | Селфи upload-ын presigned URL |
| POST | `/mobile/status` | `A` | Синкийн байдал, серверийн цаг |

**`/mobile/sync`** — §11-д дэлгэрэнгүй. Хариу нь `accepted` / `duplicated` / `rejected` жагсаалт + `clock_skew_seconds`.

**`/mobile/bootstrap` response:**
```json
{
  "employee": { "id": "uuid", "name": "…", "brigade_id": "uuid" },
  "sites": [ { "id": "uuid", "name": "…", "lat": 47.9, "lng": 106.9, "radius_m": 500 } ],
  "brigade_members": [ /* бригадир бол */ ],
  "machines": [ /* оператор бол */ ],
  "work_types": [ … ],
  "server_time": "…",
  "cache_ttl_days": 7
}
```

---

## `/device` — биометр төхөөрөмж

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/device/push/:serial` | HMAC | Төхөөрөмжөөс push (JWT-гүй) ⭐ |
| POST | `/device/list` | `HR SU` | |
| POST | `/device/save` | `SU` | |
| POST | `/device/test` | `SU` | Холболт шалгах |
| POST | `/device/sync` | `HR SU` | Гар синк дуудах |
| POST | `/device/sync-log` | `HR SU` | Синкийн түүх |
| POST | `/device/users/push` | `HR SU` | Ажилтныг төхөөрөмж рүү бичих |
| POST | `/device/users/list` | `HR SU` | Төхөөрөмж дээрх PIN зураглал |
| POST | `/device/time-sync` | `SU` | Төхөөрөмжийн цаг тааруулах |

> `/device/push/:serial` нь rate limit, IP цагаан жагсаалт, HMAC гарын үсэгтэй. Давхардсан punch ирвэл 200 буцаана.

---

## `/timesheet` — табель ⭐

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/timesheet/daily/get` | `FM SM` | Бригадын өдрийн табель |
| POST | `/timesheet/daily/save` | `FM SM` | Өдрийн табель бөглөх ⭐ |
| POST | `/timesheet/daily/submit` | `FM` | Батлуулахаар илгээх |
| POST | `/timesheet/periods` | `HR AC` | Тайлант үеийн жагсаалт |
| POST | `/timesheet/period/open` | `HR` | Шинэ үе нээх |
| POST | `/timesheet/period/build` | `HR` | Табель угсрах (job) |
| POST | `/timesheet/period/lock` | `HR` | Түгжих ⭐ |
| POST | `/timesheet/period/unlock` | `SU` | Нээх (аудиттай, snapshot-той) |
| POST | `/timesheet/lines` | `HR AC` | Табелийн мөрүүд (Т-12 сүлжээ) |
| POST | `/timesheet/adjustment/save` | `HR` | Залруулга нэмэх |
| POST | `/timesheet/adjustment/list` | `HR AC` | |
| POST | `/timesheet/export` | `HR AC` | Т-12 Excel / PDF (job) |

**`/timesheet/daily/save` request:** §14-д дэлгэрэнгүй.

**`/timesheet/lines` response (Т-12 сүлжээ):**
```json
{
  "period": { "code": "2026-08", "status": "review", "days_in_month": 31 },
  "lines": [
    {
      "employee_no": "0142",
      "employee_name": "Батбаяр Д.",
      "position": "Экскаваторын оператор",
      "days": {
        "1": { "sym": "Я", "h": 10.5 },
        "2": { "sym": "Я", "h": 10.0 },
        "3": { "sym": "В", "h": 0 }
      },
      "worked_days": 26,
      "worked_hours": 268.5,
      "overtime_hours": 42.0,
      "night_hours": 18.0,
      "holiday_hours": 20.0,
      "leave_days": 0,
      "absent_days": 1
    }
  ]
}
```

---

## `/schedule` — ээлж ба хуваарь

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/schedule/templates/list` | `A` | Ээлжийн загварууд |
| POST | `/schedule/templates/save` | `HR SU` | |
| POST | `/schedule/patterns/list` | `A` | Эргэлтийн загварууд |
| POST | `/schedule/patterns/save` | `HR SU` | |
| POST | `/schedule/roster` | `A` | Хуваарь харах (сараар) |
| POST | `/schedule/roster/generate` | `HR SM` | Загвараас автомат үүсгэх |
| POST | `/schedule/roster/save` | `HR SM` | Гараар засах |
| POST | `/schedule/roster/bulk` | `HR SM` | Бригад бүхэлд нь оноох |
| POST | `/schedule/vahta/list` | `HR SM` | Вахтын мөчлөгүүд |
| POST | `/schedule/vahta/save` | `HR SM` | |
| POST | `/schedule/vahta/status` | `HR SM` | Төлөв өөрчлөх |

---

## `/absence` — чөлөө, амралт, томилолт

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/absence/types` | `A` | Төрлүүд |
| POST | `/absence/my` | `A` | Өөрийн хүсэлтүүд |
| POST | `/absence/my/balance` | `A` | Өөрийн амралтын үлдэгдэл |
| POST | `/absence/request` | `A` | Хүсэлт гаргах |
| POST | `/absence/cancel` | `A` | Цуцлах |
| POST | `/absence/list` | `FM SM HR` | Жагсаалт |
| POST | `/absence/approve` | `SM HR` | Батлах |
| POST | `/absence/reject` | `SM HR` | Татгалзах |
| POST | `/absence/balance/list` | `HR` | Бүх ажилтны үлдэгдэл |
| POST | `/absence/balance/recompute` | `HR` | Дахин тооцоолох |
| POST | `/absence/attachment/presign` | `A` | Магадлагаа upload |
| POST | `/absence/trip/list` | `HR SM` | Томилолт |
| POST | `/absence/trip/save` | `HR SM` | |
| POST | `/absence/trip/approve` | `HR` | |

---

## `/machines` — машин механизм

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/machines/list` | `A` | |
| POST | `/machines/get` | `A` | Паспорт + сүүлийн заалт |
| POST | `/machines/save` | `MC SU` | |
| POST | `/machines/categories` | `A` | Ангилал |
| POST | `/machines/assign` | `MC SM` | Объект руу байршуулах |
| POST | `/machines/status` | `MC` | Төлөв өөрчлөх |
| POST | `/machines/meter/replace` | `MC SU` | Тоолуур солих |
| POST | `/machines/documents/presign` | `MC` | Гэрчилгээ upload |
| POST | `/machines/expiring` | `MC HR` | Даатгал/оношилгоо дуусах |

---

## `/machine-logs` — мото-цагийн бүртгэл ⭐

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/machine-logs/my` | `A` | Операторын өөрийн ээлжүүд |
| POST | `/machine-logs/save` | `A` | Ээлжийн хуудас бөглөх ⭐ |
| POST | `/machine-logs/submit` | `A` | Илгээх |
| POST | `/machine-logs/list` | `MC SM HR AC` | Жагсаалт |
| POST | `/machine-logs/get` | `MC SM` | Дэлгэрэнгүй |
| POST | `/machine-logs/approve` | `MC SM` | Батлах |
| POST | `/machine-logs/reject` | `MC SM` | Буцаах |
| POST | `/machine-logs/anomalies` | `MC SM` | Тоолуурын хазайлт |
| POST | `/machine-logs/summary` | `MC SM AC` | Хугацааны хураангуй |

**`/machine-logs/save` request:**
```json
{
  "machine_id": "uuid",
  "work_date": "2026-08-12",
  "shift_no": 1,
  "operator_employee_id": "uuid",
  "site_id": "uuid",
  "start_time": "2026-08-12T08:00:00+08:00",
  "end_time": "2026-08-12T18:00:00+08:00",
  "meter_start": 8410.0,
  "meter_end": 8420.5,
  "idle_hours": 1.2,
  "downtime_hours": 0.5,
  "downtime_reason": "breakdown",
  "work_type_code": "excavation",
  "volume": 320,
  "volume_unit": "m3",
  "notes": ""
}
```

**Алдааны хариу (тоолуурын шалгалт):**
```json
{
  "code": 400,
  "status": "error",
  "message": "Тоолуурын заалт буруу байна",
  "valid_error": [
    { "field": "meter_start", "tag": "meter_gap", "param": "өмнөх ээлжийн эцсийн заалт 8412.0" }
  ]
}
```

---

## `/fuel` — түлш

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/fuel/issue/list` | `SP MC AC` | Олголтын жагсаалт |
| POST | `/fuel/issue/save` | `SP` | Түлш олгох |
| POST | `/fuel/norms/list` | `MC AC` | Нормууд |
| POST | `/fuel/norms/save` | `MC SU` | |
| POST | `/fuel/variance` | `MC AC SM` | Нормын хэтрэлт ⭐ |
| POST | `/fuel/tank/balance` | `SP SM` | Савны үлдэгдэл |
| POST | `/fuel/tank/save` | `SP` | Орлого / тооллого |

**`/fuel/variance` response:**
```json
{
  "period": { "from": "2026-08-01", "to": "2026-08-31" },
  "items": [
    {
      "machine_code": "EX-014",
      "machine_name": "Komatsu PC200-8",
      "worked_hours": 268.5,
      "norm_liters": 4967.3,
      "issued_liters": 5420.0,
      "variance_liters": 452.7,
      "variance_pct": 9.1,
      "status": "warning"
    }
  ]
}
```

---

## `/maintenance` — ТО, засвар

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/maintenance/plans/list` | `MC` | ТО-ийн хуваарь |
| POST | `/maintenance/plans/save` | `MC` | |
| POST | `/maintenance/due` | `MC` | Хугацаа ойртсон ⭐ |
| POST | `/maintenance/orders/list` | `MC AC` | Засварын ажлууд |
| POST | `/maintenance/orders/save` | `MC` | |
| POST | `/maintenance/orders/complete` | `MC` | Дуусгах |
| POST | `/maintenance/parts/save` | `MC` | Сэлбэг нэмэх |
| POST | `/maintenance/downtime` | `MC SM` | Зогсолтын тайлан |

---

## `/reports` — тайлан

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/reports/attendance-summary` | `FM SM HR AC` | Ирцийн хураангуй |
| POST | `/reports/overtime` | `HR AC` | Илүү цаг |
| POST | `/reports/late-absent` | `SM HR` | Хоцролт, тасалдал |
| POST | `/reports/leave-balance` | `HR` | Амралтын үлдэгдэл |
| POST | `/reports/site-labor` | `SM AC` | Объектын хүн-цаг |
| POST | `/reports/site-cost` | `SM AC SU` | Объектын өртөг ⭐ |
| POST | `/reports/machine-utilization` | `MC AC` | KТГ, KИ, KСМ ⭐ |
| POST | `/reports/machine-hours` | `MC AC` | Мото-цагийн тайлан |
| POST | `/reports/fuel` | `MC SP AC` | Түлшний зарцуулалт |
| POST | `/reports/vahta` | `HR SM` | Вахтын мөчлөг |
| POST | `/reports/export` | `HR AC SM` | Экспорт үүсгэх (job) |
| POST | `/reports/export/status` | `A` | Экспортын байдал |
| POST | `/reports/export/download` | `A` | Presigned URL |

**Тайлангийн стандарт шүүлтүүр:**
```json
{
  "from_date": "2026-08-01",
  "to_date": "2026-08-31",
  "site_ids": ["uuid"],
  "brigade_ids": [],
  "department_ids": [],
  "employee_ids": [],
  "group_by": "site",
  "format": "json"
}
```

---

## `/dashboard` — хяналтын самбар

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/dashboard/overview` | `SM HR SU AC` | Удирдлагын самбар (кэштэй) |
| POST | `/dashboard/site` | `FM SM` | Объектын самбар |
| POST | `/dashboard/my` | `A` | Ажилтны самбар |
| POST | `/dashboard/alerts` | `SM HR MC` | Анхаарал шаардсан бүх зүйл |

**`/dashboard/overview` response:**
```json
{
  "date": "2026-08-12",
  "headcount": { "total": 287, "present": 241, "absent": 12, "leave": 18, "no_record": 16 },
  "sites": [
    { "id": "uuid", "name": "Дархан–Сэлэнгэ 42км", "present": 46, "expected": 52, "machines_active": 11 }
  ],
  "machines": { "total": 68, "active": 51, "maintenance": 6, "idle": 11 },
  "alerts": {
    "conflicts": 4,
    "flagged_events": 7,
    "pending_approvals": 23,
    "unsynced_mobile": 2,
    "offline_devices": 1,
    "maintenance_due": 3,
    "fuel_variance": 2
  },
  "cached_at": "2026-08-12T09:30:00Z"
}
```

---

## `/admin` — тохиргоо

| Method | Path | Роль | Тайлбар |
|---|---|---|---|
| POST | `/admin/pay-rules/list` | `HR SU` | Дүрмийн багцууд |
| POST | `/admin/pay-rules/save` | `SU` | Шинэ хувилбар үүсгэх ⭐ |
| POST | `/admin/holidays/list` | `A` | Баярын хуанли |
| POST | `/admin/holidays/save` | `HR SU` | |
| POST | `/admin/holidays/import` | `HR SU` | Жилийн хуанли оруулах |
| POST | `/admin/users/list` | `SU` | Хэрэглэгчид |
| POST | `/admin/users/save` | `SU` | |
| POST | `/admin/users/reset-password` | `SU` | |
| POST | `/admin/symbols/list` | `HR` | Т-12 тэмдэглэгээ |
| POST | `/admin/symbols/save` | `SU` | |
| POST | `/admin/work-types/list` | `A` | Ажлын төрөл |
| POST | `/admin/work-types/save` | `SU` | |
| POST | `/admin/audit/list` | `SU HR` | Аудитын лог |
| POST | `/admin/jobs/list` | `SU` | Дараалал дахь ажлууд |
| POST | `/admin/jobs/retry` | `SU` | Амжилтгүй job дахин |
| POST | `/admin/settings` | `SU` | Ерөнхий тохиргоо |

---

## `/notifications`

| Method | Path | Роль |
|---|---|---|
| POST | `/notifications/list` | `A` |
| POST | `/notifications/read` | `A` |
| POST | `/notifications/read-all` | `A` |
| POST | `/notifications/unread-count` | `A` |
| POST | `/notifications/settings` | `A` |

---

## Систем

| Method | Path | Роль |
|---|---|---|
| GET | `/health` | — |
| GET | `/ready` | — |
| GET | `/metrics` | дотоод сүлжээ |

---

## Handler зохион байгуулалт

`pkg/handler/routes.go` дотор бүлэг тус бүр өөрийн handler-тай:

```go
func RegisterAll(s *api.Server) {
    new(AuthHandler).Register(s)
    new(EmployeeHandler).Register(s)
    new(OrgHandler).Register(s)
    new(AttendanceHandler).Register(s)
    new(MobileHandler).Register(s)
    new(DeviceHandler).Register(s)
    new(TimesheetHandler).Register(s)
    new(ScheduleHandler).Register(s)
    new(AbsenceHandler).Register(s)
    new(MachineHandler).Register(s)
    new(MachineLogHandler).Register(s)
    new(FuelHandler).Register(s)
    new(MaintenanceHandler).Register(s)
    new(ReportHandler).Register(s)
    new(DashboardHandler).Register(s)
    new(AdminHandler).Register(s)
    new(NotificationHandler).Register(s)
}
```

Service файлууд `pkg/service/` дор ижил нэрээр: `attendance_service.go`, `mobile_service.go`, `machine_log_service.go` гэх мэт.

---

## Эрхийн хамрах хүрээ

Роль шалгах нь **эхний шат** — хоёрдугаар шат нь өгөгдлийн хамрах хүрээ:

```go
// service дотор бүх жагсаалтын query-д
if !actor.isSuper() && actor.Role != model.RoleHR {
    fields = append(fields, "site_id IN (?)")
    values = append(values, actor.siteScope())
}
```

`employee` роль нь **зөвхөн өөрийн** `employee_id`-тай мөрүүдийг харна — `/attendance/my`, `/absence/my` төрлийн endpoint ашиглана.
