<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { Save, RotateCcw, Trash2, Send, MessageSquare, Bell, Workflow, CheckCircle2, XCircle } from 'lucide-vue-next'
import type { FieldSpec, MailMessage, StateAction, ViewBundle } from '@/types/odoo'
import { useSessionStore } from '@/stores/session'
import { useI18n } from '@/i18n'
import { odooApi } from '@/api/client'
import One2ManyOrderLines from './One2ManyOrderLines.vue'

const props = defineProps<{
  bundle: ViewBundle
  record: Record<string, any> | null
  saving?: boolean
}>()

const emit = defineEmits<{
  (e: 'save', vals: Record<string, any>): void
  (e: 'cancel'): void
  (e: 'delete', id: number): void
  (e: 'workflow', method: string): void
  (e: 'refresh'): void
}>()

const store = useSessionStore()
const { t } = useI18n()
const form = reactive<Record<string, any>>({})
const activeTab = ref(0)
const messages = ref<MailMessage[]>([])
const newNote = ref('')
const postingNote = ref(false)
const approvalBusy = ref(false)
const approvalBanner = ref('')

const isNew = computed(() => !props.record?.id)
const arch = computed(() => props.bundle.views.form?.arch || {})
const titleField = computed(() => arch.value.title_field || props.bundle.rec_name || 'name')
const subtitleField = computed(() => arch.value.subtitle_field || '')
const statusbarField = computed(() => arch.value.statusbar || props.bundle.state_field || '')

const statusOptions = computed(() => {
  if (!statusbarField.value) return []
  return props.bundle.fields[statusbarField.value]?.selection || []
})

const visibleWorkflowActions = computed<StateAction[]>(() => {
  if (isNew.value || !props.bundle.workflow?.length || !props.bundle.state_field) return []
  const currState = String(form[props.bundle.state_field] ?? '')
  return props.bundle.workflow.filter(
    (w) => !w.from_states?.length || w.from_states.includes(currState),
  )
})

const groups = computed<Array<{ title: string; fields: string[] }>>(() => {
  if (arch.value.groups?.length) return arch.value.groups
  const all = props.bundle.field_list.filter((f) => f.name !== 'id' && f.name !== titleField.value).map((f) => f.name)
  return [{ title: '字段详情', fields: all }]
})

const tabs = computed<Array<{ title: string; fields: string[] }>>(() => arch.value.tabs || [])
const one2manyConfig = computed(() => arch.value.one2many || null)
const totalFields = computed<string[]>(() => arch.value.totals || [])
const showChatter = computed(() => Boolean(arch.value.chatter) && !isNew.value)
const supportsDurableApproval = computed(() => !isNew.value && (props.bundle.model === 'crm.lead' || props.bundle.model === 'sale.order'))

function hydrateForm() {
  Object.keys(form).forEach((k) => delete form[k])
  for (const f of props.bundle.field_list) {
    if (props.record && props.record[f.name] !== undefined) {
      form[f.name] = f.type === 'json' && typeof props.record[f.name] !== 'string'
        ? JSON.stringify(props.record[f.name], null, 2)
        : props.record[f.name]
    } else if (f.default !== undefined) {
      form[f.name] = f.default
    } else if (f.name === 'company_id' && props.bundle.multi_company) {
      form[f.name] = store.session?.company_id || 1
    } else {
      form[f.name] = f.type === 'boolean' ? false : f.type === 'integer' || f.type === 'monetary' || f.type === 'float' ? 0 : ''
    }
  }
}

async function loadMessages() {
  if (!showChatter.value || !props.record?.id) {
    messages.value = []
    return
  }
  try {
    messages.value = await odooApi.listMessages(props.bundle.model, Number(props.record.id))
  } catch {
    messages.value = []
  }
}

watch(
  () => [props.record, props.bundle.model],
  () => {
    hydrateForm()
    loadMessages()
  },
  { immediate: true },
)

function handleSave() {
  const payload: Record<string, any> = {}
  for (const f of props.bundle.field_list) {
    if (f.name === 'id' || f.readonly || !f.store) continue
    let val = form[f.name]
    if (f.type === 'integer' || f.type === 'many2one') {
      val = val === '' || val === null ? null : Number(val)
    } else if (f.type === 'float' || f.type === 'monetary') {
      val = val === '' || val === null ? 0 : Number(val)
    } else if (f.type === 'json' && typeof val === 'string') {
      try {
        val = JSON.parse(val)
      } catch {
        // keep string if invalid JSON
      }
    }
    payload[f.name] = val
  }
  emit('save', payload)
}

