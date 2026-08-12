# Өгөгдлийн модель

PostgreSQL 16+ · GORM · UUID primary key · хүснэгтийн угтвар `t_`

Бүх entity `model.Base`-ээс өвлөнө: `id` (uuid, `gen_random_uuid()`), `created_at`, `updated_at`, `deleted_at`.

Reference хүснэгтүүд (`absence_type`, `work_type` г.м) `model.BaseSlug`-аас өвлөнө: `code` (varchar primaryKey), `created_at`, `updated_at`.

---

## 1. Байгууллага ба хүн

### `organization` — компани
| Талбар | Төрөл | Тайлбар |
|---|---|---|
| `name` | varchar(200) | Компанийн нэр |
| `register_no` | varchar(20) | Улсын бүртгэлийн дугаар |
| `code` | varchar(64) uniq | |
| `timezone` | varchar(64) | Анхдагч `Asia/Ulaanbaatar` |
| `settings` | jsonb | Ерөнхий тохиргоо |
| `status` | varchar(20) | `enabled` / `disabled` |

### `department` — алба, хэлтэс
`organization_id` · `parent_id` (өөрөө өөртөө, мод) · `name` · `code` · `head_employee_id` · `status`

### `site` — объект / төсөл ⭐
| Талбар | Төрөл | Тайлбар |
|---|---|---|
| `organization_id` | uuid | |
| `code` | varchar(64) uniq | "DS-42" |
| `name` | varchar(200) | "Дархан–Сэлэнгэ 42 км" |
| `contract_no` | varchar(64) | Гэрээний дугаар |
| `site_type` | varchar(30) | `road` / `bridge` / `plant` / `base` / `office` |
| `lat`, `lng` | numeric(10,7) | Төв цэг |
| `geofence_type` | varchar(20) | `circle` / `polygon` / `corridor` |
| `geofence_radius_m` | int | circle үед |
| `geofence_polygon` | jsonb | [[lat,lng], …] |
| `corridor_width_m` | int | corridor үед (шугаман зам) |
| `start_date`, `end_date` | date | |
| `manager_employee_id` | uuid | Объектын дарга |
| `status` | varchar(20) | `planning` / `active` / `suspended` / `completed` |

### `brigade` — бригад / звено
`site_id` · `name` · `code` · `foreman_employee_id` · `brigade_type` (`asphalt`/`earthwork`/`bridge`/`transport`/`repair`) · `status`

### `employee` — ажилтан
| Талбар | Төрөл | Тайлбар |
|---|---|---|
| `employee_no` | varchar(32) uniq | Ажилтны дугаар |
| `last_name`, `first_name` | varchar(100) | |
| `register_no` | varchar(20) uniq | Регистрийн дугаар |
| `birth_date` | date | |
| `gender` | varchar(10) | `male` / `female` |
| `phone`, `email` | varchar | |
| `address` | jsonb | |
| `emergency_contact` | jsonb | Нэр, хамаарал, утас |
| `photo_key` | varchar(255) | MinIO түлхүүр |
| `blood_type` | varchar(5) | Талбайн ажилд ач холбогдолтой |
| `status` | varchar(20) | `active` / `on_leave` / `terminated` |

### `employment` — хөдөлмөрийн гэрээ ⭐ (түүх хадгална)
| Талбар | Төрөл | Тайлбар |
|---|---|---|
| `employee_id` | uuid | |
| `contract_no` | varchar(64) | |
| `contract_type` | varchar(20) | `permanent`/`fixed_term`/`seasonal`/`contractor` |
| `position_code` | varchar(64) | → `position` |
| `department_id`, `site_id`, `brigade_id` | uuid | |
| `start_date`, `end_date` | date | `end_date` null = идэвхтэй |
| `pay_type` | varchar(20) | `hourly`/`daily`/`monthly`/`piece_rate` |
| `base_rate` | numeric(18,2) | |
| `shift_template_code` | varchar(64) | Анхдагч ээлж |
| `pay_rule_set_id` | uuid | Цаг тооцох дүрмийн багц |
| `vahta_pattern` | varchar(20) | `14/14` г.м, null = вахтгүй |
| `termination_reason` | varchar(200) | |

