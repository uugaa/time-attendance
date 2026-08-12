-- Үе 1 — AutoMigrate хийж чадахгүй индекс ба шалгалтууд.
-- Бүгд IF NOT EXISTS — дахин ажиллуулахад аюулгүй.
-- {{prefix}} нь config-ийн core.table_prefix (анхдагч "t_").

-- ── Давхардлын хамгаалалт ────────────────────────────────────────────────
-- Soft delete-тэй хүснэгтэд энгийн UNIQUE тохирохгүй: устгагдсан мөр
-- утгыг эзэлсээр байна. Тиймээс PARTIAL unique index ашиглана.

CREATE UNIQUE INDEX IF NOT EXISTS uq_organization_code
  ON {{prefix}}organization (code) WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_site_code
  ON {{prefix}}site (code) WHERE deleted_at IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS uq_brigade_code
  ON {{prefix}}brigade (site_id, code) WHERE deleted_at IS NULL AND code <> '';

CREATE UNIQUE INDEX IF NOT EXISTS uq_employee_no
  ON {{prefix}}employee (employee_no) WHERE deleted_at IS NULL;

-- Регистрийн дугаар заримдаа хоосон байж болно (гадаад иргэн, түр ажилтан)
CREATE UNIQUE INDEX IF NOT EXISTS uq_employee_register_no
  ON {{prefix}}employee (register_no) WHERE deleted_at IS NULL AND register_no <> '';

-- `user` нь Postgres-ийн нөөц үг, гэхдээ угтвартай `t_user` нь чөлөөтэй
CREATE UNIQUE INDEX IF NOT EXISTS uq_user_username
  ON {{prefix}}user (username) WHERE deleted_at IS NULL;

-- Нэг ажилтанд НЭГ идэвхтэй хөдөлмөрийн гэрээ (end_date IS NULL).
-- Түүхэн мөрүүд хэдэн ч байж болно (§7).
CREATE UNIQUE INDEX IF NOT EXISTS uq_employment_active
  ON {{prefix}}employment (employee_id) WHERE deleted_at IS NULL AND end_date IS NULL;

-- ── Query-ийн индекс ─────────────────────────────────────────────────────
-- Гэрээний хүчинтэй хугацаагаар хайх нь хамгийн олон дуудагдах query:
--   WHERE employee_id = ? AND start_date <= ? AND (end_date IS NULL OR end_date >= ?)
CREATE INDEX IF NOT EXISTS ix_employment_emp_period
  ON {{prefix}}employment (employee_id, start_date, end_date) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS ix_assignment_emp_period
  ON {{prefix}}employee_assignment (employee_id, from_date, to_date) WHERE deleted_at IS NULL;

CREATE INDEX IF NOT EXISTS ix_assignment_site_period
  ON {{prefix}}employee_assignment (site_id, from_date, to_date) WHERE deleted_at IS NULL;

-- Нэрээр хайх (ILIKE) — trigram индекс байхгүй тул энгийн индекс.
-- 300 ажилтны хэмжээнд хангалттай (§41).
CREATE INDEX IF NOT EXISTS ix_employee_name
  ON {{prefix}}employee (last_name, first_name) WHERE deleted_at IS NULL;

-- ── Логик шалгалт ────────────────────────────────────────────────────────
-- Огнооны дараалал буруу байвал DB түвшинд хаана.

DO $$
BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_employment_dates') THEN
    ALTER TABLE {{prefix}}employment
      ADD CONSTRAINT ck_employment_dates
      CHECK (end_date IS NULL OR end_date >= start_date);
  END IF;

  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_assignment_dates') THEN
    ALTER TABLE {{prefix}}employee_assignment
      ADD CONSTRAINT ck_assignment_dates
      CHECK (to_date IS NULL OR to_date >= from_date);
  END IF;

  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_site_dates') THEN
    ALTER TABLE {{prefix}}site
      ADD CONSTRAINT ck_site_dates
      CHECK (end_date IS NULL OR start_date IS NULL OR end_date >= start_date);
  END IF;

  -- Geofence радиус утгагүй байж болохгүй
  IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = 'ck_site_geofence_radius') THEN
    ALTER TABLE {{prefix}}site
      ADD CONSTRAINT ck_site_geofence_radius
      CHECK (geofence_radius_m >= 0 AND geofence_radius_m <= 100000);
  END IF;
END
$$;
