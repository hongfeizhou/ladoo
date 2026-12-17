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
} from 'lucide-vue-next'
import { useSessionStore } from '@/stores/session'
import type { MenuNode } from '@/types/odoo'

const router = useRouter()
const route = useRoute()
const store = useSessionStore()

const drawerOpen = ref(false)
const companyMenuOpen = ref(false)
const userMenuOpen = ref(false)

const currentActionXmlId = computed(() => (route.params.actionXmlId as string) || '')

const activeRootMenu = computed<MenuNode | undefined>(() => {
  if (route.name === 'apps' || route.name === 'studio') return undefined
  return store.findMenuByAction(currentActionXmlId.value) ?? store.session?.menus[0]
})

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
  drawerOpen.value = false
  if (!actionXmlId) return
  router.push({ name: 'action', params: { actionXmlId } })
}

function goApps() {
  drawerOpen.value = false
  router.push({ name: 'apps' })
}

function goStudio() {
  drawerOpen.value = false
  router.push({ name: 'studio' })
}

function handleLogout() {
  userMenuOpen.value = false
  store.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <header class="sticky top-0 z-40 h-12 bg-[#714B67] text-white border-b border-black/15 select-none">
    <div class="h-full px-3 flex items-center justify-between gap-3">
      <!-- Left: App Drawer + Active App + Submenus -->
      <div class="flex items-center gap-1 min-w-0">
        <button
          type="button"
          class="h-8 w-8 rounded-md flex items-center justify-center hover:bg-white/15 active:scale-95 transition"
          title="应用菜单 (App Launcher)"
          @click="drawerOpen = !drawerOpen; companyMenuOpen = false; userMenuOpen = false"
        >
          <LayoutGrid class="w-4 h-4" />
        </button>

        <button
          type="button"
          class="px-2 py-1 rounded-md text-sm font-semibold tracking-tight hover:bg-white/10 transition flex items-center gap-1.5 whitespace-nowrap"
          @click="route.name === 'apps' ? goApps() : route.name === 'studio' ? goStudio() : openAction(activeRootMenu?.action_xml_id)"
        >
          <img src="/ladoo-icon.svg" alt="Ladoo" class="w-5 h-5 rounded object-cover" />
          <span v-if="route.name === 'apps'">应用中心 (Apps)</span>
          <span v-else-if="route.name === 'studio'">内核与模型工作室</span>
          <span v-else>{{ activeRootMenu?.name || 'Ladoo ERP' }}</span>
        </button>

        <!-- Submenus of active app -->
        <nav v-if="activeRootMenu?.children?.length && route.name === 'action'" class="hidden md:flex items-center gap-0.5 ml-2">
          <button
            v-for="child in activeRootMenu.children"
            :key="child.xml_id"
            type="button"
            class="px-2.5 py-1 rounded text-xs font-medium transition whitespace-nowrap"
            :class="currentActionXmlId === child.action_xml_id ? 'bg-white/20 text-white' : 'text-white/80 hover:text-white hover:bg-white/10'"
            @click="openAction(child.action_xml_id)"
          >
            {{ child.name }}
          </button>
        </nav>

        <!-- Quick shortcuts when on top-level non-submenu apps -->
        <nav v-else class="hidden lg:flex items-center gap-0.5 ml-2">
          <button
            v-for="root in store.session?.menus || []"
            :key="root.xml_id"
            type="button"
            class="px-2.5 py-1 rounded text-xs font-medium transition whitespace-nowrap"
            :class="currentActionXmlId === root.action_xml_id && route.name === 'action' ? 'bg-white/20 text-white' : 'text-white/80 hover:text-white hover:bg-white/10'"
            @click="openAction(root.action_xml_id)"
          >
            {{ root.name }}
          </button>
          <button
            type="button"
            class="px-2.5 py-1 rounded text-xs font-medium transition whitespace-nowrap"
            :class="route.name === 'apps' ? 'bg-white/20 text-white' : 'text-white/80 hover:text-white hover:bg-white/10'"
            @click="goApps"
          >
            应用中心
          </button>
          <button
            type="button"
            class="px-2.5 py-1 rounded text-xs font-medium transition whitespace-nowrap"
            :class="route.name === 'studio' ? 'bg-white/20 text-white' : 'text-white/80 hover:text-white hover:bg-white/10'"
            @click="goStudio"
          >
            模型 &amp; RBAC
          </button>
        </nav>
      </div>

      <!-- Right: Kernel Status + Multi-Company Switcher + User -->
      <div class="flex items-center gap-2 shrink-0">
        <!-- Connection mode indicator -->
        <div
          class="hidden sm:flex items-center gap-1.5 px-2 py-1 rounded text-[11px] font-medium bg-black/20 text-white/90"
          :title="store.demoMode ? '当前运行在本地演示内核（启动 Laravel Go + Postgres 后自动切真接口）' : '已连接官方 Laravel Go + PostgreSQL 内核'"
        >
          <Radio class="w-3 h-3" :class="store.demoMode ? 'text-amber-300' : 'text-emerald-300'" />
          <span>{{ store.demoMode ? '演示内核' : 'Laravel Go + PG' }}</span>
        </div>

        <!-- Multi-Company Switcher -->
        <div class="relative">
          <button
            type="button"
            class="h-8 px-2.5 rounded-md bg-white/10 hover:bg-white/20 transition flex items-center gap-1.5 text-xs font-medium max-w-[210px]"
            @click="companyMenuOpen = !companyMenuOpen; userMenuOpen = false; drawerOpen = false"
          >
            <Building2 class="w-3.5 h-3.5 shrink-0 text-white/85" />
            <span class="truncate">{{ store.activeCompany?.name || '选择公司' }}</span>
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
            <div class="px-3 py-1.5 border-b border-slate-100 flex items-center justify-between">
              <span class="text-[11px] font-semibold text-slate-500 uppercase tracking-wider">多公司切换 (ir.rule 隔离)</span>
              <span class="text-[11px] text-slate-400">勾选启用范围</span>
            </div>
            <div
              v-for="comp in store.session?.companies || []"
              :key="comp.id"
              class="px-3 py-2 flex items-center justify-between gap-2 hover:bg-slate-50 transition"
            >
              <button
                type="button"
                class="flex items-center gap-2 text-left min-w-0 flex-1"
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
                class="w-5 h-5 rounded border flex items-center justify-center transition shrink-0"
                :class="store.session?.allowed_company_ids.includes(comp.id) ? 'bg-[#714B67] border-[#714B67] text-white' : 'border-slate-300 bg-white'"
                title="勾选允许查看该公司记录"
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
            class="h-8 pl-1.5 pr-2 rounded-md hover:bg-white/15 transition flex items-center gap-2 text-xs font-medium"
            @click="userMenuOpen = !userMenuOpen; companyMenuOpen = false; drawerOpen = false"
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
              <div class="text-[11px] text-slate-500 mt-0.5">@{{ store.session?.login }}</div>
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
              class="w-full px-3 py-2 text-left text-xs text-rose-600 hover:bg-rose-50 flex items-center gap-2 transition mt-1"
              @click="handleLogout"
            >
              <LogOut class="w-3.5 h-3.5" />
              退出登录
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
              <h2 class="text-lg font-semibold text-white tracking-tight">Ladoo 应用启动器</h2>
              <p class="text-xs text-slate-400 mt-0.5">Laravel for Go (github.com/laravel/go) × Odoo 模块化内核</p>
            </div>
          </div>
          <button
            type="button"
            class="px-3 py-1.5 rounded-md bg-white/10 hover:bg-white/20 text-xs text-white transition"
            @click="drawerOpen = false"
          >
            关闭 (Esc)
          </button>
        </div>

        <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-4">
          <button
            v-for="root in store.session?.menus || []"
            :key="root.xml_id"
            type="button"
            class="group p-4 rounded-xl bg-white/5 hover:bg-white/12 border border-white/10 transition flex flex-col items-center gap-3 text-center"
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
            class="group p-4 rounded-xl bg-white/5 hover:bg-white/12 border border-white/10 transition flex flex-col items-center gap-3 text-center"
            @click="goApps"
          >
            <div class="w-12 h-12 rounded-xl bg-[#714B67] flex items-center justify-center shadow-lg transition group-hover:scale-105">
              <Boxes class="w-6 h-6 text-white" />
            </div>
            <span class="text-sm font-medium text-white">应用中心 (Apps)</span>
          </button>

          <!-- Kernel & Model Studio -->
          <button
            type="button"
            class="group p-4 rounded-xl bg-white/5 hover:bg-white/12 border border-white/10 transition flex flex-col items-center gap-3 text-center"
            @click="goStudio"
          >
            <div class="w-12 h-12 rounded-xl bg-[#017E84] flex items-center justify-center shadow-lg transition group-hover:scale-105">
              <Database class="w-6 h-6 text-white" />
            </div>
            <span class="text-sm font-medium text-white">模型 &amp; RBAC</span>
          </button>
        </div>
      </div>
    </div>
  </header>
</template>