async function submitNote() {
  if (!newNote.value.trim() || !props.record?.id) return
  postingNote.value = true
  try {
    await odooApi.postMessage(props.bundle.model, Number(props.record.id), newNote.value.trim(), 'comment')
    newNote.value = ''
    await loadMessages()
  } finally {
    postingNote.value = false
  }
}

async function handleStartApproval() {
  if (!props.record?.id) return
  approvalBusy.value = true
  approvalBanner.value = ''
  try {
    if (props.bundle.model === 'sale.order') {
      await odooApi.startSaleApproval(Number(props.record.id))
      approvalBanner.value = '已启动销售订单持久化审批流（Laravel Go Durable Workflow，重启不丢失状态）。'
    } else {
      await odooApi.startLeadApproval(Number(props.record.id))
      approvalBanner.value = '已启动商机持久化审批流（Laravel Go Durable Workflow，重启不丢失状态）。'
    }
    await loadMessages()
  } catch (err: any) {
    approvalBanner.value = err?.message || '发起审批失败'
  } finally {
    approvalBusy.value = false
  }
}

async function handleDecideApproval(approved: boolean) {
  if (!props.record?.id) return
  approvalBusy.value = true
  approvalBanner.value = ''
  try {
    if (props.bundle.model === 'sale.order') {
      await odooApi.decideSaleApproval(Number(props.record.id), approved, approved ? '批准报价并确认订单' : '请核对折扣与税率')
      approvalBanner.value = approved ? '订单审批已通过，Durable Workflow 已自动确认订单 [sale]。' : '订单审批已驳回并记录到 Chatter。'
    } else {
      await odooApi.decideLeadApproval(Number(props.record.id), approved, approved ? '同意签约立项' : '需补充报价利润测算')
      approvalBanner.value = approved ? '审批已通过，Durable Workflow 已自动流转商机至赢单。' : '审批已驳回并记录到 Chatter。'
    }
    await loadMessages()
    emit('refresh')
  } catch (err: any) {
    approvalBanner.value = err?.message || '审批决策失败'
  } finally {
    approvalBusy.value = false
  }
}

function fieldOf(name: string): FieldSpec | undefined {
  return props.bundle.fields[name]
}

function wfButtonClass(style?: string) {
  switch (style) {
    case 'primary':
      return 'bg-[#714B67] hover:bg-[#5B3B53] text-white border-transparent'
    case 'success':
      return 'bg-[#017E84] hover:bg-[#01666B] text-white border-transparent'
    case 'danger':
      return 'bg-white hover:bg-rose-50 text-rose-600 border-rose-200'
    default:
      return 'bg-white hover:bg-slate-50 text-slate-700 border-slate-300'
  }
}
</script>

