import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { getClientContext, odooApi, setClientContext } from '@/api/client'
import type { ActionSpec, Company, LangInfo, MenuNode, SessionInfo } from '@/types/odoo'

export const useSessionStore = defineStore('session', () => {
  const token = ref<string | null>(getClientContext().token)
  const session = ref<SessionInfo | null>(null)
  const loading = ref(false)
  const switchingLang = ref(false)
  const backendOnline = ref<boolean | null>(null)
  const demoMode = ref<boolean>(getClientContext().demoMode)
  const companyVersion = ref(0)
  const langVersion = ref(0)

  const isAuthenticated = computed(() => Boolean(token.value && session.value))
  const currentLang = computed(() => session.value?.lang || getClientContext().lang || 'en_US')
  const languages = computed<LangInfo[]>(() => session.value?.languages || [])
  const translations = computed<Record<string, string>>(() => session.value?.translations || {})

  const activeCompany = computed<Company | undefined>(() => {
    if (!session.value) return undefined
    return session.value.companies.find((c) => c.id === session.value?.company_id) ?? session.value.companies[0]
  })

  const companyNameMap = computed<Record<number, string>>(() => {
    const map: Record<number, string> = {}
    for (const c of session.value?.companies ?? []) {
      map[c.id] = c.name
    }
    return map
  })

  async function probeBackend() {
    backendOnline.value = await odooApi.checkHealth()
    return backendOnline.value
  }

  async function login(loginName: string, password: string, useDemo = false) {
    loading.value = true
    try {
      await odooApi.login(loginName, password, useDemo)
      token.value = getClientContext().token
      demoMode.value = getClientContext().demoMode
      await loadSession()
    } finally {
      loading.value = false
    }
  }

  async function loadSession() {
    token.value = getClientContext().token
    if (!token.value) {
      session.value = null
      return
    }
    loading.value = true
    try {
      session.value = await odooApi.getSession()
      setClientContext({
        companyId: session.value.company_id,
        allowedCompanyIds: session.value.allowed_company_ids,
        lang: session.value.lang || 'en_US',
      })
    } catch {
      logout()
    } finally {
      loading.value = false
    }
  }

  function logout() {
    setClientContext({ token: null, demoMode: false })
    token.value = null
    demoMode.value = false
    session.value = null
  }

  async function setActiveCompany(companyId: number) {
    if (!session.value) return
    const currentAllowed = new Set(session.value.allowed_company_ids)
    currentAllowed.add(companyId)
    const allowedList = Array.from(currentAllowed)
    setClientContext({ companyId, allowedCompanyIds: allowedList })
    session.value = await odooApi.getSession()
    companyVersion.value++
  }

  async function toggleAllowedCompany(companyId: number) {
    if (!session.value) return
    const current = new Set(session.value.allowed_company_ids)
    if (current.has(companyId)) {
      if (current.size === 1) return
      current.delete(companyId)
    } else {
      current.add(companyId)
    }
    const allowedList = Array.from(current)
    const nextActive = current.has(session.value.company_id) ? session.value.company_id : allowedList[0]
    setClientContext({ companyId: nextActive, allowedCompanyIds: allowedList })
    session.value = await odooApi.getSession()
    companyVersion.value++
  }

  async function switchLanguage(lang: string) {
    if (!session.value) return
    switchingLang.value = true
    try {
      const res = await odooApi.switchLanguage(lang)
      session.value = {
        ...session.value,
        lang: res.lang,
        languages: res.languages?.length ? res.languages : session.value.languages,
        translations: res.translations || {},
        menus: res.menus?.length ? res.menus : session.value.menus,
        actions: res.actions?.length ? res.actions : session.value.actions,
      }
      langVersion.value++
    } finally {
      switchingLang.value = false
    }
  }

  function findAction(xmlId: string): ActionSpec | undefined {
    return session.value?.actions.find((a) => a.xml_id === xmlId)
  }

  function menuContainsAction(node: MenuNode, actionXmlId: string): boolean {
    if (node.action_xml_id === actionXmlId) return true
    for (const child of node.children ?? []) {
      if (menuContainsAction(child, actionXmlId)) return true
    }
    return false
  }

  function findMenuByAction(actionXmlId: string): MenuNode | undefined {
    for (const root of session.value?.menus ?? []) {
      if (menuContainsAction(root, actionXmlId)) return root
    }
    return undefined
  }

  return {
    session,
    loading,
    switchingLang,
    backendOnline,
    demoMode,
    companyVersion,
    langVersion,
    isAuthenticated,
    currentLang,
    languages,
    translations,
    activeCompany,
    companyNameMap,
    probeBackend,
    login,
    loadSession,
    logout,
    setActiveCompany,
    toggleAllowedCompany,
    switchLanguage,
    findAction,
    findMenuByAction,
  }
})
