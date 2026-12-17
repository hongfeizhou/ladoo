<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Database, Shield, Lock, Plus, ExternalLink } from 'lucide-vue-next'
import { odooApi } from '@/api/client'
import { useSessionStore } from '@/stores/session'
import type { AccessRuleSpec, ModelSpec, RecordRuleSpec } from '@/types/odoo'

const router = useRouter()
const store = useSessionStore()

const activeTab = ref<'models' | 'acls' | 'rules'>('models')
const models = ref<ModelSpec[]>([])
const acls = ref<AccessRuleSpec[]>([])
const rules = ref<RecordRuleSpec[]>([])
const showCreateModal = ref(false)
const createError = ref('')

const newModel = reactive({
  name: 'x_project_ticket',
  description: '项目工单 (自定义动态模型)',
  multi_company: true,
  fieldsText: 'name:char:标题\ncode:char:编号\npriority:char:优先级\namount:monetary:预算金额',
})

async function loadAll() {
  const [m, a, r] = await Promise.all([
    odooApi.listModels(),
    odooApi.listACLs(),
    odooApi.listRecordRules(),
  ])
  models.value = m
  acls.value = a
  rules.value = r
}

async function handleCreateDynamicModel() {
  createError.value = ''
  try {
    const fields = newModel.fieldsText
      .split('\n')
      .map((line) => line.trim())
      .filter(Boolean)
      .map((line) => {
        const [name, type = 'char', label] = line.split(':')
        return {
          name: name.trim(),
          type: type.trim() as any,
          label: (label || name).trim(),
          required: name.trim() === 'name',
          store: true,
          searchable: type.trim() === 'char',
        }
      })

    const created = await odooApi.createDynamicModel({
      name: newModel.name,
      description: newModel.description,
      multi_company: newModel.multi_company,
      fields,
    })
    showCreateModal.value = false
    await loadAll()
    await store.loadSession()
    // Open the newly created model directly if an action exists
    const act = store.session?.actions.find((a) => a.res_model === created.name)
    if (act) {
      router.push({ name: 'action', params: { actionXmlId: act.xml_id } })
    }
  } catch (err: any) {
    createError.value = err?.message || '创建动态模型失败'
  }
}

onMounted(loadAll)
</script>

