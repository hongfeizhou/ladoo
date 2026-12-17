<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { Boxes, CheckCircle2, Download, RefreshCw, Trash2, GitBranch, Tag, ShieldCheck, Puzzle } from 'lucide-vue-next'
import { odooApi } from '@/api/client'
import { useSessionStore } from '@/stores/session'
import { useI18n } from '@/i18n'
import type { ModuleInfo } from '@/types/odoo'

const store = useSessionStore()
const { t } = useI18n()
const modules = ref<ModuleInfo[]>([])
const busyModule = ref<string | null>(null)
const reloading = ref(false)
const notice = ref('')
const sourceFilter = ref<'all' | 'official' | 'community'>('all')
const activeTag = ref<string>('')

const allTags = computed(() => {
  const set = new Set<string>()
  for (const m of modules.value) {
    for (const t of m.tags || []) set.add(t)
  }
  return Array.from(set).sort()
})

const filteredModules = computed(() => {
  return modules.value.filter((m) => {
    const src = m.source || 'official'
    if (sourceFilter.value !== 'all' && src !== sourceFilter.value) return false
    if (activeTag.value && !(m.tags || []).includes(activeTag.value)) return false
    return true
  })
})

async function loadModules() {
  modules.value = await odooApi.listModules()
}

async function handleReloadPaths() {
  reloading.value = true
  notice.value = ''
  try {
    modules.value = await odooApi.reloadModules()
    notice.value = '已重新扫描 LADOO_ADDONS_PATHS 配置目录并同步最新声明式模块清单。'
  } catch (err: any) {
    notice.value = err?.message || '扫描模块目录失败'
  } finally {
    reloading.value = false
  }
}

async function handleInstall(name: string) {
  busyModule.value = name
  notice.value = ''
  try {
    await odooApi.installModule(name)
    await loadModules()
    await store.loadSession()
    notice.value = `模块 ${name} 已按 DAG 依赖拓扑安装完成，菜单、字段与视图已热加载。`
  } catch (err: any) {
    notice.value = err?.message || '安装失败'
  } finally {
    busyModule.value = null
  }
}

async function handleUpgrade(name: string) {
  busyModule.value = name
  try {
    await odooApi.upgradeModule(name)
    await loadModules()
    notice.value = `模块 ${name} 元数据与视图已重新同步。`
  } finally {
    busyModule.value = null
  }
}

async function handleUninstall(name: string) {
  busyModule.value = name
  try {
    await odooApi.uninstallModule(name)
    await loadModules()
    await store.loadSession()
    notice.value = `模块 ${name} 已卸载，顶栏菜单与注册表已自动更新。`
  } catch (err: any) {
    notice.value = err?.message || '卸载失败'
  } finally {
    busyModule.value = null
  }
}

onMounted(loadModules)
watch(() => store.langVersion, loadModules)
</script>

