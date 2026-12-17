<script setup lang="ts">
import { computed, ref } from 'vue'
import { Plus, Building2, GripVertical } from 'lucide-vue-next'
import type { SelectionOption, ViewBundle } from '@/types/odoo'
import { useSessionStore } from '@/stores/session'
import { useI18n } from '@/i18n'

const props = defineProps<{
  bundle: ViewBundle
  records: Record<string, any>[]
}>()

const emit = defineEmits<{
  (e: 'open', record: Record<string, any>): void
  (e: 'move-stage', payload: { id: number; field: string; value: string }): void
  (e: 'quick-create', defaults: Record<string, any>): void
}>()

const store = useSessionStore()
const { t } = useI18n()
const dragRecordId = ref<number | null>(null)
const dragOverCol = ref<string | null>(null)

const arch = computed(() => props.bundle.views.kanban?.arch || {})
const groupByField = computed(() => arch.value.group_by || props.bundle.state_field || '')
const sumField = computed(() => arch.value.sum_field || '')
const titleField = computed(() => arch.value.title_field || props.bundle.rec_name || 'name')
const badgeField = computed(() => arch.value.badge_field || '')
const amountField = computed(() => arch.value.amount_field || '')
const cardFields = computed<string[]>(() => arch.value.card_fields || [])

const columns = computed<SelectionOption[]>(() => {
  const f = props.bundle.fields[groupByField.value]
  if (f?.selection?.length) return f.selection
  // Fallback dynamic buckets
  const keys = Array.from(new Set(props.records.map((r) => String(r[groupByField.value] ?? '未分组'))))
  return keys.map((k) => ({ key: k, label: k, color: 'slate' }))
})

function recordsInColumn(key: string) {
  return props.records.filter((r) => String(r[groupByField.value] ?? '') === key)
}

function sumInColumn(key: string) {
  if (!sumField.value) return 0
  return recordsInColumn(key).reduce((acc, r) => acc + (Number(r[sumField.value]) || 0), 0)
}

function onDragStart(id: number) {
  dragRecordId.value = id
}

function onDrop(colKey: string) {
  dragOverCol.value = null
  if (dragRecordId.value !== null && groupByField.value) {
    emit('move-stage', {
      id: dragRecordId.value,
      field: groupByField.value,
      value: colKey,
    })
  }
  dragRecordId.value = null
}

function badgeStyle(value: unknown) {
  const f = props.bundle.fields[badgeField.value]
  const opt = f?.selection?.find((s) => s.key === value)
  const map: Record<string, string> = {
    rose: 'bg-rose-50 text-rose-700 border-rose-200',
    amber: 'bg-amber-50 text-amber-700 border-amber-200',
    emerald: 'bg-emerald-50 text-emerald-700 border-emerald-200',
    indigo: 'bg-indigo-50 text-indigo-700 border-indigo-200',
    blue: 'bg-sky-50 text-sky-700 border-sky-200',
    slate: 'bg-slate-100 text-slate-600 border-slate-200',
  }
  return {
    label: opt?.label || String(value ?? ''),
    cls: map[opt?.color || 'slate'] || map.slate,
  }
}

function columnAccent(color?: string) {
  const map: Record<string, string> = {
    emerald: 'bg-emerald-500',
    amber: 'bg-amber-500',
    rose: 'bg-rose-500',
    blue: 'bg-sky-500',
    indigo: 'bg-indigo-500',
    slate: 'bg-slate-400',
  }
  return map[color || 'slate'] || 'bg-[#714B67]'
}
</script>

