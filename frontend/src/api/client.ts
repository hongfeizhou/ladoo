import type {
  AccessRuleSpec,
  LangInfo,
  MailMessage,
  ModelSpec,
  ModuleInfo,
  RecordRuleSpec,
  SearchReadResult,
  SessionInfo,
  ViewBundle,
} from '@/types/odoo'
import { demoKernel } from './demoKernel'

const API_BASE = '/api/v1'

export interface ClientContext {
  token: string | null
  companyId: number
  allowedCompanyIds: number[]
  demoMode: boolean
  lang: string
}

let ctx: ClientContext = {
  token: localStorage.getItem('gooo_token'),
  companyId: Number(localStorage.getItem('gooo_company_id') || '1'),
  allowedCompanyIds: JSON.parse(localStorage.getItem('gooo_allowed_companies') || '[1, 2]'),
  demoMode: localStorage.getItem('gooo_demo_mode') === 'true',
  lang: localStorage.getItem('ladoo_lang') || '',
}

export function setClientContext(patch: Partial<ClientContext>) {
  ctx = { ...ctx, ...patch }
  if (patch.token !== undefined) {
    if (patch.token) localStorage.setItem('gooo_token', patch.token)
    else localStorage.removeItem('gooo_token')
  }
  if (patch.companyId !== undefined) localStorage.setItem('gooo_company_id', String(patch.companyId))
  if (patch.allowedCompanyIds !== undefined) {
    localStorage.setItem('gooo_allowed_companies', JSON.stringify(patch.allowedCompanyIds))
  }
  if (patch.demoMode !== undefined) localStorage.setItem('gooo_demo_mode', String(patch.demoMode))
  if (patch.lang !== undefined) {
    if (patch.lang) localStorage.setItem('ladoo_lang', patch.lang)
    else localStorage.removeItem('ladoo_lang')
  }
}

export function getClientContext(): ClientContext {
  return ctx
}

export async function apiRequest<T>(path: string, init: RequestInit = {}): Promise<T> {
  return request<T>(path, init)
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    'X-Company-Id': String(ctx.companyId || 1),
    'X-Allowed-Company-Ids': (ctx.allowedCompanyIds || []).join(','),
    ...(ctx.lang ? { 'X-Lang': ctx.lang } : {}),
    ...(init.headers as Record<string, string> | undefined),
  }
  if (ctx.token) {
    headers.Authorization = `Bearer ${ctx.token}`
  }

  const res = await fetch(`${API_BASE}${path}`, { ...init, headers })
  const payload = await res.json().catch(() => ({}))
  if (!res.ok || payload.ok === false) {
    throw new Error(payload.error || `请求失败 (${res.status})`)
  }
  return (payload.data ?? payload) as T
}