<template>
  <div class="max-w-6xl mx-auto p-6">
    <div class="flex flex-wrap items-center justify-between gap-4 mb-5">
      <div>
        <h1 class="text-xl font-bold text-slate-900 tracking-tight">{{ t('ui.apps_title') }}</h1>
        <p class="text-xs text-slate-500 mt-1">
          {{ t('ui.apps_subtitle') }}
        </p>
      </div>

      <!-- Right: Reload disk paths + Source filter tabs -->
      <div class="flex flex-wrap items-center gap-2">
        <button
          type="button"
          :disabled="reloading"
          class="h-9 px-3 rounded-lg border border-slate-200 bg-white hover:bg-slate-50 text-slate-700 text-xs font-medium inline-flex items-center gap-1.5 transition cursor-pointer"
          @click="handleReloadPaths"
        >
          <RefreshCw class="w-3.5 h-3.5" :class="{ 'animate-spin': reloading }" />
          {{ t('ui.reload_modules') }}
        </button>

        <div class="inline-flex rounded-lg border border-slate-200 bg-white p-1 text-xs">
          <button
            type="button"
            class="px-3 py-1.5 rounded-md font-medium transition cursor-pointer"
            :class="sourceFilter === 'all' ? 'bg-[#714B67] text-white' : 'text-slate-600 hover:text-slate-900'"
            @click="sourceFilter = 'all'"
          >
            {{ t('ui.all_modules') }} ({{ modules.length }})
          </button>
          <button
            type="button"
            class="px-3 py-1.5 rounded-md font-medium inline-flex items-center gap-1 transition cursor-pointer"
            :class="sourceFilter === 'official' ? 'bg-[#714B67] text-white' : 'text-slate-600 hover:text-slate-900'"
            @click="sourceFilter = 'official'"
          >
            <ShieldCheck class="w-3.5 h-3.5" />
            {{ t('ui.official_modules') }}
          </button>
          <button
            type="button"
            class="px-3 py-1.5 rounded-md font-medium inline-flex items-center gap-1 transition cursor-pointer"
            :class="sourceFilter === 'community' ? 'bg-[#017E84] text-white' : 'text-slate-600 hover:text-slate-900'"
            @click="sourceFilter = 'community'"
          >
            <Puzzle class="w-3.5 h-3.5" />
            {{ t('ui.community_modules') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Tag filter bar -->
    <div v-if="allTags.length > 0" class="flex flex-wrap items-center gap-1.5 mb-5">
      <span class="inline-flex items-center gap-1 text-[11px] font-medium text-slate-500 mr-1">
        <Tag class="w-3 h-3" />
        Tags:
      </span>
      <button
        type="button"
        class="px-2.5 py-1 rounded-full text-[11px] font-medium border transition cursor-pointer"
        :class="!activeTag ? 'bg-slate-800 text-white border-slate-800' : 'bg-white text-slate-600 border-slate-200 hover:border-slate-300'"
        @click="activeTag = ''"
      >
        {{ t('ui.all_modules') }}
      </button>
      <button
        v-for="tag in allTags"
        :key="tag"
        type="button"
        class="px-2.5 py-1 rounded-full text-[11px] font-mono border transition cursor-pointer"
        :class="activeTag === tag ? 'bg-[#714B67] text-white border-[#714B67]' : 'bg-white text-slate-600 border-slate-200 hover:border-[#714B67]/40'"
        @click="activeTag = activeTag === tag ? '' : tag"
      >
        #{{ tag }}
      </button>
    </div>

    <div
      v-if="notice"
      class="mb-5 px-4 py-2.5 rounded-lg bg-[#017E84]/10 border border-[#017E84]/25 text-[#01666B] text-xs font-medium"
    >
      {{ notice }}
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      <div
        v-for="mod in filteredModules"
        :key="mod.name"
        class="bg-white border border-[#E2E6EC] rounded-lg p-5 flex flex-col justify-between shadow-2xs hover:border-[#714B67]/40 transition"
      >
        <div>
          <div class="flex items-start justify-between gap-3">
            <div class="flex items-center gap-3">
              <div
                class="w-11 h-11 rounded-lg flex items-center justify-center text-white shrink-0"
                :style="{ backgroundColor: mod.color || '#714B67' }"
              >
                <Boxes class="w-5 h-5" />
              </div>
              <div>
                <div class="flex items-center gap-1.5 flex-wrap">
                  <h3 class="text-sm font-bold text-slate-900">{{ mod.title }}</h3>
                </div>
                <div class="flex items-center gap-1.5 mt-0.5 text-[11px] text-slate-500 font-mono">
                  <span>{{ mod.name }}</span>
                  <span>v{{ mod.version }}</span>
                  <span
                    class="px-1.5 py-0.2 rounded text-[10px] font-sans font-semibold"
                    :class="(mod.source || 'official') === 'official' ? 'bg-[#714B67]/10 text-[#714B67]' : 'bg-[#017E84]/12 text-[#017E84]'"
                  >
                    {{ (mod.source || 'official') === 'official' ? t('ui.official_modules') : t('ui.community_modules') }}
                  </span>
                </div>
              </div>
            </div>

            <span
              class="px-2 py-0.5 rounded-full text-[11px] font-medium border shrink-0"
              :class="mod.state === 'installed' ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-600 border-slate-200'"
            >
              {{ mod.state === 'installed' ? t('ui.installed') : t('ui.uninstalled') }}
            </span>
          </div>

          <p class="text-xs text-slate-600 leading-relaxed mt-4">{{ mod.summary }}</p>

          <!-- Module Tags -->
          <div v-if="mod.tags?.length" class="mt-3 flex flex-wrap gap-1">
            <button
              v-for="tag in mod.tags"
              :key="tag"
              type="button"
              class="px-1.5 py-0.5 rounded bg-slate-50 hover:bg-[#714B67]/10 border border-slate-200 text-[10px] font-mono text-slate-600 hover:text-[#714B67] transition cursor-pointer"
              @click="activeTag = tag"
            >
              #{{ tag }}
            </button>
          </div>

          <div class="mt-3.5 flex flex-wrap items-center gap-2 text-[11px] text-slate-500">
            <span class="px-2 py-0.5 rounded bg-slate-100">{{ mod.model_count }} models</span>
            <span class="px-2 py-0.5 rounded bg-slate-100">{{ mod.view_count }} views</span>
            <span class="px-2 py-0.5 rounded bg-slate-100">{{ mod.menu_count }} menus</span>
          </div>

          <div v-if="mod.depends?.length" class="mt-3 flex items-center gap-1.5 text-[11px] text-slate-500">
            <GitBranch class="w-3.5 h-3.5 text-slate-400" />
            <span>Depends:</span>
            <span
              v-for="dep in mod.depends"
              :key="dep"
              class="px-1.5 py-0.5 rounded bg-[#714B67]/10 text-[#714B67] font-mono text-[10px]"
            >
              {{ dep }}
            </span>
          </div>
        </div>

        <div class="mt-5 pt-4 border-t border-slate-100 flex items-center justify-between gap-2">
          <template v-if="mod.state === 'installed'">
            <button
              type="button"
              :disabled="busyModule === mod.name"
              class="h-8 px-3 rounded-md bg-slate-100 hover:bg-slate-200 text-slate-700 text-xs font-medium inline-flex items-center gap-1.5 transition cursor-pointer"
              @click="handleUpgrade(mod.name)"
            >
              <RefreshCw class="w-3.5 h-3.5" :class="{ 'animate-spin': busyModule === mod.name }" />
              {{ t('ui.upgrade') }}
            </button>

            <button
              v-if="mod.name !== 'base'"
              type="button"
              :disabled="busyModule === mod.name"
              class="h-8 px-3 rounded-md border border-rose-200 hover:bg-rose-50 text-rose-600 text-xs font-medium inline-flex items-center gap-1.5 transition cursor-pointer"
              @click="handleUninstall(mod.name)"
            >
              <Trash2 class="w-3.5 h-3.5" />
              {{ t('ui.uninstall') }}
            </button>
            <span v-else class="inline-flex items-center gap-1 text-[11px] text-slate-400">
              <CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />
              Core
            </span>
          </template>

          <button
            v-else
            type="button"
            :disabled="busyModule === mod.name"
            class="w-full h-8 px-3 rounded-md bg-[#714B67] hover:bg-[#5B3B53] text-white text-xs font-medium inline-flex items-center justify-center gap-1.5 transition cursor-pointer"
            @click="handleInstall(mod.name)"
          >
            <Download class="w-3.5 h-3.5" />
            {{ t('ui.install') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