> **Дүрэм:** цаг тооцоолохдоо `work_date`-д хүчинтэй байсан `employment`-ийг ашиглана.
> `WHERE start_date <= :date AND (end_date IS NULL OR end_date >= :date)`

### `position` — албан тушаал (BaseSlug)
`code` · `name` · `category` (`worker`/`operator`/`driver`/`engineer`/`admin`) · `is_operator` · `default_pay_rule_set_id`

### `employee_assignment` — түр томилолт объект руу
`employee_id` · `site_id` · `brigade_id` · `from_date` · `to_date` · `reason`

Ажилтан үндсэн бригадаасаа өөр объект дээр түр ажиллах үед.

### `user` — системийн хэрэглэгч
`username` uniq · `password_hash` · `role` · `employee_id` (nullable) · `is_active` · `last_login_at` · `must_change_password`

### `employee_device_binding` — ажилтан ↔ гар утас
`employee_id` · `device_uuid` uniq · `device_model` · `os_version` · `app_version` · `bound_at` · `bound_by` · `is_active` · `revoked_at`

> Нэг ажилтан = нэг идэвхтэй утас. Солиход админ баталгаажуулна.

---

## 2. Цаг бүртгэл

### `attendance_event` — түүхий бүртгэл ⭐⭐ (INSERT only)
| Талбар | Төрөл | Тайлбар |
|---|---|---|
| `employee_id` | uuid | index |
| `site_id` | uuid | Аль объект дээр |
| `event_type` | varchar(20) | `check_in`/`check_out`/`break_start`/`break_end`/`site_change`/`correction`/`absence` |
| `source` | varchar(20) | `device`/`mobile`/`manual`/`import` |
| `occurred_at` | timestamptz | Бодит болсон цаг (UTC) |
| `received_at` | timestamptz | Сервер хүлээж авсан цаг |
| `work_date` | date | Харьяалагдах ажлын өдөр (локал) |
| `device_sn` | varchar(64) | Биометр төхөөрөмжийн сериал |
| `device_pin` | varchar(32) | Төхөөрөмж дээрх PIN |
| `mobile_device_uuid` | varchar(64) | Утасны ID |
| `client_event_id` | varchar(64) | Мобайл idempotency |
| `corrects_event_id` | uuid | Засварласан event |
| `reason` | varchar(500) | Засварын шалтгаан |
| `flags` | jsonb | `["geofence_warning","clock_skew"]` |
| `meta` | jsonb | GPS, зураг, батарей г.м |
| `created_by` | uuid | Хэн бүртгэсэн |

**Индекс:**
```sql
CREATE INDEX ix_event_emp_date  ON t_attendance_event (employee_id, work_date);
CREATE INDEX ix_event_emp_time  ON t_attendance_event (employee_id, occurred_at);
CREATE INDEX ix_event_site_date ON t_attendance_event (site_id, work_date);

-- Idempotency: биометр
CREATE UNIQUE INDEX uq_device_punch ON t_attendance_event (device_sn, device_pin, occurred_at)
  WHERE source = 'device' AND deleted_at IS NULL;

-- Idempotency: мобайл
CREATE UNIQUE INDEX uq_mobile_event ON t_attendance_event (mobile_device_uuid, client_event_id)
  WHERE source = 'mobile' AND deleted_at IS NULL;
```