export const odooApi = {
  async checkHealth(): Promise<boolean> {
    try {
      const res = await fetch(`${API_BASE}/health`)
      return res.ok
    } catch {
      return false
    }
  },

  async login(login: string, password: string, forceDemo = false) {
    if (forceDemo) {
      const res = demoKernel.login(login, password)
      setClientContext({
        token: res.token,
        companyId: res.user.company_id,
        allowedCompanyIds: res.user.allowed_company_ids,
        demoMode: true,
      })
      return res
    }
    const res = await request<{ token: string; user: any }>('/auth/login', {
      method: 'POST',
      body: JSON.stringify({ login, password }),
    })
    setClientContext({
      token: res.token,
      companyId: res.user.company_id || 1,
      allowedCompanyIds: res.user.allowed_company_ids || [res.user.company_id || 1],
      demoMode: false,
    })
    return res
  },

  async getSession(): Promise<SessionInfo> {
    if (ctx.demoMode) {
      return demoKernel.getSession(ctx.companyId, ctx.allowedCompanyIds)
    }
    return request<SessionInfo>('/auth/session')
  },

  async getViews(model: string): Promise<ViewBundle> {
    if (ctx.demoMode) return demoKernel.getViews(model)
    return request<ViewBundle>(`/dataset/${encodeURIComponent(model)}/views`)
  },

  async searchRead(model: string, params: { domain?: unknown[]; fields?: string[]; offset?: number; limit?: number; order?: string } = {}): Promise<SearchReadResult> {
    if (ctx.demoMode) return demoKernel.searchRead(model, params.domain as any[], ctx.allowedCompanyIds)
    return request<SearchReadResult>(`/dataset/${encodeURIComponent(model)}/search_read`, {
      method: 'POST',
      body: JSON.stringify(params),
    })
  },

  async create(model: string, vals: Record<string, any>): Promise<Record<string, any>> {
    if (ctx.demoMode) return demoKernel.create(model, vals, ctx.companyId)
    return request<Record<string, any>>(`/dataset/${encodeURIComponent(model)}`, {
      method: 'POST',
      body: JSON.stringify(vals),
    })
  },

  async write(model: string, id: number, vals: Record<string, any>): Promise<Record<string, any>> {
    if (ctx.demoMode) return demoKernel.write(model, id, vals)
    const res = await request<{ record: Record<string, any> }>(`/dataset/${encodeURIComponent(model)}/${id}`, {
      method: 'PUT',
      body: JSON.stringify(vals),
    })
    return res.record
  },

  async unlink(model: string, id: number) {
    if (ctx.demoMode) return demoKernel.unlink(model, id)
    return request(`/dataset/${encodeURIComponent(model)}/${id}`, { method: 'DELETE' })
  },

  async callKW(model: string, method: string, ids: number[], kwargs: Record<string, any> = {}) {
    if (ctx.demoMode) return demoKernel.callKW(model, method, ids)
    return request(`/dataset/${encodeURIComponent(model)}/call_kw/${encodeURIComponent(method)}`, {
      method: 'POST',
      body: JSON.stringify({ ids, kwargs }),
    })
  },

  async listMessages(model: string, id: number): Promise<MailMessage[]> {
    if (ctx.demoMode) return demoKernel.listMessages(model, id)
    return request<MailMessage[]>(`/chatter/${encodeURIComponent(model)}/${id}/messages`)
  },

  async postMessage(model: string, id: number, body: string, message_type = 'comment'): Promise<MailMessage> {
    if (ctx.demoMode) return demoKernel.postMessage(model, id, body, message_type as any)
    return request<MailMessage>(`/chatter/${encodeURIComponent(model)}/${id}/messages`, {
      method: 'POST',
      body: JSON.stringify({ body, message_type }),
    })
  },

  async listModules(): Promise<ModuleInfo[]> {
    if (ctx.demoMode) return demoKernel.listModules()
    return request<ModuleInfo[]>('/modules')
  },

  async reloadModules(): Promise<ModuleInfo[]> {
    if (ctx.demoMode) return demoKernel.listModules()
    return request<ModuleInfo[]>('/modules/reload', { method: 'POST' })
  },

  async installModule(name: string) {
    if (ctx.demoMode) return { modules: demoKernel.setModuleState(name, 'installed') }
    return request(`/modules/${encodeURIComponent(name)}/install`, { method: 'POST' })
  },

  async upgradeModule(name: string) {
    if (ctx.demoMode) return { modules: demoKernel.listModules() }
    return request(`/modules/${encodeURIComponent(name)}/upgrade`, { method: 'POST' })
  },

  async uninstallModule(name: string) {
    if (ctx.demoMode) return { modules: demoKernel.setModuleState(name, 'uninstalled') }
    return request(`/modules/${encodeURIComponent(name)}/uninstall`, { method: 'POST' })
  },

  async listModels(): Promise<ModelSpec[]> {
    if (ctx.demoMode) return demoKernel.listModels()
    return request<ModelSpec[]>('/models')
  },

  async createDynamicModel(spec: Partial<ModelSpec>): Promise<ModelSpec> {
    if (ctx.demoMode) return demoKernel.createDynamicModel(spec)
    return request<ModelSpec>('/models', {
      method: 'POST',
      body: JSON.stringify(spec),
    })
  },

  async listACLs(): Promise<AccessRuleSpec[]> {
    if (ctx.demoMode) return demoKernel.listACLs()
    return request<AccessRuleSpec[]>('/security/acls')
  },

  async listRecordRules(): Promise<RecordRuleSpec[]> {
    if (ctx.demoMode) return demoKernel.listRules()
    return request<RecordRuleSpec[]>('/security/rules')
  },

  async startLeadApproval(leadId: number) {
    if (ctx.demoMode) return demoKernel.startLeadApproval(leadId)
    return request(`/workflows/crm/leads/${leadId}/approval`, { method: 'POST' })
  },

  async decideLeadApproval(leadId: number, approved: boolean, comment = '') {
    if (ctx.demoMode) return demoKernel.decideLeadApproval(leadId, approved, comment)
    return request(`/workflows/crm/leads/${leadId}/approval/decide`, {
      method: 'POST',
      body: JSON.stringify({ approved, comment }),
    })
  },

  async listLanguages(): Promise<LangInfo[]> {
    if (ctx.demoMode) {
      return [
        { code: 'en_US', name: 'English (US)', native_name: 'English (US)', direction: 'ltr', active: true, is_default: true, term_count: 0 },
      ]
    }
    return request<LangInfo[]>('/i18n/languages')
  },

  async loadLanguagePack(code: string) {
    return request<{ language: LangInfo; languages: LangInfo[]; translations: Record<string, string> }>(
      `/i18n/languages/${encodeURIComponent(code)}/load`,
      { method: 'POST' },
    )
  },

  async switchLanguage(lang: string) {
    if (ctx.demoMode) {
      setClientContext({ lang })
      return { lang, languages: [], translations: {}, menus: [], actions: [] }
    }
    const res = await request<{
      lang: string
      languages: LangInfo[]
      translations: Record<string, string>
      menus: any[]
      actions: any[]
    }>('/i18n/switch', {
      method: 'POST',
      body: JSON.stringify({ lang }),
    })
    setClientContext({ lang: res.lang })
    return res
  },

  async startSaleApproval(orderId: number) {
    if (ctx.demoMode) return { run_id: `wf-sale-${orderId}`, outcome: 'new', order_id: orderId }
    return request(`/workflows/sale/orders/${orderId}/approval`, { method: 'POST' })
  },

  async decideSaleApproval(orderId: number, approved: boolean, comment = '') {
    if (ctx.demoMode) return { resumed: 'delivered', approved, order_id: orderId }
    return request(`/workflows/sale/orders/${orderId}/approval/decide`, {
      method: 'POST',
      body: JSON.stringify({ approved, comment }),
    })
  },
}
