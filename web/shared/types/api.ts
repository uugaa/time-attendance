// Backend-ийн `pkg/model` DTO-той нэр нэгтэй төрлүүд (§45).
// Backend өөрчлөгдвөл ЭНД мөн адил өөрчилнө — TypeScript compile алдаа өгнө.

// ── Нэгдсэн хариу (§38) ──────────────────────────────────────────────────

export interface ValidationError {
  field: string
  tag: string
  param: string
}

export interface ResponseWrapper<T = unknown> {
  code: number
  status: 'success' | 'error' | 'warning'
  message: string
  result: T
  valid_error: ValidationError[] | null
  err_code?: string
}

export interface Pagination<T> {
  page: number
  page_size: number
  sort?: string
  total_rows: number
  total_pages: number
  items: T[]
}

export interface PageReq {
  page?: number
  page_size?: number
  sort?: string
}

// ── Роль (§5) ────────────────────────────────────────────────────────────

export type Role =
  | 'super'
  | 'hr'
  | 'site_manager'
  | 'foreman'
  | 'mechanic'
  | 'supply'
  | 'accountant'
  | 'employee'

export const ROLE_NAMES: Record<Role, string> = {
  super: 'Системийн админ',
  hr: 'ХН-ийн менежер',
  site_manager: 'Объектын дарга',
  foreman: 'Бригадир',
  mechanic: 'Механикч',
  supply: 'Нярав',
  accountant: 'Нягтлан бодогч',
  employee: 'Ажилтан',
}

// ── Нэвтрэлт ─────────────────────────────────────────────────────────────

export interface SiteBrief {
  id: string
  code: string
  name: string
  site_type: SiteType
  status: SiteStatus
}

export interface MeResp {
  user_id: string
  username: string
  role: Role
  role_name: string
  employee_id: string | null
  full_name: string
  position: string
  site_ids: string[]
  brigade_ids: string[]
  sites: SiteBrief[]
  timezone: string
  server_time: string
}

export interface LoginResp {
  access_token: string
  refresh_token: string
  token_type: string
  expires_at: string
  must_change_password: boolean
  profile: MeResp
}

// ── Байгууллага (§6) ─────────────────────────────────────────────────────

export type SiteType = 'road' | 'bridge' | 'plant' | 'base' | 'office'
export type SiteStatus = 'planning' | 'active' | 'suspended' | 'completed'
export type GeofenceType = 'circle' | 'polygon' | 'corridor'
export type Status = 'enabled' | 'disabled'

export const SITE_TYPE_NAMES: Record<SiteType, string> = {
  road: 'Зам',
  bridge: 'Гүүр',
  plant: 'Үйлдвэр',
  base: 'Бааз',
  office: 'Оффис',
}

export const SITE_STATUS_NAMES: Record<SiteStatus, string> = {
  planning: 'Төлөвлөж буй',
  active: 'Идэвхтэй',
  suspended: 'Түр зогссон',
  completed: 'Дууссан',
}

export interface Site {
  id: string
  code: string
  name: string
  contract_no: string
  site_type: SiteType
  lat: number | null
  lng: number | null
  geofence_type: GeofenceType
  geofence_radius_m: number
  corridor_width_m: number
  start_date: string | null
  end_date: string | null
  manager_employee_id: string | null
  status: SiteStatus
}

export interface Brigade {
  id: string
  site_id: string
  name: string
  code: string
  foreman_employee_id: string | null
  brigade_type: string
  status: Status
}

export interface Department {
  id: string
  parent_id: string | null
  name: string
  code: string
  status: Status
  children?: Department[]
}

export interface OrgTree {
  organization: { id: string; name: string; code: string } | null
  departments: Department[]
  sites: Array<Site & { brigades: Array<Brigade & { member_count: number }> }>
}

// ── Ажилтан (§7) ─────────────────────────────────────────────────────────

export type EmployeeStatus = 'active' | 'on_leave' | 'terminated'
export type ContractType = 'permanent' | 'fixed_term' | 'seasonal' | 'contractor'
export type PayType = 'hourly' | 'daily' | 'monthly' | 'piece_rate'

export const EMPLOYEE_STATUS_NAMES: Record<EmployeeStatus, string> = {
  active: 'Ажиллаж буй',
  on_leave: 'Чөлөөтэй',
  terminated: 'Ажлаас гарсан',
}

export const CONTRACT_TYPE_NAMES: Record<ContractType, string> = {
  permanent: 'Байнгын',
  fixed_term: 'Хугацаатай',
  seasonal: 'Улирлын',
  contractor: 'Гэрээт',
}

export const PAY_TYPE_NAMES: Record<PayType, string> = {
  hourly: 'Цагаар',
  daily: 'Өдрөөр',
  monthly: 'Сараар',
  piece_rate: 'Гүйцэтгэлээр',
}

export interface EmployeeRow {
  id: string
  employee_no: string
  last_name: string
  first_name: string
  phone: string
  status: EmployeeStatus
  position_code: string
  position_name: string
  site_id: string | null
  site_name: string
  brigade_id: string | null
  brigade_name: string
  contract_type: ContractType
  start_date: string | null
}

export interface Employee {
  id: string
  employee_no: string
  last_name: string
  first_name: string
  register_no: string
  birth_date: string | null
  gender: 'male' | 'female' | ''
  phone: string
  email: string
  blood_type: string
  status: EmployeeStatus
}

export interface Employment {
  id: string
  employee_id: string
  contract_no: string
  contract_type: ContractType
  position_code: string
  site_id: string | null
  brigade_id: string | null
  start_date: string
  end_date: string | null
  pay_type: PayType
  base_rate: number
  vahta_pattern: string
  termination_reason: string
  position?: Position | null
}

export interface EmployeeDetail {
  employee: Employee
  current_employment: Employment | null
  employment_history: Employment[]
  assignments: unknown[]
  has_user: boolean
}

export interface Position {
  code: string
  name: string
  category: 'worker' | 'operator' | 'driver' | 'engineer' | 'admin'
  is_operator: boolean
  sort_order: number
  is_active: boolean
}

// ── Аудит (§43) ──────────────────────────────────────────────────────────

export interface AuditLog {
  id: string
  created_at: string
  actor_user_id: string | null
  actor_role: Role | ''
  action: string
  resource: string
  resource_id: string | null
  success: boolean
  meta: Record<string, unknown> | null
  ip_address: string
}
