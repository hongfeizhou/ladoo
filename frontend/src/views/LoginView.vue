<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Layers, ShieldCheck, Radio, ArrowRight } from 'lucide-vue-next'
import { useSessionStore } from '@/stores/session'

const router = useRouter()
const store = useSessionStore()

const loginName = ref('admin')
const password = ref('admin123')
const errorMsg = ref('')
const submitting = ref(false)

onMounted(async () => {
  await store.probeBackend()
})

async function submit(forceDemo = false) {
  submitting.value = true
  errorMsg.value = ''
  try {
    await store.login(loginName.value.trim(), password.value, forceDemo)
    const firstAction = store.session?.actions.find((a) => a.xml_id === 'crm.action_pipeline')?.xml_id || 'base.action_partner'
    await router.push({ name: 'action', params: { actionXmlId: firstAction } })
  } catch (err: any) {
    errorMsg.value = err?.message || '登录失败'
  } finally {
    submitting.value = false
  }
}

function quickFill(user: 'admin' | 'demo') {
  if (user === 'admin') {
    loginName.value = 'admin'
    password.value = 'admin123'
  } else {
    loginName.value = 'demo'
    password.value = 'demo123'
  }
}
</script>

<template>
  <div class="min-h-screen grid grid-cols-1 lg:grid-cols-12 bg-[#F6F7F9]">
    <!-- Left Architectural Brand Panel -->
    <div class="lg:col-span-5 bg-[#1B1F24] text-white p-10 flex flex-col justify-between">
      <div>
        <div class="inline-flex items-center gap-3">
          <img src="/ladoo-icon.svg" alt="Ladoo" class="w-10 h-10 rounded-xl shadow-md object-cover" />
          <div>
            <div class="text-base font-bold tracking-tight">Ladoo ERP</div>
            <div class="text-[11px] text-slate-400">Laravel for Go × Odoo · PostgreSQL · Vue 3</div>
          </div>
        </div>

        <h1 class="mt-12 text-3xl font-bold tracking-tight leading-tight">
          Ladoo — Go 版 Odoo<br />模块化企业内核平台
        </h1>
        <p class="mt-4 text-sm text-slate-400 leading-relaxed max-w-md">
          基于官方 Laravel for Go (go.laravel.com) 与 PostgreSQL 构建：原生 net/http + database/sql、DAG 模块插件引擎、动态元数据视图、双层 RBAC/ir.rule 与 Durable Workflows 持久审批流。
        </p>

        <div class="mt-10 space-y-3.5 text-xs text-slate-300">
          <div class="flex items-start gap-2.5">
            <ShieldCheck class="w-4 h-4 text-[#017E84] shrink-0 mt-0.5" />
            <span><strong class="text-white">双层权限守卫：</strong>ir.model.access 模型矩阵 + ir.rule 行级 Domain 过滤</span>
          </div>
          <div class="flex items-start gap-2.5">
            <ShieldCheck class="w-4 h-4 text-[#017E84] shrink-0 mt-0.5" />
            <span><strong class="text-white">动态视图引擎：</strong>同一套 Model 元数据自动驱动 Kanban 拖拽 / List / Form + Chatter</span>
          </div>
          <div class="flex items-start gap-2.5">
            <ShieldCheck class="w-4 h-4 text-[#017E84] shrink-0 mt-0.5" />
            <span><strong class="text-white">运行时 Studio：</strong>动态创建 PostgreSQL 表并热注册至 ModelRegistry</span>
          </div>
        </div>
      </div>

      <div class="pt-8 border-t border-white/10 text-[11px] text-slate-400 flex items-center justify-between">
        <span>Backend: github.com/laravel/go (v0.4.0) + PG</span>
        <span>Port: :8069</span>
      </div>
    </div>

    <!-- Right Login Form -->
    <div class="lg:col-span-7 flex items-center justify-center p-6 sm:p-12">
      <div class="w-full max-w-md bg-white border border-[#E2E6EC] rounded-xl p-8 shadow-sm">
        <div class="flex items-center justify-between mb-6">
          <div>
            <h2 class="text-lg font-bold text-slate-900">登录工作台</h2>
            <p class="text-xs text-slate-500 mt-0.5">选择账号进入 Ladoo Web Client</p>
          </div>

          <span
            class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-[11px] font-medium border"
            :class="store.backendOnline ? 'bg-emerald-50 text-emerald-700 border-emerald-200' : 'bg-amber-50 text-amber-700 border-amber-200'"
          >
            <Radio class="w-3 h-3" />
            {{ store.backendOnline === null ? '检测中...' : store.backendOnline ? 'Laravel Go 在线' : '后端离线' }}
          </span>
        </div>

        <div v-if="errorMsg" class="mb-4 p-3 rounded-lg bg-rose-50 border border-rose-200 text-rose-700 text-xs">
          {{ errorMsg }}
        </div>

        <form class="space-y-4" @submit.prevent="submit(!store.backendOnline)">
          <div>
            <label class="block text-xs font-medium text-slate-700 mb-1.5">登录账号 (res.users.login)</label>
            <input
              v-model="loginName"
              type="text"
              required
              class="w-full h-10 px-3 rounded-lg border border-slate-300 focus:border-[#714B67] focus:ring-2 focus:ring-[#714B67]/15 focus:outline-none text-sm"
            />
          </div>

          <div>
            <label class="block text-xs font-medium text-slate-700 mb-1.5">密码</label>
            <input
              v-model="password"
              type="password"
              required
              class="w-full h-10 px-3 rounded-lg border border-slate-300 focus:border-[#714B67] focus:ring-2 focus:ring-[#714B67]/15 focus:outline-none text-sm"
            />
          </div>

          <!-- Quick Demo Account Switcher -->
          <div class="grid grid-cols-2 gap-2 pt-1">
            <button
              type="button"
              class="p-2.5 rounded-lg border text-left transition cursor-pointer"
              :class="loginName === 'admin' ? 'border-[#714B67] bg-[#714B67]/5' : 'border-slate-200 hover:bg-slate-50'"
              @click="quickFill('admin')"
            >
              <div class="text-xs font-semibold text-slate-800">admin / admin123</div>
              <div class="text-[11px] text-slate-500 mt-0.5">超级管理员 · 双公司权限</div>
            </button>
            <button
              type="button"
              class="p-2.5 rounded-lg border text-left transition cursor-pointer"
              :class="loginName === 'demo' ? 'border-[#714B67] bg-[#714B67]/5' : 'border-slate-200 hover:bg-slate-50'"
              @click="quickFill('demo')"
            >
              <div class="text-xs font-semibold text-slate-800">demo / demo123</div>
              <div class="text-[11px] text-slate-500 mt-0.5">普通员工 · 仅华南分公司</div>
            </button>
          </div>

          <div class="pt-2 space-y-2.5">
            <button
              v-if="store.backendOnline"
              type="submit"
              :disabled="submitting"
              class="w-full h-10 rounded-lg bg-[#714B67] hover:bg-[#5B3B53] disabled:opacity-60 text-white text-sm font-medium inline-flex items-center justify-center gap-2 transition cursor-pointer"
            >
              登录 Laravel Go 后端
              <ArrowRight class="w-4 h-4" />
            </button>

            <button
              type="button"
              :disabled="submitting"
              class="w-full h-10 rounded-lg text-sm font-medium inline-flex items-center justify-center gap-2 transition cursor-pointer"
              :class="store.backendOnline ? 'border border-slate-300 bg-white hover:bg-slate-50 text-slate-700' : 'bg-[#714B67] hover:bg-[#5B3B53] text-white'"
              @click="submit(true)"
            >
              {{ store.backendOnline ? '使用本地演示内核预览' : '进入演示内核立即体验 (后端未启动)' }}
              <ArrowRight class="w-4 h-4" />
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>