<template>
  <div class="max-w-7xl mx-auto p-6">
    <div class="flex flex-wrap items-center justify-between gap-4 mb-6">
      <div>
        <h1 class="text-xl font-bold text-slate-900 tracking-tight">Odoo 内核元数据 &amp; RBAC 控制台</h1>
        <p class="text-xs text-slate-500 mt-1">
          实时查看 <code class="px-1 py-0.5 rounded bg-slate-100">ModelRegistry</code>、模型字段、<code class="px-1 py-0.5 rounded bg-slate-100">ir.model.access</code> 与 <code class="px-1 py-0.5 rounded bg-slate-100">ir.rule</code> 行级安全规则
        </p>
      </div>

      <button
        type="button"
        class="h-9 px-3.5 rounded-md bg-[#714B67] hover:bg-[#5B3B53] text-white text-xs font-medium inline-flex items-center gap-1.5 transition cursor-pointer"
        @click="showCreateModal = true"
      >
        <Plus class="w-4 h-4" />
        新建动态模型 (Studio x_*)
      </button>
    </div>

    <!-- Tabs -->
    <div class="flex items-center gap-1 border-b border-slate-200 mb-5">
      <button
        type="button"
        class="px-4 py-2.5 text-xs font-semibold border-b-2 -mb-px inline-flex items-center gap-1.5 transition cursor-pointer"
        :class="activeTab === 'models' ? 'border-[#714B67] text-[#714B67]' : 'border-transparent text-slate-500 hover:text-slate-800'"
        @click="activeTab = 'models'"
      >
        <Database class="w-3.5 h-3.5" />
        模型注册表 ({{ models.length }})
      </button>
      <button
        type="button"
        class="px-4 py-2.5 text-xs font-semibold border-b-2 -mb-px inline-flex items-center gap-1.5 transition cursor-pointer"
        :class="activeTab === 'acls' ? 'border-[#714B67] text-[#714B67]' : 'border-transparent text-slate-500 hover:text-slate-800'"
        @click="activeTab = 'acls'"
      >
        <Shield class="w-3.5 h-3.5" />
        模型 ACL 矩阵 ({{ acls.length }})
      </button>
      <button
        type="button"
        class="px-4 py-2.5 text-xs font-semibold border-b-2 -mb-px inline-flex items-center gap-1.5 transition cursor-pointer"
        :class="activeTab === 'rules' ? 'border-[#714B67] text-[#714B67]' : 'border-transparent text-slate-500 hover:text-slate-800'"
        @click="activeTab = 'rules'"
      >
        <Lock class="w-3.5 h-3.5" />
        行级记录规则 ir.rule ({{ rules.length }})
      </button>
    </div>

    <!-- Tab 1: Models -->
    <div v-if="activeTab === 'models'" class="grid grid-cols-1 md:grid-cols-2 gap-4">
      <div
        v-for="m in models"
        :key="m.name"
        class="bg-white border border-[#E2E6EC] rounded-lg p-4 shadow-2xs"
      >
        <div class="flex items-start justify-between gap-2 mb-3">
          <div>
            <div class="flex items-center gap-2">
              <h3 class="text-sm font-bold text-slate-900 font-mono">{{ m.name }}</h3>
              <span class="px-1.5 py-0.5 rounded bg-slate-100 text-[10px] font-mono text-slate-600">{{ m.table_name }}</span>
            </div>
            <p class="text-xs text-slate-500 mt-0.5">{{ m.description }}</p>
          </div>
          <div class="flex items-center gap-1.5">
            <span
              v-if="m.multi_company"
              class="px-2 py-0.5 rounded bg-[#017E84]/10 text-[#017E84] text-[10px] font-semibold"
            >
              多公司隔离
            </span>
            <button
              v-if="store.session?.actions.find((a) => a.res_model === m.name)"
              type="button"
              class="p-1 rounded hover:bg-slate-100 text-slate-500 hover:text-[#714B67] transition cursor-pointer"
              title="打开视图"
              @click="router.push({ name: 'action', params: { actionXmlId: store.session?.actions.find((a) => a.res_model === m.name)?.xml_id } })"
            >
              <ExternalLink class="w-3.5 h-3.5" />
            </button>
          </div>
        </div>

        <div class="flex flex-wrap gap-1.5">
          <span
            v-for="f in m.fields"
            :key="f.name"
            class="px-2 py-0.5 rounded border border-slate-200 bg-slate-50 text-[11px] font-mono text-slate-700"
          >
            {{ f.name }}<span class="text-slate-400">:{{ f.type }}</span>
          </span>
        </div>
      </div>
    </div>

    <!-- Tab 2: ACLs -->
    <div v-if="activeTab === 'acls'" class="bg-white border border-[#E2E6EC] rounded-lg overflow-hidden shadow-2xs">
      <table class="w-full text-left text-xs">
        <thead class="bg-slate-50 border-b border-slate-200 text-slate-600">
          <tr>
            <th class="px-4 py-2.5">模型</th>
            <th class="px-4 py-2.5">规则名称</th>
            <th class="px-4 py-2.5">权限组 XMLID</th>
            <th class="px-4 py-2.5 text-center">Read</th>
            <th class="px-4 py-2.5 text-center">Write</th>
            <th class="px-4 py-2.5 text-center">Create</th>
            <th class="px-4 py-2.5 text-center">Unlink</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="acl in acls" :key="acl.xml_id" class="hover:bg-slate-50/70">
            <td class="px-4 py-2.5 font-mono font-semibold text-slate-900">{{ acl.model }}</td>
            <td class="px-4 py-2.5 text-slate-700">{{ acl.name }}</td>
            <td class="px-4 py-2.5 font-mono text-slate-600">{{ acl.group_xml_id || '*' }}</td>
            <td class="px-4 py-2.5 text-center">{{ acl.perm_read ? '✓' : '—' }}</td>
            <td class="px-4 py-2.5 text-center">{{ acl.perm_write ? '✓' : '—' }}</td>
            <td class="px-4 py-2.5 text-center">{{ acl.perm_create ? '✓' : '—' }}</td>
            <td class="px-4 py-2.5 text-center">{{ acl.perm_unlink ? '✓' : '—' }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Tab 3: Record Rules -->
    <div v-if="activeTab === 'rules'" class="space-y-3">
      <div
        v-for="r in rules"
        :key="r.xml_id"
        class="bg-white border border-[#E2E6EC] rounded-lg p-4 shadow-2xs"
      >
        <div class="flex flex-wrap items-center justify-between gap-2 mb-2">
          <div class="flex items-center gap-2">
            <span class="font-mono text-xs font-bold text-[#714B67]">{{ r.model }}</span>
            <span class="text-sm font-semibold text-slate-900">{{ r.name }}</span>
          </div>
          <span class="px-2 py-0.5 rounded text-[11px] font-medium bg-amber-50 text-amber-700 border border-amber-200">
            {{ r.global ? 'Global Rule (AND)' : `Group: ${r.group_xml_id}` }}
          </span>
        </div>
        <pre class="p-3 rounded-md bg-[#1B1F24] text-emerald-300 text-xs font-mono overflow-x-auto">{{ JSON.stringify(r.domain_force) }}</pre>
      </div>
    </div>

    <!-- Create Dynamic Model Modal -->
    <div
      v-if="showCreateModal"
      class="fixed inset-0 bg-black/45 z-50 flex items-center justify-center p-4"
      @click.self="showCreateModal = false"
    >
      <div class="bg-white rounded-xl max-w-lg w-full p-6 shadow-2xl border border-slate-200">
        <h3 class="text-base font-bold text-slate-900">新建运行时动态模型 (PostgreSQL DDL + 视图自动生成)</h3>
        <p class="text-xs text-slate-500 mt-1">
          将在 PostgreSQL 中自动建表并注册到实时 <code class="font-mono">ModelRegistry</code>，立即生成 List &amp; Form 视图。
        </p>

        <div v-if="createError" class="mt-3 p-2.5 rounded bg-rose-50 text-rose-700 text-xs">
          {{ createError }}
        </div>

        <div class="space-y-3.5 mt-4">
          <div>
            <label class="block text-xs font-medium text-slate-700 mb-1">技术名 (自动以 x_ 开头)</label>
            <input v-model="newModel.name" type="text" class="w-full h-9 px-3 rounded-md border border-slate-300 text-xs font-mono" />
          </div>
          <div>
            <label class="block text-xs font-medium text-slate-700 mb-1">显示名称</label>
            <input v-model="newModel.description" type="text" class="w-full h-9 px-3 rounded-md border border-slate-300 text-xs" />
          </div>
          <label class="inline-flex items-center gap-2 text-xs text-slate-700">
            <input v-model="newModel.multi_company" type="checkbox" class="accent-[#714B67]" />
            启用多公司隔离 (company_id)
          </label>
          <div>
            <label class="block text-xs font-medium text-slate-700 mb-1">字段定义 (每行格式: name:type:label)</label>
            <textarea v-model="newModel.fieldsText" rows="4" class="w-full p-2.5 rounded-md border border-slate-300 text-xs font-mono" />
          </div>
        </div>

        <div class="mt-5 flex justify-end gap-2">
          <button
            type="button"
            class="h-8 px-3 rounded-md border border-slate-300 text-xs text-slate-700 hover:bg-slate-50 cursor-pointer"
            @click="showCreateModal = false"
          >
            取消
          </button>
          <button
            type="button"
            class="h-8 px-4 rounded-md bg-[#714B67] hover:bg-[#5B3B53] text-white text-xs font-medium cursor-pointer"
            @click="handleCreateDynamicModel"
          >
            创建并打开视图
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
