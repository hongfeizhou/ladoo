<script setup lang="ts">
import { computed, ref } from 'vue'
import { ArrowUpDown, Trash2 } from 'lucide-vue-next'
import type { FieldSpec, ViewBundle } from '@/types/odoo'
import { useSessionStore } from '@/stores/session'
import { useI18n } from '@/i18n'

const props = defineProps<{
  bundle: ViewBundle
  records: Record<string, any>[]
  loading?: boolean
}>()

const emit = defineEmits<{
  (e: 'open', record: Record<string, any>): void
  (e: 'delete', ids: number[]): void
}>()

const store = useSessionStore()
const { t } = useI18n()
const selectedIds = ref<number[]>([])
const sortField = ref<string>('')
const sortDir = ref<'asc' | 'desc'>('asc')

const columns = computed<FieldSpec[]>(() => {
  const archCols: string[] = props.bundle.views.list?.arch?.columns || []
  if (archCols.length > 0) {
    return archCols
      .map((name) => props.bundle.fields[name])
      .filter((f): f is FieldSpec => Boolean(f))
  }
  return props.bundle.field_list.filter((f) => f.name !== 'id').slice(0, 7)
})

const sortedRecords = computed(() => {
  if (!sortField.value) return props.records
  const key = sortField.value
  const factor = sortDir.value === 'asc' ? 1 : -1
  return [...props.records].sort((a, b) => {
    const va = a[key] ?? ''
    const vb = b[key] ?? ''
    if (typeof va === 'number' && typeof vb === 'number') return (va - vb) * factor
    return String(va).localeCompare(String(vb), 'zh-CN') * factor
  })
})

function toggleSort(fieldName: string) {
  if (sortField.value === fieldName) {
    sortDir.value = sortDir.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortField.value = fieldName
    sortDir.value = 'asc'
  }
}

function toggleAll(checked: boolean) {
  selectedIds.value = checked ? props.records.map((r) => Number(r.id)) : []
}

function toggleOne(id: number) {
  if (selectedIds.value.includes(id)) {
    selectedIds.value = selectedIds.value.filter((x) => x !== id)
  } else {
    selectedIds.value.push(id)
  }
}

function selectionBadge(field: FieldSpec, value: unknown) {
  const opt = field.selection?.find((s) => s.key === value)
  if (!opt) return { label: String(value ?? '-'), cls: 'bg-slate-100 text-slate-700' }
  const colorMap: Record<string, string> = {
    emerald: 'bg-emerald-50 text-emerald-700 border-emerald-200',
    amber: 'bg-amber-50 text-amber-700 border-amber-200',
    rose: 'bg-rose-50 text-rose-700 border-rose-200',
    blue: 'bg-sky-50 text-sky-700 border-sky-200',
    indigo: 'bg-indigo-50 text-indigo-700 border-indigo-200',
    slate: 'bg-slate-100 text-slate-700 border-slate-200',
  }
  return { label: opt.label, cls: colorMap[opt.color || 'slate'] || colorMap.slate }
}

function formatCell(field: FieldSpec, val: unknown): string {
  if (val === null || val === undefined || val === '') return '—'
  if (field.type === 'monetary') {
    return `¥ ${Number(val).toLocaleString('zh-CN', { maximumFractionDigits: 0 })}`
  }
  if (field.type === 'many2one' && field.relation === 'res.company') {
    return store.companyNameMap[Number(val)] || `#${val}`
  }
  if (field.type === 'json') {
    return JSON.stringify(val)
  }
  return String(val)
}
</script>