### `attendance_day` — тооцоологдсон өдөр ⭐⭐ (дахин бодогддог)
| Талбар | Төрөл | Тайлбар |
|---|---|---|
| `employee_id` | uuid | |
| `work_date` | date | |
| `site_id` | uuid | Гол объект |
| `shift_template_code` | varchar(64) | Хэрэглэсэн ээлж |
| `first_in`, `last_out` | timestamptz | |
| `worked_minutes` | int | Нийт (завсарлага хассан) |
| `regular_minutes` | int | Ердийн |
| `overtime_minutes` | int | Илүү цаг |
| `night_minutes` | int | Шөнийн (22:00–06:00) |
| `holiday_minutes` | int | Баярын өдрийн |
| `weekend_minutes` | int | Амралтын өдрийн |
| `break_minutes` | int | Завсарлага |
| `late_minutes` | int | Хоцролт |
| `early_leave_minutes` | int | Эрт явалт |
| `status` | varchar(20) | §9-ийн жагсаалт |
| `absence_type_code` | varchar(64) | Чөлөө бол төрөл |
| `source_priority` | varchar(20) | Аль эх сурвалж сонгогдсон |
| `has_conflict` | bool | Эх сурвалж зөрсөн |
| `conflict_detail` | jsonb | Эх сурвалж тус бүрийн утга |
| `flags` | jsonb | Анхаарал татсан тэмдэглэгээ |
| `approval_status` | varchar(20) | `pending`/`foreman_ok`/`manager_ok`/`hr_ok` |
| `is_locked` | bool | Тайлант үе хаагдсан |
| `rule_version` | int | Ямар дүрмээр бодсон |
| `computed_at` | timestamptz | |

```sql
CREATE UNIQUE INDEX uq_day        ON t_attendance_day (employee_id, work_date);
CREATE INDEX ix_day_site_date     ON t_attendance_day (site_id, work_date);
CREATE INDEX ix_day_conflict      ON t_attendance_day (work_date) WHERE has_conflict = true;
CREATE INDEX ix_day_pending       ON t_attendance_day (site_id, work_date) WHERE approval_status = 'pending';
```

### `attendance_day_segment` — өдрийн задаргаа
Ажилтан өдөр дундаа объект солиход нэг өдөр хэд хуваагдана.

`attendance_day_id` · `site_id` · `from_time` · `to_time` · `minutes` · `work_type_code`

Объектын өртөг тооцоход энэ хүснэгт ашиглагдана.

### `shift_template` — ээлжийн загвар (BaseSlug)
`code` · `name` · `start_time` (time) · `end_time` · `break_minutes` · `crosses_midnight` · `grace_in_minutes` · `grace_out_minutes` · `min_hours_for_full_day` · `auto_deduct_break` · `is_night_shift`

### `shift_pattern` — эргэлтийн загвар (BaseSlug)
`code` · `name` · `cycle_days` · `days` (jsonb: `[{offset, shift_template_code}]`) · `pattern_type` (`weekly`/`rotation`/`vahta`)

### `roster` — бодит хуваарь
`employee_id` · `work_date` · `shift_template_code` · `site_id` · `pattern_code` · `is_manual` · `created_by`

```sql
CREATE UNIQUE INDEX uq_roster ON t_roster (employee_id, work_date);
```

### `vahta_cycle` — вахтын мөчлөг
`employee_id` · `site_id` · `pattern` · `departure_date` · `arrival_at_site` · `return_date` · `arrival_home` · `travel_days` · `status` (`planned`/`travelling`/`on_site`/`returning`/`at_home`/`completed`)

### `holiday` — баяр ёслол
`date` uniq · `name` · `type` (`public`/`company`/`substitute`/`shortened`) · `is_working_day` · `reduced_minutes` · `multiplier_override` · `year`

### `pay_rule_set` — дүрмийн багц ⭐ (хувилбартай)
| Талбар | Төрөл | Тайлбар |
|---|---|---|
| `code` | varchar(64) | `DEFAULT`, `VAHTA`, `OFFICE` |
| `name` | varchar(200) | |
| `version` | int | |
| `effective_from`, `effective_to` | date | |
| `daily_regular_minutes` | int | 480 |
| `weekly_regular_minutes` | int | 2400 |
| `overtime_multiplier` | numeric(4,2) | 1.50 |
| `weekend_multiplier` | numeric(4,2) | 2.00 |
| `holiday_multiplier` | numeric(4,2) | 2.00 |
| `night_multiplier` | numeric(4,2) | |
| `night_start`, `night_end` | time | 22:00 / 06:00 |
| `overtime_monthly_cap` | int | Минутаар |
| `weekly_rest_minutes` | int | 2880 (48 ц) |
| `auto_break_minutes` | int | |
| `min_shift_gap_minutes` | int | Ээлж хоорондын завсар |
| `source_priority` | jsonb | `["manual_approved","device","mobile","manual_draft"]` |
| `geofence_tolerance_m` | int | |
| `conflict_threshold_minutes` | int | 60 |
| `shift_date_rule` | varchar(20) | `shift_start` / `majority` |
| `is_active` | bool | |

