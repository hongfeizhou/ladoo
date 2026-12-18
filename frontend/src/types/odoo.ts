export type FieldType =
  | 'char'
  | 'text'
  | 'integer'
  | 'float'
  | 'monetary'
  | 'boolean'
  | 'date'
  | 'datetime'
  | 'selection'
  | 'many2one'
  | 'one2many'
  | 'many2many'
  | 'json'

export interface SelectionOption {
  key: string
  label: string
  color?: string
}

export interface FieldSpec {
  name: string
  label: string
  type: FieldType
  required?: boolean
  readonly?: boolean
  store: boolean
  default?: unknown
  help?: string
  relation?: string
  selection?: SelectionOption[]
  widget?: string
  groups?: string[]
  sortable?: boolean
  searchable?: boolean
}

export interface StateAction {
  name: string
  label: string
  from_states: string[]
  to_state: string
  style?: 'primary' | 'secondary' | 'danger' | 'success'
  groups?: string[]
}

export type ViewType = 'list' | 'form' | 'kanban' | 'search'

export interface ViewSpec {
  xml_id: string
  name: string
  model: string
  type: ViewType
  priority: number
  inherit_id?: string
  module?: string
  arch: Record<string, any>
}

export interface ViewBundle {
  model: string
  description: string
  rec_name: string
  order: string
  multi_company: boolean
  state_field?: string
  workflow?: StateAction[]
  fields: Record<string, FieldSpec>
  field_list: FieldSpec[]
  views: Partial<Record<ViewType, ViewSpec>>
}

export interface ModelSpec {
  name: string
  table_name: string
  description: string
  module: string
  rec_name: string
  order: string
  multi_company: boolean
  audit_track: boolean
  state_field?: string
  fields: FieldSpec[]
  workflow?: StateAction[]
}

export interface ActionSpec {
  xml_id: string
  name: string
  res_model: string
  view_modes: ViewType[]
  client_tag?: string
  domain?: unknown[]
  context?: Record<string, unknown>
  help?: string
  module?: string
}

export interface MenuNode {
  xml_id: string
  name: string
  action_xml_id?: string
  sequence: number
  icon?: string
  web_icon_color?: string
  children?: MenuNode[]
}

export interface Company {
  id: number
  name: string
  code: string
  currency: string
  email?: string
  phone?: string
  city?: string
  active: boolean
}

export interface LangInfo {
  code: string
  name: string
  native_name: string
  direction: string
  active: boolean
  is_default: boolean
  term_count: number
}

export interface SessionInfo {
  uid: number
  login: string
  name: string
  is_superuser: boolean
  company_id: number
  allowed_company_ids: number[]
  groups: string[]
  lang: string
  languages?: LangInfo[]
  translations?: Record<string, string>
  companies: Company[]
  menus: MenuNode[]
  actions: ActionSpec[]
}

export interface ModuleInfo {
  name: string
  title: string
  version: string
  category: string
  source: 'official' | 'community'
  tags: string[]
  summary: string
  description: string
  author: string
  depends: string[]
  auto_install: boolean
  application: boolean
  icon: string
  color: string
  state: 'installed' | 'uninstalled' | 'to_upgrade'
  model_count: number
  view_count: number
  menu_count: number
}

export interface AccessRuleSpec {
  xml_id: string
  name: string
  model: string
  group_xml_id: string
  perm_read: boolean
  perm_write: boolean
  perm_create: boolean
  perm_unlink: boolean
  module?: string
}

export interface RecordRuleSpec {
  xml_id: string
  name: string
  model: string
  group_xml_id?: string
  global: boolean
  domain_force: unknown[]
  perm_read: boolean
  perm_write: boolean
  perm_create: boolean
  perm_unlink: boolean
  module?: string
}

export interface SearchReadResult {
  records: Record<string, any>[]
  total: number
  offset: number
  limit: number
}

export interface MailMessage {
  id: number
  model: string
  res_id: number
  author_name: string
  author_uid?: number
  message_type: 'comment' | 'notification' | 'log_note'
  body: string
  created_at: string
}
