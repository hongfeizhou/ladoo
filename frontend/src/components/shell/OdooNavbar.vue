<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  LayoutGrid,
  Building2,
  Check,
  ChevronDown,
  LogOut,
  Boxes,
  Database,
  Users,
  Kanban,
  Settings,
  ShieldCheck,
  Radio,
  ShoppingBag,
  FileText,
  Globe,
  Download,
} from 'lucide-vue-next'
import { useSessionStore } from '@/stores/session'
import { useI18n } from '@/i18n'
import type { MenuNode } from '@/types/odoo'

const router = useRouter()
const route = useRoute()
const store = useSessionStore()
const { t } = useI18n()

const drawerOpen = ref(false)
const companyMenuOpen = ref(false)
const langMenuOpen = ref(false)
const userMenuOpen = ref(false)
const openSubmenuId = ref<string | null>(null)

const currentActionXmlId = computed(() => (route.params.actionXmlId as string) || '')

const activeRootMenu = computed<MenuNode | undefined>(() => {
  if (route.name === 'apps' || route.name === 'studio') return undefined
  return store.findMenuByAction(currentActionXmlId.value) ?? store.session?.menus[0]
})

const currentLangLabel = computed(() => {
  const code = store.currentLang
  const found = store.languages.find((l) => l.code === code)
  if (found) return found.code === 'en_US' ? 'EN' : found.native_name
  return code === 'en_US' ? 'EN' : code
})

function closeAllMenus() {
  drawerOpen.value = false
  companyMenuOpen.value = false
  langMenuOpen.value = false
  userMenuOpen.value = false
  openSubmenuId.value = null
}

function isMenuActive(node: MenuNode): boolean {
  if (node.action_xml_id && node.action_xml_id === currentActionXmlId.value) return true
  return (node.children ?? []).some((c) => isMenuActive(c))
}

function toggleSubmenu(xmlId: string) {
  const next = openSubmenuId.value === xmlId ? null : xmlId
  closeAllMenus()
  openSubmenuId.value = next
}

function iconFor(name?: string) {
  switch (name) {
    case 'users':
      return Users
    case 'kanban':
      return Kanban
    case 'shopping-bag':
      return ShoppingBag
    case 'file-text':
      return FileText
    case 'settings':
      return Settings
    default:
      return Boxes
  }
}

function openAction(actionXmlId?: string) {
  closeAllMenus()
  if (!actionXmlId) return
  router.push({ name: 'action', params: { actionXmlId } })
}

function goApps() {
  closeAllMenus()
  router.push({ name: 'apps' })
}

function goStudio() {
  closeAllMenus()
  router.push({ name: 'studio' })
}

async function handleSelectLanguage(code: string) {
  try {
    await store.switchLanguage(code)
  } finally {
    langMenuOpen.value = false
  }
}