> Дүрэм өөрчлөгдвөл **шинэ мөр** үүсгэнэ. Хуучныг устгахгүй — өнгөрсөн тооцоо хэвээр үлдэнэ.

### `absence_type` — чөлөөний төрөл (BaseSlug)
`code` · `name` · `is_paid` · `pay_multiplier` · `annual_days` · `requires_attachment` · `notice_days` · `approval_chain` (jsonb: `["site_manager","hr"]`) · `timesheet_symbol` · `color`

### `absence_request` — чөлөөний хүсэлт
`employee_id` · `absence_type_code` · `from_date` · `to_date` · `days` · `reason` · `attachment_key` · `status` (`draft`/`submitted`/`manager_approved`/`hr_approved`/`rejected`/`cancelled`) · `submitted_at` · `substitute_employee_id`

### `leave_balance` — амралтын үлдэгдэл
`employee_id` · `absence_type_code` · `year` · `entitled_days` · `used_days` · `carried_over_days` · `remaining_days` · `computed_at`

> Үлдэгдлийг бодит `absence_request`-ээс **дахин тооцоолж** гаргана — тусдаа тоолуур байлгахгүй.

### `business_trip` — томилолт
`employee_id` · `from_date` · `to_date` · `destination` · `purpose` · `per_diem_amount` · `transport_cost` · `status` · `order_no`

### `approval` — батламжлалын түүх
`resource_type` (`attendance_day`/`timesheet_period`/`absence_request`/`machine_shift_log`) · `resource_id` · `stage` (`foreman`/`site_manager`/`hr`) · `action` (`approved`/`rejected`/`returned`) · `actor_user_id` · `comment` · `created_at`

### `timesheet_period` — тайлант үе ⭐
`code` (`2026-08`) uniq · `start_date` · `end_date` · `status` (`open`/`review`/`locked`/`exported`) · `locked_at` · `locked_by` · `exported_at` · `reopened_count`

### `timesheet_line` — табелийн мөр
`period_code` · `employee_id` · `site_id` · `days` (jsonb: `{"1":{"sym":"Я","h":10.5}, …}`) · `worked_days` · `worked_minutes` · `overtime_minutes` · `night_minutes` · `holiday_minutes` · `weekend_minutes` · `leave_days` · `sick_days` · `absent_days` · `trip_days` · `computed_at`

### `timesheet_adjustment` — залруулга ⭐
`period_code` (оруулж буй үе) · `adjusts_period` (залруулж буй үе) · `employee_id` · `adjusts_date` · `minutes_delta` · `category` (`regular`/`overtime`/`night`/`holiday`) · `reason` · `created_by` · `approved_by`

### `timesheet_symbol` — тэмдэглэгээний зураглал (BaseSlug)
`code` (attendance status) · `symbol` (`Я`, `В`, `О`, `Б`, `К`, `Н`, `РП`, `НН`) · `name` · `count_as_worked`

### `timesheet_snapshot` — түгжээ нээхийн өмнөх хуулбар
`period_code` · `snapshot_at` · `reason` · `created_by` · `data` (jsonb — бүх мөр)

---

## 3. Төхөөрөмж

### `device` — биометр төхөөрөмж
`serial_no` uniq · `name` · `vendor` (`zkteco`/`hikvision`/`anviz`) · `model` · `ip_address` · `port` · `secret` · `site_id` · `location_note` · `mode` (`push`/`pull`) · `last_seen_at` · `last_sync_at` · `clock_offset_seconds` · `status` (`online`/`offline`/`disabled`) · `user_count`