<template>
  <div class="space-y-4">
    <!-- Odoo Form Header Bar: Save/Workflow buttons + Statusbar -->
    <div class="bg-white border border-[#E2E6EC] rounded-lg px-4 py-2.5 flex flex-wrap items-center justify-between gap-3">
      <div class="flex flex-wrap items-center gap-2">
        <button
          type="button"
          :disabled="saving"
          class="h-8 px-3 rounded-md bg-[#714B67] hover:bg-[#5B3B53] disabled:opacity-60 text-white text-xs font-medium flex items-center gap-1.5 transition cursor-pointer"
          @click="handleSave"
        >
          <Save class="w-3.5 h-3.5" />
          {{ saving ? t('ui.saving') : t('ui.save') }}
        </button>

        <button
          type="button"
          class="h-8 px-3 rounded-md bg-white hover:bg-slate-50 border border-slate-300 text-slate-700 text-xs font-medium flex items-center gap-1.5 transition cursor-pointer"
          @click="emit('cancel')"
        >
          <RotateCcw class="w-3.5 h-3.5" />
          {{ t('ui.back') }}
        </button>

        <button
          v-if="!isNew"
          type="button"
          class="h-8 px-2.5 rounded-md bg-white hover:bg-rose-50 border border-slate-200 hover:border-rose-200 text-rose-600 text-xs font-medium flex items-center gap-1 transition cursor-pointer"
          @click="emit('delete', Number(record?.id))"
        >
          <Trash2 class="w-3.5 h-3.5" />
          {{ t('ui.delete') }}
        </button>

        <!-- Workflow Action Buttons -->
        <template v-if="visibleWorkflowActions.length > 0">
          <div class="h-5 w-px bg-slate-200 mx-1" />
          <button
            v-for="act in visibleWorkflowActions"
            :key="act.name"
            type="button"
            class="h-8 px-3 rounded-md border text-xs font-medium transition active:scale-[0.98] cursor-pointer"
            :class="wfButtonClass(act.style)"
            @click="emit('workflow', act.name)"
          >
            {{ act.label }}
          </button>
        </template>
      </div>

      <!-- Odoo Statusbar -->
      <div v-if="statusOptions.length > 0" class="flex items-center overflow-x-auto">
        <div
          v-for="opt in statusOptions"
          :key="opt.key"
          class="odoo-arrow-step px-3.5 py-1.5 text-[11px] font-semibold transition whitespace-nowrap"
          :class="form[statusbarField] === opt.key ? 'bg-[#714B67] text-white' : 'bg-slate-100 text-slate-500'"
        >
          {{ opt.label }}
        </div>
      </div>
    </div>

    <!-- Laravel Go Durable Workflow Bar (for crm.lead & sale.order) -->
    <div
      v-if="supportsDurableApproval"
      class="bg-white border border-[#E2E6EC] rounded-lg px-4 py-2.5 flex flex-wrap items-center justify-between gap-3"
    >
      <div class="flex items-center gap-2 text-xs text-slate-700">
        <Workflow class="w-4 h-4 text-[#017E84]" />
        <span class="font-semibold">{{ t('ui.durable_workflow') }}</span>
        <span class="text-slate-400">(`go.laravel.com/workflow` · 72h)</span>
      </div>
      <div class="flex items-center gap-2">
        <button
          type="button"
          :disabled="approvalBusy"
          class="h-7 px-2.5 rounded-md bg-[#017E84] hover:bg-[#01666B] disabled:opacity-60 text-white text-xs font-medium transition cursor-pointer"
          @click="handleStartApproval"
        >
          {{ t('ui.start_approval') }}
        </button>
        <button
          type="button"
          :disabled="approvalBusy"
          class="h-7 px-2.5 rounded-md border border-emerald-200 bg-emerald-50 hover:bg-emerald-100 text-emerald-700 text-xs font-medium inline-flex items-center gap-1 transition cursor-pointer"
          @click="handleDecideApproval(true)"
        >
          <CheckCircle2 class="w-3.5 h-3.5" />
          {{ t('ui.approve') }}
        </button>
        <button
          type="button"
          :disabled="approvalBusy"
          class="h-7 px-2.5 rounded-md border border-rose-200 bg-rose-50 hover:bg-rose-100 text-rose-700 text-xs font-medium inline-flex items-center gap-1 transition cursor-pointer"
          @click="handleDecideApproval(false)"
        >
          <XCircle class="w-3.5 h-3.5" />
          {{ t('ui.reject') }}
        </button>
      </div>
      <div v-if="approvalBanner" class="w-full text-xs text-[#01666B] bg-[#017E84]/8 border border-[#017E84]/20 rounded px-3 py-1.5">
        {{ approvalBanner }}
      </div>
    </div>

    <!-- Main Form Sheet + Optional Chatter -->
    <div class="grid grid-cols-1 xl:grid-cols-12 gap-4 items-start">
      <div :class="showChatter ? 'xl:col-span-8' : 'xl:col-span-12'">
        <div class="bg-white border border-[#E2E6EC] rounded-lg p-6 shadow-xs">
          <!-- Title & Subtitle -->
          <div class="pb-5 mb-6 border-b border-slate-100">
            <label class="block text-[11px] font-semibold uppercase tracking-wider text-slate-400 mb-1">
              {{ fieldOf(titleField)?.label || '标题' }}
            </label>
            <input
              v-model="form[titleField]"
              type="text"
              placeholder="输入记录名称..."
              class="w-full text-2xl font-bold text-slate-900 placeholder:text-slate-300 border-b border-transparent hover:border-slate-200 focus:border-[#714B67] focus:outline-none pb-1 transition"
            />
            <div v-if="subtitleField && fieldOf(subtitleField)" class="mt-2">
              <input
                v-model="form[subtitleField]"
                type="text"
                :placeholder="fieldOf(subtitleField)?.label"
                class="w-full max-w-md text-sm text-slate-600 placeholder:text-slate-300 border-b border-transparent hover:border-slate-200 focus:border-[#714B67] focus:outline-none pb-0.5 transition"
              />
            </div>
          </div>

          <!-- Two-column Field Groups -->
          <div class="grid grid-cols-1 md:grid-cols-2 gap-x-10 gap-y-6">
            <div v-for="grp in groups" :key="grp.title" class="space-y-3.5">
              <h4 class="text-xs font-semibold uppercase tracking-wider text-slate-400 border-b border-slate-100 pb-1.5">
                {{ grp.title }}
              </h4>

              <div
                v-for="fname in grp.fields"
                :key="fname"
                v-show="fieldOf(fname)"
                class="grid grid-cols-12 items-center gap-3"
              >
                <label class="col-span-4 text-xs font-medium text-slate-600">
                  {{ fieldOf(fname)?.label }}
                  <span v-if="fieldOf(fname)?.required" class="text-rose-500">*</span>
                </label>

                <div class="col-span-8">
                  <!-- Boolean -->
                  <label v-if="fieldOf(fname)?.type === 'boolean'" class="inline-flex items-center gap-2 cursor-pointer">
                    <input
                      v-model="form[fname]"
                      type="checkbox"
                      class="w-4 h-4 rounded border-slate-300 accent-[#714B67]"
                    />
                    <span class="text-xs text-slate-600">{{ form[fname] ? t('ui.enabled') : t('ui.disabled') }}</span>
                  </label>

                  <!-- Selection -->
                  <select
                    v-else-if="fieldOf(fname)?.type === 'selection'"
                    v-model="form[fname]"
                    class="w-full h-8 px-2.5 rounded-md border border-slate-300 focus:border-[#714B67] focus:outline-none text-xs bg-white text-slate-800"
                  >
                    <option v-for="opt in fieldOf(fname)?.selection || []" :key="opt.key" :value="opt.key">
                      {{ opt.label }}
                    </option>
                  </select>

                  <!-- Many2One (res.company) -->
                  <select
                    v-else-if="fieldOf(fname)?.type === 'many2one' && fieldOf(fname)?.relation === 'res.company'"
                    v-model.number="form[fname]"
                    class="w-full h-8 px-2.5 rounded-md border border-slate-300 focus:border-[#714B67] focus:outline-none text-xs bg-white text-slate-800"
                  >
                    <option v-for="c in store.session?.companies || []" :key="c.id" :value="c.id">
                      {{ c.name }}
                    </option>
                  </select>

                  <!-- Number / Monetary -->
                  <input
                    v-else-if="['integer', 'float', 'monetary'].includes(fieldOf(fname)?.type || '')"
                    v-model.number="form[fname]"
                    type="number"
                    class="w-full h-8 px-2.5 rounded-md border border-slate-300 focus:border-[#714B67] focus:outline-none text-xs tabular-nums text-slate-800"
                  />

                  <!-- Default Text Input -->
                  <input
                    v-else
                    v-model="form[fname]"
                    type="text"
                    :readonly="fieldOf(fname)?.readonly"
                    class="w-full h-8 px-2.5 rounded-md border border-slate-300 focus:border-[#714B67] focus:outline-none text-xs text-slate-800 read-only:bg-slate-50 read-only:text-slate-500"
                  />
                </div>
              </div>
            </div>
          </div>

          <!-- One2Many Inline Subtable (e.g. sale.order.line inside sale.order) -->
          <One2ManyOrderLines
            v-if="one2manyConfig && !isNew"
            :title="one2manyConfig.title"
            :child-model="one2manyConfig.model"
            :inverse-field="one2manyConfig.inverse_field"
            :product-model="one2manyConfig.product_model"
            :parent-id="Number(record?.id)"
            :readonly="form.state === 'done' || form.state === 'cancel'"
            @changed="emit('refresh')"
          />

          <!-- Odoo Order Totals Summary Box -->
          <div v-if="totalFields.length > 0" class="mt-5 flex justify-end">
            <div class="w-full sm:w-72 rounded-lg bg-[#F8F9FB] border border-slate-200 p-4 space-y-2 text-xs">
              <div
                v-for="(tf, idx) in totalFields"
                :key="tf"
                class="flex items-center justify-between"
                :class="idx === totalFields.length - 1 ? 'pt-2 border-t border-slate-200 text-sm font-bold text-[#714B67]' : 'text-slate-600'"
              >
                <span>{{ fieldOf(tf)?.label || tf }}</span>
                <span class="tabular-nums">
                  ¥ {{ Number(form[tf] || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 }) }}
                </span>
              </div>
            </div>
          </div>

          <!-- Notebook Tabs -->
          <div v-if="tabs.length > 0" class="mt-8 pt-4 border-t border-slate-200">
            <div class="flex items-center gap-1 border-b border-slate-200 mb-4">
              <button
                v-for="(tab, idx) in tabs"
                :key="tab.title"
                type="button"
                class="px-3.5 py-2 text-xs font-semibold border-b-2 -mb-px transition cursor-pointer"
                :class="activeTab === idx ? 'border-[#714B67] text-[#714B67]' : 'border-transparent text-slate-500 hover:text-slate-800'"
                @click="activeTab = idx"
              >
                {{ tab.title }}
              </button>
            </div>

            <div v-if="tabs[activeTab]" class="space-y-4">
              <div v-for="fname in tabs[activeTab].fields" :key="fname">
                <label class="block text-xs font-medium text-slate-600 mb-1.5">{{ fieldOf(fname)?.label }}</label>
                <textarea
                  v-model="form[fname]"
                  rows="4"
                  class="w-full p-3 rounded-md border border-slate-300 focus:border-[#714B67] focus:outline-none text-xs text-slate-800"
                  :class="{ 'font-mono bg-slate-50': fieldOf(fname)?.type === 'json' }"
                />
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Odoo Chatter Timeline -->
      <div v-if="showChatter" class="xl:col-span-4 bg-white border border-[#E2E6EC] rounded-lg p-4 shadow-xs">
        <div class="flex items-center gap-2 pb-3 mb-3 border-b border-slate-100">
          <MessageSquare class="w-4 h-4 text-[#714B67]" />
          <h4 class="text-xs font-semibold text-slate-800">{{ t('ui.chatter_title') }}</h4>
        </div>

        <div class="space-y-2 mb-4">
          <textarea
            v-model="newNote"
            rows="2"
            :placeholder="t('ui.chatter_placeholder')"
            class="w-full p-2.5 rounded-md border border-slate-300 focus:border-[#714B67] focus:outline-none text-xs text-slate-800 resize-none"
          />
          <div class="flex justify-end">
            <button
              type="button"
              :disabled="postingNote || !newNote.trim()"
              class="h-7 px-3 rounded-md bg-[#714B67] hover:bg-[#5B3B53] disabled:opacity-50 text-white text-xs font-medium inline-flex items-center gap-1.5 transition cursor-pointer"
              @click="submitNote"
            >
              <Send class="w-3 h-3" />
              {{ t('ui.send_note') }}
            </button>
          </div>
        </div>

        <div class="space-y-3 max-h-[380px] overflow-y-auto pr-1">
          <div
            v-for="msg in messages"
            :key="msg.id"
            class="p-2.5 rounded-md border text-xs"
            :class="msg.message_type === 'notification' ? 'bg-slate-50 border-slate-200/80' : 'bg-white border-slate-200'"
          >
            <div class="flex items-center justify-between gap-2 mb-1">
              <span class="font-semibold text-slate-800 flex items-center gap-1">
                <Bell v-if="msg.message_type === 'notification'" class="w-3 h-3 text-[#017E84]" />
                {{ msg.author_name }}
              </span>
              <span class="text-[10px] text-slate-400 tabular-nums">
                {{ new Date(msg.created_at).toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' }) }}
              </span>
            </div>
            <p class="text-slate-600 leading-relaxed whitespace-pre-wrap">{{ msg.body }}</p>
          </div>

          <div v-if="messages.length === 0" class="py-6 text-center text-xs text-slate-400">
            {{ t('ui.chatter_empty') }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