<template>
  <div class="flex gap-4 overflow-x-auto pb-4 items-start">
    <div
      v-for="col in columns"
      :key="col.key"
      class="w-[300px] shrink-0 rounded-lg bg-[#EFF1F5] border transition-colors"
      :class="dragOverCol === col.key ? 'border-[#714B67] bg-[#714B67]/5' : 'border-[#E2E6EC]'"
      @dragover.prevent="dragOverCol = col.key"
      @dragleave="dragOverCol = null"
      @drop.prevent="onDrop(col.key)"
    >
      <!-- Column Header -->
      <div class="px-3 py-2.5 border-b border-slate-200/80">
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-2 min-w-0">
            <span class="w-2 h-2 rounded-full shrink-0" :class="columnAccent(col.color)" />
            <h3 class="text-xs font-semibold text-slate-800 truncate">{{ col.label }}</h3>
            <span class="px-1.5 py-0.5 rounded bg-white text-[11px] font-semibold text-slate-600 tabular-nums border border-slate-200">
              {{ recordsInColumn(col.key).length }}
            </span>
          </div>
          <button
            type="button"
            class="p-1 rounded hover:bg-white text-slate-500 hover:text-[#714B67] transition cursor-pointer"
            :title="t('ui.quick_create')"
            @click="emit('quick-create', { [groupByField]: col.key })"
          >
            <Plus class="w-3.5 h-3.5" />
          </button>
        </div>

        <div v-if="sumField" class="mt-1.5 text-[11px] font-semibold text-slate-600 tabular-nums">
          ¥ {{ sumInColumn(col.key).toLocaleString('zh-CN', { maximumFractionDigits: 0 }) }}
        </div>
      </div>

      <!-- Cards -->
      <div class="p-2.5 space-y-2.5 min-h-[140px]">
        <div
          v-for="rec in recordsInColumn(col.key)"
          :key="rec.id"
          draggable="true"
          class="group bg-white rounded-md border border-slate-200/90 hover:border-[#714B67]/50 p-3 shadow-2xs hover:shadow-sm transition cursor-pointer"
          @dragstart="onDragStart(Number(rec.id))"
          @click="emit('open', rec)"
        >
          <div class="flex items-start justify-between gap-2">
            <div class="text-[13px] font-semibold text-slate-900 leading-snug group-hover:text-[#714B67] transition">
              {{ rec[titleField] }}
            </div>
            <GripVertical class="w-3.5 h-3.5 text-slate-300 group-hover:text-slate-500 shrink-0 mt-0.5 cursor-grab" />
          </div>

          <!-- Secondary metadata lines -->
          <div class="mt-2 space-y-1">
            <div
              v-for="fname in cardFields"
              :key="fname"
              v-show="rec[fname] !== undefined && rec[fname] !== null && rec[fname] !== ''"
              class="text-xs text-slate-500 truncate flex items-center justify-between gap-2"
            >
              <span class="truncate">
                <template v-if="fname === 'probability'">{{ rec[fname] }}%</template>
                <template v-else>{{ rec[fname] }}</template>
              </span>
            </div>
          </div>

          <!-- Footer: Amount + Priority Badge + Company -->
          <div class="mt-3 pt-2 border-t border-slate-100 flex items-center justify-between gap-2">
            <div class="flex items-center gap-1.5 min-w-0">
              <span
                v-if="amountField && rec[amountField]"
                class="text-xs font-bold text-slate-800 tabular-nums"
              >
                ¥ {{ Number(rec[amountField]).toLocaleString('zh-CN', { maximumFractionDigits: 0 }) }}
              </span>
              <span
                v-if="badgeField && rec[badgeField]"
                class="px-1.5 py-0.5 rounded text-[10px] font-medium border"
                :class="badgeStyle(rec[badgeField]).cls"
              >
                {{ badgeStyle(rec[badgeField]).label }}
              </span>
            </div>

            <span
              v-if="rec.company_id && store.companyNameMap[Number(rec.company_id)]"
              class="inline-flex items-center gap-1 text-[10px] text-slate-400 truncate max-w-[110px]"
              :title="store.companyNameMap[Number(rec.company_id)]"
            >
              <Building2 class="w-3 h-3 shrink-0" />
              <span class="truncate">{{ store.companyNameMap[Number(rec.company_id)] }}</span>
            </span>
          </div>
        </div>

        <div
          v-if="recordsInColumn(col.key).length === 0"
          class="py-6 text-center text-[11px] text-slate-400 border border-dashed border-slate-300/80 rounded-md"
        >
          {{ t('ui.drop_here') }}
        </div>
      </div>
    </div>
  </div>
</template>