### `device_employee_pin` — ажилтан ↔ PIN
`device_id` · `employee_id` · `pin` · `synced_at` · `is_active`

```sql
CREATE UNIQUE INDEX uq_device_pin ON t_device_employee_pin (device_id, pin);
```

### `device_sync_log` — синкийн түүх
`device_id` · `started_at` · `finished_at` · `mode` · `fetched_count` · `inserted_count` · `duplicate_count` · `error_count` · `last_punch_at` · `status` · `error_message`

### `mobile_device` — бүртгэгдсэн утас
`device_uuid` uniq · `employee_id` · `model` · `os` · `app_version` · `push_token` · `last_sync_at` · `pending_count` · `is_active`

---

## 4. Машин механизм

### `machine_category` — ангилал (BaseSlug)
`code` (`excavator`/`bulldozer`/`grader`/`roller`/`loader`/`truck`/`asphalt_paver`/`bitumen_sprayer`/`crane`/`generator`) · `name` · `meter_type` (`hours`/`km`/`both`) · `default_fuel_norm` · `icon`

### `machine` — машины паспорт ⭐
| Талбар | Төрөл | Тайлбар |
|---|---|---|
| `code` | varchar(32) uniq | "EX-014" |
| `name` | varchar(200) | "Komatsu PC200-8" |
| `category_code` | varchar(64) | |
| `reg_number` | varchar(20) | Улсын дугаар |
| `vin` | varchar(50) | |
| `year` | int | |
| `owner_type` | varchar(20) | `own`/`leased`/`subcontractor` |
| `owner_name` | varchar(200) | Түрээслэгч бол |
| `acquisition_date` | date | |
| `book_value` | numeric(18,2) | |
| `meter_type` | varchar(10) | `hours`/`km`/`both` |
| `current_meter` | numeric(12,2) | Мото-цаг (тооцоологддог) |
| `current_odometer` | numeric(12,2) | Км |
| `site_id` | uuid | Одоо байгаа объект |
| `responsible_employee_id` | uuid | Хариуцагч |
| `hourly_cost` | numeric(18,2) | 1 мото-цагийн өртөг |
| `fuel_norm_per_hour` | numeric(8,2) | Тухайн машины норм |
| `insurance_expires_at` | date | |
| `inspection_expires_at` | date | Оношилгоо |
| `status` | varchar(20) | `active`/`maintenance`/`repair`/`idle`/`written_off` |

### `machine_shift_log` — мото-цагийн ээлжийн бүртгэл ⭐⭐
| Талбар | Төрөл | Тайлбар |
|---|---|---|
| `machine_id` | uuid | |
| `operator_employee_id` | uuid | |
| `site_id` | uuid | |
| `work_date` | date | |
| `shift_no` | int | 1 / 2 |
| `start_time`, `end_time` | timestamptz | |
| `meter_start`, `meter_end` | numeric(12,2) | Мото-цаг |
| `odometer_start`, `odometer_end` | numeric(12,2) | Тээврийн машин |
| `worked_hours` | numeric(8,2) | `meter_end - meter_start` |
| `idle_hours` | numeric(8,2) | Хоосон эргэлт |
| `downtime_hours` | numeric(8,2) | Зогсолт |
| `downtime_reason` | varchar(30) | `breakdown`/`maintenance`/`weather`/`no_work`/`no_fuel`/`no_operator`/`waiting_material` |
| `work_type_code` | varchar(64) | Ажлын төрөл |
| `volume` | numeric(12,2) | Гүйцэтгэл (м³, тн) |
| `volume_unit` | varchar(10) | |
| `trip_count` | int | Тээврийн рейс |
| `fuel_issued_l` | numeric(10,2) | |
| `flags` | jsonb | `meter_gap`, `meter_anomaly` |
| `status` | varchar(20) | `draft`/`submitted`/`approved`/`locked` |
| `approved_by` | uuid | |
| `notes` | varchar(500) | |