<template>
  <div class="bg-white border border-[#E2E6EC] rounded-lg overflow-hidden shadow-xs">
    <!-- Bulk action bar -->
    <div
      v-if="selectedIds.length > 0"
      class="px-4 py-2 bg-[#714B67]/8 border-b border-[#714B67]/20 flex items-center justify-between text-xs"
    >
      <span class="font-medium text-[#714B67]">{{ selectedIds.length }} {{ t('ui.selected_count') }}</span>
      <button
        type="button"
        class="px-2.5 py-1 rounded bg-rose-600 hover:bg-rose-700 text-white flex items-center gap-1 transition cursor-pointer"
        @click="emit('delete', [...selectedIds]); selectedIds = []"
      >
        <Trash2 class="w-3.5 h-3.5" />
        {{ t('ui.delete_selected') }}
      </button>
    </div>

    <div class="overflow-x-auto">
      <table class="w-full text-left border-collapse">
        <thead>
          <tr class="bg-[#F8F9FB] border-b border-[#E2E6EC] text-[12px] font-semibold text-slate-600">
            <th class="w-10 px-3 py-2.5">
              <input
                type="checkbox"
                class="rounded border-slate-300 accent-[#714B67]"
                :checked="records.length > 0 && selectedIds.length === records.length"
                @change="toggleAll(($event.target as HTMLInputElement).checked)"
              />
            </th>
            <th
              v-for="col in columns"
              :key="col.name"
              class="px-3 py-2.5 whitespace-nowrap cursor-pointer hover:text-slate-900 select-none"
              @click="toggleSort(col.name)"
            >
              <div class="inline-flex items-center gap-1">
                <span>{{ col.label }}</span>
                <ArrowUpDown class="w-3 h-3 opacity-40" />
              </div>
            </th>
          </tr>
        </thead>

        <tbody class="divide-y divide-slate-100 text-[13px]">
          <tr v-if="loading && records.length === 0">
            <td :colspan="columns.length + 1" class="px-4 py-12 text-center text-slate-400 text-xs">
              {{ t('ui.loading') }}
            </td>
          </tr>

          <tr v-else-if="sortedRecords.length === 0">
            <td :colspan="columns.length + 1" class="px-4 py-12 text-center text-slate-400 text-xs">
              {{ t('ui.empty_records') }}
            </td>
          </tr>

          <tr
            v-for="row in sortedRecords"
            :key="row.id"
            class="hover:bg-[#714B67]/[0.03] transition cursor-pointer"
            @click="emit('open', row)"
          >
            <td class="px-3 py-2.5" @click.stop>
              <input
                type="checkbox"
                class="rounded border-slate-300 accent-[#714B67]"
                :checked="selectedIds.includes(Number(row.id))"
                @change="toggleOne(Number(row.id))"
              />
            </td>

            <td
              v-for="col in columns"
              :key="col.name"
              class="px-3 py-2.5 whitespace-nowrap max-w-[280px] truncate"
              :class="{ 'font-medium text-slate-900': col.name === bundle.rec_name, 'tabular-nums font-medium': col.type === 'monetary' || col.type === 'integer' }"
            >
              <!-- Selection Badge -->
              <span
                v-if="col.type === 'selection'"
                class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium border"
                :class="selectionBadge(col, row[col.name]).cls"
              >
                {{ selectionBadge(col, row[col.name]).label }}
              </span>

              <!-- Boolean Pill -->
              <span
                v-else-if="col.type === 'boolean'"
                class="inline-flex items-center px-1.5 py-0.5 rounded text-[11px] font-medium"
                :class="row[col.name] ? 'bg-emerald-50 text-emerald-700' : 'bg-slate-100 text-slate-500'"
              >
                {{ row[col.name] ? t('ui.yes') : t('ui.no') }}
              </span>

              <!-- Many2one Company badge -->
              <span
                v-else-if="col.type === 'many2one' && col.relation === 'res.company'"
                class="inline-flex items-center px-2 py-0.5 rounded bg-slate-100 text-slate-700 text-[11px]"
              >
                {{ formatCell(col, row[col.name]) }}
              </span>

              <span v-else class="text-slate-700">
                {{ formatCell(col, row[col.name]) }}
              </span>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>
