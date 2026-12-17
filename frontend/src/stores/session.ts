import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { getClientContext, odooApi, setClientContext } from '@/api/client'
import type { ActionSpec, Company, MenuNode, SessionInfo } from '@/types/odoo'

export const useSessionStore = defineStore('session', () => {
  const token = ref<string | null>(getClientContext().token)
  const session = ref<SessionInfo | null>(null)
  const loading = ref(false)
  const backendOnline = ref<boolean | null>(null)
  const demoMode = ref<boolean>(getClientContext().demoMode)
  const companyVersion = ref(0)

  const isAuthenticated = computed(() => Boolean(token.value && session.value))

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
      if (current.size === 1) return // Must keep at least one company selected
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

  function findAction(xmlId: string): ActionSpec | undefined {
    return session.value?.actions.find((a) => a.xml_id === xmlId)
  }

  function findMenuByAction(actionXmlId: string): MenuNode | undefined {
    for (const root of session.value?.menus ?? []) {
      if (root.action_xml_id === actionXmlId) return root
      for (const child of root.children ?? []) {
        if (child.action_xml_id === actionXmlId) return root
      }
    }
    return undefined
  }

  return {
    session,
    loading,
    backendOnline,
    demoMode,
    companyVersion,
    isAuthenticated,
    activeCompany,
    companyNameMap,
    probeBackend,
    login,
    loadSession,
    logout,
    setActiveCompany,
    toggleAllowedCompany,
    findAction,
    findMenuByAction,
  }
})