```sql
CREATE UNIQUE INDEX uq_shiftlog   ON t_machine_shift_log (machine_id, work_date, shift_no);
CREATE INDEX ix_shiftlog_site     ON t_machine_shift_log (site_id, work_date);
CREATE INDEX ix_shiftlog_operator ON t_machine_shift_log (operator_employee_id, work_date);
```

**Шалгалт:** `meter_end >= meter_start` · `meter_end - meter_start <= 24` · `meter_start` = өмнөх ээлжийн `meter_end` (зөрвөл `meter_gap`)

### `machine_assignment` — төлөвлөгөөт байршуулалт
`machine_id` · `site_id` · `from_date` · `to_date` · `default_operator_employee_id` · `note`

> Бодит ажлыг `machine_shift_log` тодорхойлно. Энэ нь зөвхөн төлөвлөлт.

### `meter_replacement` — тоолуур солих
`machine_id` · `replaced_at` · `old_meter` · `new_meter` · `reason` · `document_no` · `created_by`

### `work_type` — ажлын төрөл (BaseSlug)
`code` (`excavation`/`grading`/`filling`/`compaction`/`paving`/`transport`/`bitumen`/`concrete`) · `name` · `unit` (`m3`/`m2`/`ton`/`km`) · `applicable_categories` (jsonb)

---

## 5. Түлш

### `fuel_issue` — түлш олголт
`machine_id` · `issued_at` · `site_id` · `liters` · `fuel_type` (`diesel`/`gasoline`) · `source` (`site_tank`/`fuel_truck`/`gas_station`/`supplier`) · `issued_by` · `received_by` (оператор) · `meter_at_issue` · `price_per_liter` · `total_amount` · `document_no` · `attachment_key`

### `fuel_norm` — зарцуулалтын норм
`machine_category_code` · `machine_id` (nullable — тодорхой машинд) · `work_type_code` · `liters_per_hour` · `season_coefficient` (jsonb: `{"winter":1.15,"summer":1.0}`) · `effective_from` · `effective_to`

### `fuel_tank_balance` — объект дээрх сав
`site_id` · `date` · `fuel_type` · `opening_balance` · `received` · `issued` · `closing_balance` · `measured_balance` · `variance`

---

## 6. Засвар үйлчилгээ

### `maintenance_plan` — ТО-ийн хуваарь
`machine_id` · `type` (`TO-1`/`TO-2`/`TO-3`/`seasonal`) · `interval_hours` · `interval_days` · `last_done_meter` · `last_done_date` · `next_due_meter` · `next_due_date` · `warn_before_hours` · `is_active`

### `maintenance_order` — засварын ажил
`machine_id` · `type` (`scheduled`/`breakdown`/`inspection`) · `reported_at` · `started_at` · `finished_at` · `meter_at_service` · `performed_by` (`internal`/`external`) · `vendor_name` · `description` · `labor_hours` · `labor_cost` · `parts_cost` · `total_cost` · `downtime_hours` · `status` (`open`/`in_progress`/`completed`/`cancelled`) · `document_key`

### `maintenance_part` — сэлбэг
`maintenance_order_id` · `part_name` · `part_no` · `quantity` · `unit_price` · `total_price` · `supplier`

---

## 7. Өртөг ба тайлан

### `site_cost_daily` — объектын өдрийн өртөг ⭐ (тооцоологддог)
`site_id` · `work_date` · `labor_hours` · `labor_cost` · `headcount` · `machine_hours` · `machine_cost` · `machine_count` · `fuel_liters` · `fuel_cost` · `total_cost` · `computed_at`

```sql
CREATE UNIQUE INDEX uq_site_cost ON t_site_cost_daily (site_id, work_date);
```

### `report_export` — экспортын түүх
`report_type` · `params` (jsonb) · `format` (`xlsx`/`pdf`/`csv`) · `file_key` · `file_size` · `row_count` · `requested_by` · `status` · `job_id` · `expires_at`

---

## 8. Систем

### `audit_log`
`actor_user_id` · `actor_role` · `action` · `resource` · `resource_id` · `success` · `meta` (jsonb: before/after) · `ip_address` · `user_agent`