function handleLogout() {
  closeAllMenus()
  store.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <header class="sticky top-0 z-40 h-12 bg-[#714B67] text-white border-b border-black/15 select-none">
    <div class="h-full px-3 flex items-center justify-between gap-3 relative z-50">
      <!-- Left: App Drawer + Active App + Submenus -->
      <div class="flex items-center gap-1 min-w-0">
        <button
          type="button"
          class="h-8 w-8 rounded-md flex items-center justify-center hover:bg-white/15 active:scale-95 transition cursor-pointer"
          title="App Launcher"
          @click="drawerOpen = !drawerOpen; companyMenuOpen = false; langMenuOpen = false; userMenuOpen = false"
        >
          <LayoutGrid class="w-4 h-4" />
        </button>

        <button
          type="button"
          class="px-2 py-1 rounded-md text-sm font-semibold tracking-tight hover:bg-white/10 transition flex items-center gap-1.5 whitespace-nowrap cursor-pointer"
          @click="route.name === 'apps' ? goApps() : route.name === 'studio' ? goStudio() : openAction(activeRootMenu?.action_xml_id)"
        >
          <img src="/ladoo-icon.svg" alt="Ladoo" class="w-5 h-5 rounded object-cover" />
          <span v-if="route.name === 'apps'">{{ t('ui.apps') }}</span>
          <span v-else-if="route.name === 'studio'">{{ t('ui.studio') }}</span>
          <span v-else>{{ activeRootMenu?.name || 'Ladoo ERP' }}</span>
        </button>

        <!-- Submenus of active app (supports both direct items and nested dropdown groups) -->
        <nav v-if="activeRootMenu?.children?.length && route.name === 'action'" class="hidden md:flex items-center gap-0.5 ml-2">
          <div v-for="child in activeRootMenu.children" :key="child.xml_id" class="relative">
            <button
              v-if="child.children?.length"
              type="button"
              class="px-2.5 py-1 rounded text-xs font-medium transition whitespace-nowrap cursor-pointer inline-flex items-center gap-1"
              :class="isMenuActive(child) || openSubmenuId === child.xml_id ? 'bg-white/20 text-white' : 'text-white/85 hover:text-white hover:bg-white/10'"
              @click="toggleSubmenu(child.xml_id)"
            >
              <span>{{ child.name }}</span>
              <ChevronDown class="w-3 h-3 opacity-75" />
            </button>
            <button
              v-else
              type="button"
              class="px-2.5 py-1 rounded text-xs font-medium transition whitespace-nowrap cursor-pointer"
              :class="currentActionXmlId === child.action_xml_id ? 'bg-white/20 text-white' : 'text-white/85 hover:text-white hover:bg-white/10'"
              @click="openAction(child.action_xml_id)"
            >
              {{ child.name }}
            </button>

            <div
              v-if="child.children?.length && openSubmenuId === child.xml_id"
              class="absolute left-0 mt-1.5 min-w-44 rounded-lg bg-white text-slate-800 shadow-xl border border-slate-200 py-1 z-50"
            >
              <button
                v-for="leaf in child.children"
                :key="leaf.xml_id"
                type="button"
                class="w-full px-3 py-1.5 text-left text-xs transition flex items-center justify-between cursor-pointer"
                :class="currentActionXmlId === leaf.action_xml_id ? 'bg-[#714B67]/10 text-[#714B67] font-semibold' : 'text-slate-700 hover:bg-slate-50'"
                @click="openAction(leaf.action_xml_id)"
              >
                <span>{{ leaf.name }}</span>
              </button>
            </div>
          </div>
        </nav>

        <!-- Quick shortcuts when on top-level non-submenu apps -->
        <nav v-else class="hidden lg:flex items-center gap-0.5 ml-2">
          <button
            v-for="root in store.session?.menus || []"
            :key="root.xml_id"
            type="button"
            class="px-2.5 py-1 rounded text-xs font-medium transition whitespace-nowrap cursor-pointer"
            :class="currentActionXmlId === root.action_xml_id && route.name === 'action' ? 'bg-white/20 text-white' : 'text-white/80 hover:text-white hover:bg-white/10'"
            @click="openAction(root.action_xml_id)"
          >
            {{ root.name }}
          </button>
          <button
            type="button"
            class="px-2.5 py-1 rounded text-xs font-medium transition whitespace-nowrap cursor-pointer"
            :class="route.name === 'apps' ? 'bg-white/20 text-white' : 'text-white/80 hover:text-white hover:bg-white/10'"
            @click="goApps"
          >
            {{ t('ui.apps') }}
          </button>
          <button
            type="button"
            class="px-2.5 py-1 rounded text-xs font-medium transition whitespace-nowrap cursor-pointer"
            :class="route.name === 'studio' ? 'bg-white/20 text-white' : 'text-white/80 hover:text-white hover:bg-white/10'"
            @click="goStudio"
          >
            {{ t('ui.studio') }}
          </button>
        </nav>
      </div>

      <!-- Right: Kernel Status + Language Pack Switcher + Multi-Company Switcher + User -->
      <div class="flex items-center gap-2 shrink-0">
        <!-- Connection mode indicator -->
        <div
          class="hidden xl:flex items-center gap-1.5 px-2 py-1 rounded text-[11px] font-medium bg-black/20 text-white/90"
        >
          <Radio class="w-3 h-3" :class="store.demoMode ? 'text-amber-300' : 'text-emerald-300'" />
          <span>{{ store.demoMode ? t('ui.demo_kernel') : t('ui.live_kernel') }}</span>
        </div>

        <!-- Odoo-style Language Pack Switcher -->
        <div class="relative">
          <button
            type="button"
            :disabled="store.switchingLang"
            class="h-8 px-2.5 rounded-md bg-white/10 hover:bg-white/20 disabled:opacity-60 transition flex items-center gap-1.5 text-xs font-medium cursor-pointer"
            :title="t('ui.language_packs')"
            @click="langMenuOpen = !langMenuOpen; companyMenuOpen = false; userMenuOpen = false; drawerOpen = false"
          >
            <Globe class="w-3.5 h-3.5 shrink-0 text-white/85" />
            <span class="whitespace-nowrap">{{ store.switchingLang ? t('ui.loading') : currentLangLabel }}</span>
            <ChevronDown class="w-3 h-3 shrink-0 opacity-75" />
          </button>

          <div
            v-if="langMenuOpen"
            class="absolute right-0 mt-1.5 w-72 rounded-lg bg-white text-slate-800 shadow-xl border border-slate-200 py-1.5 z-50"
          >
            <div class="px-3 py-1.5 border-b border-slate-100">
              <div class="text-[11px] font-semibold text-slate-600 uppercase tracking-wider">
                {{ t('ui.language_packs') }}
              </div>
              <div class="text-[10px] text-slate-400 mt-0.5">
                {{ t('ui.language_hint') }}
              </div>
            </div>
            <button
              v-for="lang in store.languages"
              :key="lang.code"
              type="button"
              :disabled="store.switchingLang"
              class="w-full px-3 py-2 flex items-center justify-between gap-2 hover:bg-slate-50 transition text-left cursor-pointer"
              @click="handleSelectLanguage(lang.code)"
            >
              <div class="min-w-0">
                <div class="text-xs font-medium text-slate-800 flex items-center gap-1.5">
                  <span>{{ lang.native_name }}</span>
                  <span class="text-[10px] font-mono text-slate-400">{{ lang.code }}</span>
                </div>
                <div class="text-[10px] text-slate-400">
                  {{ lang.name }}<template v-if="lang.term_count > 0"> · {{ lang.term_count }} terms</template>
                </div>
              </div>
              <div class="shrink-0">
                <span
                  v-if="store.currentLang === lang.code"
                  class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded bg-[#714B67] text-white text-[10px] font-medium"
                >
                  <Check class="w-2.5 h-2.5" />
                  {{ t('ui.active') }}
                </span>
                <span
                  v-else-if="lang.active"
                  class="inline-flex items-center px-1.5 py-0.5 rounded bg-emerald-50 text-emerald-700 border border-emerald-200 text-[10px] font-medium"
                >
                  {{ t('ui.loaded') }}
                </span>
                <span
                  v-else
                  class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded bg-slate-100 text-slate-600 border border-slate-200 text-[10px] font-medium"
                >
                  <Download class="w-2.5 h-2.5" />
                  {{ t('ui.load_pack') }}
                </span>
              </div>
            </button>
          </div>
        </div>

        <!-- Multi-Company Switcher -->
        <div class="relative">
          <button
            type="button"
            class="h-8 px-2.5 rounded-md bg-white/10 hover:bg-white/20 transition flex items-center gap-1.5 text-xs font-medium max-w-[200px] cursor-pointer"
            @click="companyMenuOpen = !companyMenuOpen; langMenuOpen = false; userMenuOpen = false; drawerOpen = false"
          >
            <Building2 class="w-3.5 h-3.5 shrink-0 text-white/85" />
            <span class="truncate">{{ store.activeCompany?.name || 'Company' }}</span>
            <span
              v-if="(store.session?.allowed_company_ids.length || 0) > 1"
              class="px-1 py-0.2 rounded bg-white/20 text-[10px] tabular-nums"
            >
              +{{ (store.session?.allowed_company_ids.length || 1) - 1 }}
            </span>
            <ChevronDown class="w-3.5 h-3.5 shrink-0 opacity-75" />
          </button>

          <div
            v-if="companyMenuOpen"
            class="absolute right-0 mt-1.5 w-72 rounded-lg bg-white text-slate-800 shadow-xl border border-slate-200 py-1.5 z-50"
          >
            <div class="px-3 py-1.5 border-b border-slate-100">
              <div class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">
                {{ t('ui.multi_company_scope') }}
              </div>
              <div class="text-[10px] text-slate-400 mt-0.5">{{ t('ui.multi_company_hint') }}</div>
            </div>
            <div
              v-for="comp in store.session?.companies || []"
              :key="comp.id"
              class="px-3 py-2 flex items-center justify-between gap-2 hover:bg-slate-50 transition"
            >
              <button
                type="button"
                class="flex items-center gap-2 text-left min-w-0 flex-1 cursor-pointer"
                @click="store.setActiveCompany(comp.id); companyMenuOpen = false"
              >
                <span
                  class="w-2 h-2 rounded-full shrink-0"
                  :class="store.session?.company_id === comp.id ? 'bg-[#714B67]' : 'bg-slate-200'"
                />
                <div class="min-w-0">
                  <div class="text-xs font-medium text-slate-800 truncate">{{ comp.name }}</div>
                  <div class="text-[11px] text-slate-400">{{ comp.code }} · {{ comp.currency }}</div>
                </div>
              </button>
              <button
                type="button"
                class="w-5 h-5 rounded border flex items-center justify-center transition shrink-0 cursor-pointer"
                :class="store.session?.allowed_company_ids.includes(comp.id) ? 'bg-[#714B67] border-[#714B67] text-white' : 'border-slate-300 bg-white'"
                @click="store.toggleAllowedCompany(comp.id)"
              >
                <Check v-if="store.session?.allowed_company_ids.includes(comp.id)" class="w-3 h-3" />
              </button>
            </div>
          </div>
        </div>

        <!-- User menu -->
        <div class="relative">
          <button
            type="button"
            class="h-8 pl-1.5 pr-2 rounded-md hover:bg-white/15 transition flex items-center gap-2 text-xs font-medium cursor-pointer"
            @click="userMenuOpen = !userMenuOpen; companyMenuOpen = false; langMenuOpen = false; drawerOpen = false"
          >
            <span class="w-6 h-6 rounded-md bg-white/20 flex items-center justify-center text-[11px] font-bold">
              {{ (store.session?.name || 'U').slice(0, 1) }}
            </span>
            <span class="hidden sm:inline max-w-[110px] truncate">{{ store.session?.name }}</span>
          </button>

          <div
            v-if="userMenuOpen"
            class="absolute right-0 mt-1.5 w-60 rounded-lg bg-white text-slate-800 shadow-xl border border-slate-200 py-2 z-50"
          >
            <div class="px-3 pb-2 border-b border-slate-100">
              <div class="text-xs font-semibold text-slate-900">{{ store.session?.name }}</div>
              <div class="text-[11px] text-slate-500 mt-0.5">@{{ store.session?.login }} · {{ store.currentLang }}</div>
              <div class="flex flex-wrap gap-1 mt-2">
                <span
                  v-for="grp in store.session?.groups || []"
                  :key="grp"
                  class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded bg-slate-100 text-[10px] font-mono text-slate-600"
                >
                  <ShieldCheck class="w-2.5 h-2.5 text-[#017E84]" />
                  {{ grp }}
                </span>
              </div>
            </div>
            <button
              type="button"
              class="w-full px-3 py-2 text-left text-xs text-rose-600 hover:bg-rose-50 flex items-center gap-2 transition mt-1 cursor-pointer"
              @click="handleLogout"
            >
              <LogOut class="w-3.5 h-3.5" />
              {{ t('ui.sign_out') }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Odoo App Launcher Overlay -->
    <div
      v-if="drawerOpen"
      class="fixed inset-x-0 top-12 bottom-0 bg-[#1B1F24]/95 backdrop-blur-sm z-50 overflow-y-auto"
      @click.self="drawerOpen = false"
    >
      <div class="max-w-3xl mx-auto px-6 py-12">
        <div class="flex items-center justify-between mb-8">
          <div class="flex items-center gap-3">
            <img src="/ladoo-icon.svg" alt="Ladoo" class="w-10 h-10 rounded-xl shadow-lg object-cover" />
            <div>
              <h2 class="text-lg font-semibold text-white tracking-tight">Ladoo App Launcher</h2>
              <p class="text-xs text-slate-400 mt-0.5">Laravel for Go (github.com/laravel/go) × Odoo Modular Kernel</p>
            </div>
          </div>
          <button
            type="button"
            class="px-3 py-1.5 rounded-md bg-white/10 hover:bg-white/20 text-xs text-white transition cursor-pointer"
            @click="drawerOpen = false"
          >
            Esc
          </button>
        </div>

        <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-4">
          <button
            v-for="root in store.session?.menus || []"
            :key="root.xml_id"
            type="button"
            class="group p-4 rounded-xl bg-white/5 hover:bg-white/12 border border-white/10 transition flex flex-col items-center gap-3 text-center cursor-pointer"
            @click="openAction(root.action_xml_id)"
          >
            <div
              class="w-12 h-12 rounded-xl flex items-center justify-center shadow-lg transition group-hover:scale-105"
              :style="{ backgroundColor: root.web_icon_color || '#714B67' }"
            >
              <component :is="iconFor(root.icon)" class="w-6 h-6 text-white" />
            </div>
            <span class="text-sm font-medium text-white">{{ root.name }}</span>
          </button>

          <!-- Built-in Apps Store -->
          <button
            type="button"
            class="group p-4 rounded-xl bg-white/5 hover:bg-white/12 border border-white/10 transition flex flex-col items-center gap-3 text-center cursor-pointer"
            @click="goApps"
          >
            <div class="w-12 h-12 rounded-xl bg-[#714B67] flex items-center justify-center shadow-lg transition group-hover:scale-105">
              <Boxes class="w-6 h-6 text-white" />
            </div>
            <span class="text-sm font-medium text-white">{{ t('ui.apps') }}</span>
          </button>

          <!-- Kernel & Model Studio -->
          <button
            type="button"
            class="group p-4 rounded-xl bg-white/5 hover:bg-white/12 border border-white/10 transition flex flex-col items-center gap-3 text-center cursor-pointer"
            @click="goStudio"
          >
            <div class="w-12 h-12 rounded-xl bg-[#017E84] flex items-center justify-center shadow-lg transition group-hover:scale-105">
              <Database class="w-6 h-6 text-white" />
            </div>
            <span class="text-sm font-medium text-white">{{ t('ui.studio') }}</span>
          </button>
        </div>
      </div>
    </div>

    <div v-if="openSubmenuId" class="fixed inset-0 z-40" @click="openSubmenuId = null" />
  </header>
</template>
