<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Boxes, CheckCircle2, Download, RefreshCw, Trash2, GitBranch } from 'lucide-vue-next'
import { odooApi } from '@/api/client'
import { useSessionStore } from '@/stores/session'
import type { ModuleInfo } from '@/types/odoo'

const store = useSessionStore()
const modules = ref<ModuleInfo[]>([])
const busyModule = ref<string | null>(null)
const notice = ref('')

async function loadModules() {
  modules.value = await odooApi.listModules()
}

async function handleInstall(name: string) {
  busyModule.value = name
  notice.value = ''
  try {
    await odooApi.installModule(name)
    await loadModules()
    await store.loadSession()
    notice.value = `模块 ${name} 已按 DAG 依赖拓扑安装完成，菜单与模型已热加载。`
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
    notice.value = `模块 ${name} 已卸载，顶栏菜单已自动更新。`
  } catch (err: any) {
    notice.value = err?.message || '卸载失败'
  } finally {
    busyModule.value = null
  }
}

onMounted(loadModules)
</script>

<template>
  <div class="max-w-6xl mx-auto p-6">
    <div class="flex flex-wrap items-center justify-between gap-4 mb-6">
      <div>
        <h1 class="text-xl font-bold text-slate-900 tracking-tight">应用中心 (Apps / 模块插件引擎)</h1>
        <p class="text-xs text-slate-500 mt-1">
          支持 Kahn 拓扑排序依赖解析、在线安装/升级/卸载与元数据热重载（对应后端 <code class="px-1 py-0.5 rounded bg-slate-100 text-slate-700">odoo/module</code>）
        </p>
      </div>
    </div>

    <div
      v-if="notice"
      class="mb-5 px-4 py-2.5 rounded-lg bg-[#017E84]/10 border border-[#017E84]/25 text-[#01666B] text-xs font-medium"
    >
      {{ notice }}
    </div>

    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-4">
      <div
        v-for="mod in modules"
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
                <h3 class="text-sm font-bold text-slate-900">{{ mod.title }}</h3>
                <div class="flex items-center gap-2 mt-0.5 text-[11px] text-slate-500 font-mono">
                  <span>{{ mod.name }}</span>
                  <span>v{{ mod.version }}</span>
                </div>
              </div>
            </div>

            <span
              class="px-2 py-0.5 rounded-full text-[11px] font-medium border shrink-0"
              :class="mod.state === 'installed' ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-slate-100 text-slate-600 border-slate-200'"
            >
              {{ mod.state === 'installed' ? '已安装' : '未安装' }}
            </span>
          </div>

          <p class="text-xs text-slate-600 leading-relaxed mt-4">{{ mod.summary }}</p>

          <div class="mt-4 flex flex-wrap items-center gap-2 text-[11px] text-slate-500">
            <span class="px-2 py-0.5 rounded bg-slate-100">{{ mod.model_count }} 模型</span>
            <span class="px-2 py-0.5 rounded bg-slate-100">{{ mod.view_count }} 视图</span>
            <span class="px-2 py-0.5 rounded bg-slate-100">{{ mod.menu_count }} 菜单</span>
          </div>

          <div v-if="mod.depends?.length" class="mt-3 flex items-center gap-1.5 text-[11px] text-slate-500">
            <GitBranch class="w-3.5 h-3.5 text-slate-400" />
            <span>依赖:</span>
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
              升级同步
            </button>

            <button
              v-if="mod.name !== 'base'"
              type="button"
              :disabled="busyModule === mod.name"
              class="h-8 px-3 rounded-md border border-rose-200 hover:bg-rose-50 text-rose-600 text-xs font-medium inline-flex items-center gap-1.5 transition cursor-pointer"
              @click="handleUninstall(mod.name)"
            >
              <Trash2 class="w-3.5 h-3.5" />
              卸载
            </button>
            <span v-else class="inline-flex items-center gap-1 text-[11px] text-slate-400">
              <CheckCircle2 class="w-3.5 h-3.5 text-emerald-600" />
              核心内核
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
            立即安装
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