### `notification`
`user_id` · `employee_id` · `type` · `title` · `body` · `resource_type` · `resource_id` · `channels` (jsonb) · `read_at` · `sent_at` · `priority`

### `job` — дараалал дахь ажил
`queue` · `idempotency_key` uniq · `payload` (jsonb) · `status` (`pending`/`running`/`completed`/`failed`/`deadletter`) · `attempts` · `max_attempts` · `related_id` · `result` (jsonb) · `error` · `started_at` · `finished_at` · `available_at`

### `attachment` — файл
`resource_type` · `resource_id` · `file_key` · `file_name` · `mime_type` · `size` · `uploaded_by`

---

## Харилцааны зураглал

```text
organization
 ├── department ──┐
 ├── site ────────┼── brigade ── employee ── employment ── position
 │    │           │                 │           │
 │    │           │                 │           └── pay_rule_set
 │    │           │                 │
 │    │           │                 ├── user
 │    │           │                 ├── employee_device_binding ── mobile_device
 │    │           │                 ├── device_employee_pin ── device
 │    │           │                 ├── absence_request ── absence_type
 │    │           │                 ├── leave_balance
 │    │           │                 ├── business_trip
 │    │           │                 ├── vahta_cycle
 │    │           │                 └── roster ── shift_template ── shift_pattern
 │    │           │
 │    │           └──────────────── attendance_event  (INSERT only) ⭐
 │    │                                    │
 │    │                              [rules engine]
 │    │                                    ↓
 │    │                             attendance_day ── attendance_day_segment
 │    │                                    ↓
 │    │                             timesheet_line ── timesheet_period
 │    │                                    ↓            └── timesheet_adjustment
 │    │                                  Т-12
 │    │
 │    └── machine ── machine_shift_log ⭐ ── work_type
 │            │              │
 │            │              └── operator (employee)
 │            ├── fuel_issue ── fuel_norm
 │            ├── maintenance_plan ── maintenance_order ── maintenance_part
 │            └── meter_replacement
 │
 └── site_cost_daily  ←  attendance_day_segment + machine_shift_log + fuel_issue
```

---

## Migration-ий дараалал

Гадаад түлхүүрийн хамаарлын дагуу:

1. `pgcrypto` extension
2. Reference: `position`, `work_type`, `machine_category`, `absence_type`, `shift_template`, `shift_pattern`, `timesheet_symbol`, `holiday`
3. `organization` → `department` → `site` → `brigade`
4. `employee` → `employment` → `user` → `employee_assignment`
5. `pay_rule_set`
6. `device` → `device_employee_pin`, `mobile_device`, `employee_device_binding`
7. `attendance_event` → `attendance_day` → `attendance_day_segment`
8. `roster`, `vahta_cycle`
9. `absence_request`, `leave_balance`, `business_trip`
10. `approval`, `timesheet_period` → `timesheet_line`, `timesheet_adjustment`, `timesheet_snapshot`
11. `machine` → `machine_shift_log`, `machine_assignment`, `meter_replacement`
12. `fuel_norm`, `fuel_issue`, `fuel_tank_balance`
13. `maintenance_plan` → `maintenance_order` → `maintenance_part`
14. `site_cost_daily`, `report_export`
15. `audit_log`, `notification`, `job`, `attachment`
16. Түүхий SQL: partial unique index, шалгалтын constraint

---

## Өсөлтийн тооцоо

| Хүснэгт | Жилийн өсөлт (300 ажилтан) |
|---|---|
| `attendance_event` | ~500,000 мөр |
| `attendance_day` | ~90,000 мөр |
| `attendance_day_segment` | ~110,000 мөр |
| `machine_shift_log` | ~30,000 мөр |
| `fuel_issue` | ~15,000 мөр |
| `audit_log` | ~200,000 мөр |

3–4 жилийн дараа `attendance_event`-ийг сараар партишлах (`PARTITION BY RANGE (occurred_at)`). MVP-д шаардлагагүй.
