<script setup lang="ts">
import { ref } from 'vue'
import {
  Plus,
  Search,
  List,
  KanbanSquare,
  FileText,
  Filter,
  X,
  RefreshCw,
} from 'lucide-vue-next'
import type { ViewType } from '@/types/odoo'
import { useI18n } from '@/i18n'

export interface SearchFilterDef {
  name: string
  label: string
  domain: unknown[]
}

const props = defineProps<{
  title: string
  recordTitle?: string
  viewMode: ViewType
  availableViews: ViewType[]
  total: number
  searchText: string
  filters?: SearchFilterDef[]
  activeFilterNames: string[]
  loading?: boolean
}>()

const emit = defineEmits<{
  (e: 'create'): void
  (e: 'refresh'): void
  (e: 'update:viewMode', mode: ViewType): void
  (e: 'update:searchText', text: string): void
  (e: 'toggle-filter', name: string): void
  (e: 'back-to-list'): void
}>()

const filterDropdownOpen = ref(false)
const { t } = useI18n()
</script>

<template>
  <div class="bg-white border-b border-[#E2E6EC] px-4 py-2.5">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <!-- Left: New button + Breadcrumbs -->
      <div class="flex items-center gap-3 min-w-0">
        <button
          type="button"
          class="h-8 px-3 rounded-md bg-[#714B67] hover:bg-[#5B3B53] active:scale-[0.98] text-white text-xs font-medium flex items-center gap-1.5 transition shrink-0 cursor-pointer"
          @click="emit('create')"
        >
          <Plus class="w-3.5 h-3.5" />
          {{ t('ui.new') }}
        </button>

        <div class="flex items-center gap-1.5 text-sm min-w-0">
          <button
            type="button"
            class="font-semibold text-slate-800 hover:text-[#714B67] transition truncate cursor-pointer"
            @click="emit('back-to-list')"
          >
            {{ title }}
          </button>
          <template v-if="viewMode === 'form' && recordTitle">
            <span class="text-slate-400">/</span>
            <span class="text-slate-600 truncate max-w-[260px]">{{ recordTitle }}</span>
          </template>
        </div>
      </div>

      <!-- Middle: Odoo Search Bar + Filter Facets -->
      <div v-if="viewMode !== 'form'" class="flex-1 max-w-lg min-w-[240px]">
        <div class="relative flex items-center flex-wrap gap-1.5 px-2.5 py-1 rounded-md border border-slate-300 focus-within:border-[#714B67] focus-within:ring-2 focus-within:ring-[#714B67]/15 bg-white">
          <Search class="w-3.5 h-3.5 text-slate-400 shrink-0" />

          <!-- Active filter pills -->
          <span
            v-for="fname in activeFilterNames"
            :key="fname"
            class="inline-flex items-center gap-1 px-2 py-0.5 rounded bg-[#714B67]/12 text-[#714B67] text-[11px] font-medium"
          >
            {{ filters?.find((f) => f.name === fname)?.label || fname }}
            <button type="button" class="hover:text-slate-900" @click="emit('toggle-filter', fname)">
              <X class="w-3 h-3" />
            </button>
          </span>

          <input
            :value="searchText"
            type="text"
            :placeholder="t('ui.search_placeholder')"
            class="flex-1 min-w-[120px] text-xs outline-none bg-transparent text-slate-800 placeholder:text-slate-400 py-0.5"
            @input="emit('update:searchText', ($event.target as HTMLInputElement).value)"
          />

          <div v-if="filters?.length" class="relative">
            <button
              type="button"
              class="p-1 rounded hover:bg-slate-100 text-slate-500 hover:text-slate-800 transition"
              title="Domain 预设筛选"
              @click="filterDropdownOpen = !filterDropdownOpen"
            >
              <Filter class="w-3.5 h-3.5" />
            </button>
            <div
              v-if="filterDropdownOpen"
              class="absolute right-0 mt-2 w-48 rounded-lg bg-white shadow-lg border border-slate-200 py-1 z-30"
            >
              <div class="px-3 py-1 text-[10px] font-semibold text-slate-400 uppercase tracking-wider">Filters</div>
              <button
                v-for="f in filters"
                :key="f.name"
                type="button"
                class="w-full px-3 py-1.5 text-left text-xs flex items-center justify-between hover:bg-slate-50 transition"
                :class="activeFilterNames.includes(f.name) ? 'text-[#714B67] font-semibold' : 'text-slate-700'"
                @click="emit('toggle-filter', f.name); filterDropdownOpen = false"
              >
                <span>{{ f.label }}</span>
                <span v-if="activeFilterNames.includes(f.name)" class="text-[10px]">✓</span>
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Right: Counter + Refresh + View Mode Switcher -->
      <div class="flex items-center gap-2 shrink-0">
        <span v-if="viewMode !== 'form'" class="text-xs text-slate-500 tabular-nums">
          {{ total }} {{ t('ui.records') }}
        </span>

        <button
          type="button"
          class="h-8 w-8 rounded-md border border-slate-200 hover:bg-slate-50 flex items-center justify-center text-slate-600 transition"
          title="刷新"
          @click="emit('refresh')"
        >
          <RefreshCw class="w-3.5 h-3.5" :class="{ 'animate-spin': loading }" />
        </button>

        <div class="inline-flex rounded-md border border-slate-200 bg-slate-50 p-0.5">
          <button
            v-if="availableViews.includes('kanban')"
            type="button"
            class="h-7 px-2 rounded flex items-center gap-1 text-xs transition cursor-pointer"
            :class="viewMode === 'kanban' ? 'bg-white text-[#714B67] shadow-xs font-medium' : 'text-slate-600 hover:text-slate-900'"
            title="看板视图 (Kanban)"
            @click="emit('update:viewMode', 'kanban')"
          >
            <KanbanSquare class="w-3.5 h-3.5" />
          </button>
          <button
            v-if="availableViews.includes('list')"
            type="button"
            class="h-7 px-2 rounded flex items-center gap-1 text-xs transition cursor-pointer"
            :class="viewMode === 'list' ? 'bg-white text-[#714B67] shadow-xs font-medium' : 'text-slate-600 hover:text-slate-900'"
            title="列表视图 (List)"
            @click="emit('update:viewMode', 'list')"
          >
            <List class="w-3.5 h-3.5" />
          </button>
          <button
            v-if="availableViews.includes('form')"
            type="button"
            class="h-7 px-2 rounded flex items-center gap-1 text-xs transition cursor-pointer"
            :class="viewMode === 'form' ? 'bg-white text-[#714B67] shadow-xs font-medium' : 'text-slate-600 hover:text-slate-900'"
            title="表单视图 (Form)"
            @click="emit('update:viewMode', 'form')"
          >
            <FileText class="w-3.5 h-3.5" />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
