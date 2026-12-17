<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import ControlPanel, { type SearchFilterDef } from '@/components/control-panel/ControlPanel.vue'
import ListView from '@/components/views/ListView.vue'
import KanbanView from '@/components/views/KanbanView.vue'
import FormView from '@/components/views/FormView.vue'
import { odooApi } from '@/api/client'
import { useSessionStore } from '@/stores/session'
import type { ViewBundle, ViewType } from '@/types/odoo'

const route = useRoute()
const router = useRouter()
const store = useSessionStore()

const bundle = ref<ViewBundle | null>(null)
const records = ref<Record<string, any>[]>([])
const total = ref(0)
const loading = ref(false)
const saving = ref(false)
const errorMsg = ref('')

const viewMode = ref<ViewType>('list')
const lastCollectionView = ref<ViewType>('list')
const selectedRecord = ref<Record<string, any> | null>(null)
const searchText = ref('')
const activeFilterNames = ref<string[]>([])

const actionSpec = computed(() => {
  const xmlId = route.params.actionXmlId as string
  return store.findAction(xmlId) ?? store.session?.actions[0]
})

const availableViews = computed<ViewType[]>(() => {
  if (actionSpec.value?.view_modes?.length) return actionSpec.value.view_modes
  return ['list', 'form']
})

const presetFilters = computed<SearchFilterDef[]>(() => {
  return bundle.value?.views.list?.arch?.filters || []
})

function buildDomain(): unknown[] {
  const parts: unknown[] = []
  if (actionSpec.value?.domain?.length) {
    parts.push(...actionSpec.value.domain)
  }
  for (const fname of activeFilterNames.value) {
    const def = presetFilters.value.find((f) => f.name === fname)
    if (def?.domain?.length) parts.push(...def.domain)
  }
  if (searchText.value.trim() && bundle.value) {
    const searchable = bundle.value.field_list.filter((f) => f.searchable).map((f) => f.name)
    const targetField = searchable[0] || bundle.value.rec_name || 'name'
    parts.push([targetField, 'ilike', searchText.value.trim()])
  }
  return parts
}

async function loadMetadataAndRecords(resetView = false) {
  const act = actionSpec.value
  if (!act) return
  loading.value = true
  errorMsg.value = ''
  try {
    bundle.value = await odooApi.getViews(act.res_model)
    if (resetView) {
      const firstMode = act.view_modes[0] || 'list'
      viewMode.value = firstMode
      lastCollectionView.value = firstMode === 'form' ? 'list' : firstMode
      selectedRecord.value = null
      searchText.value = ''
      activeFilterNames.value = []
    }
    const res = await odooApi.searchRead(act.res_model, { domain: buildDomain(), limit: 80 })
    records.value = res.records
    total.value = res.total

    const queryRecordId = Number(route.query.recordId || 0)
    if (resetView && queryRecordId > 0) {
      const target = res.records.find((r) => Number(r.id) === queryRecordId)
      if (target) {
        selectedRecord.value = target
        viewMode.value = 'form'
      }
    } else if (selectedRecord.value?.id) {
      const updated = res.records.find((r) => Number(r.id) === Number(selectedRecord.value?.id))
      if (updated) selectedRecord.value = updated
    }
  } catch (err: any) {
    errorMsg.value = err?.message || '加载失败'
  } finally {
    loading.value = false
  }
}

watch(
  () => route.params.actionXmlId,
  () => {
    loadMetadataAndRecords(true)
  },
  { immediate: true },
)

watch(
  () => [store.companyVersion, store.langVersion],
  () => {
    loadMetadataAndRecords(false)
  },
)

watch([searchText, activeFilterNames], () => {
  loadMetadataAndRecords(false)
})

function switchView(mode: ViewType) {
  viewMode.value = mode
  if (mode !== 'form') {
    lastCollectionView.value = mode
  } else if (!selectedRecord.value && records.value.length > 0) {
    selectedRecord.value = records.value[0]
  }
}

function handleOpenRecord(rec: Record<string, any>) {
  selectedRecord.value = rec
  viewMode.value = 'form'
}

function handleCreate(defaults: Record<string, any> = {}) {
  selectedRecord.value = Object.keys(defaults).length ? { ...defaults } : null
  viewMode.value = 'form'
}

function handleToggleFilter(name: string) {
  if (activeFilterNames.value.includes(name)) {
    activeFilterNames.value = activeFilterNames.value.filter((x) => x !== name)
  } else {
    activeFilterNames.value = [...activeFilterNames.value, name]
  }
}

async function handleSave(vals: Record<string, any>) {
  if (!bundle.value) return
  saving.value = true
  errorMsg.value = ''
  try {
    if (selectedRecord.value?.id) {
      const updated = await odooApi.write(bundle.value.model, Number(selectedRecord.value.id), vals)
      selectedRecord.value = updated
    } else {
      const created = await odooApi.create(bundle.value.model, vals)
      selectedRecord.value = created
    }
    await loadMetadataAndRecords(false)
  } catch (err: any) {
    errorMsg.value = err?.message || '保存失败'
  } finally {
    saving.value = false
  }
}

async function handleDelete(ids: number[]) {
  if (!bundle.value || ids.length === 0) return
  try {
    for (const id of ids) {
      await odooApi.unlink(bundle.value.model, id)
    }
    if (viewMode.value === 'form') {
      selectedRecord.value = null
      viewMode.value = lastCollectionView.value
    }
    await loadMetadataAndRecords(false)
  } catch (err: any) {
    errorMsg.value = err?.message || '删除失败'
  }
}

async function handleMoveStage(payload: { id: number; field: string; value: string }) {
  if (!bundle.value) return
  try {
    await odooApi.write(bundle.value.model, payload.id, { [payload.field]: payload.value })
    await loadMetadataAndRecords(false)
  } catch (err: any) {
    errorMsg.value = err?.message || '更新阶段失败'
  }
}

async function handleWorkflow(method: string) {
  if (!bundle.value || !selectedRecord.value?.id) return
  try {
    const res: any = await odooApi.callKW(bundle.value.model, method, [Number(selectedRecord.value.id)])
    // Support Odoo cross-model actions (e.g. CRM action_new_quotation -> open newly created sale.order)
    if (res?.open_action && res?.open_id) {
      await router.push({
        name: 'action',
        params: { actionXmlId: res.open_action },
        query: { recordId: String(res.open_id) },
      })
      return
    }
    await loadMetadataAndRecords(false)
  } catch (err: any) {
    errorMsg.value = err?.message || '状态流转失败'
  }
}
</script>

<template>
  <div class="min-h-[calc(100vh-3rem)] flex flex-col">
    <ControlPanel
      :title="actionSpec?.name || bundle?.description || '数据视图'"
      :record-title="selectedRecord?.[bundle?.rec_name || 'name'] || (viewMode === 'form' ? '新建记录' : '')"
      :view-mode="viewMode"
      :available-views="availableViews"
      :total="total"
      :search-text="searchText"
      :filters="presetFilters"
      :active-filter-names="activeFilterNames"
      :loading="loading"
      @create="handleCreate()"
      @refresh="loadMetadataAndRecords(false)"
      @update:view-mode="switchView"
      @update:search-text="searchText = $event"
      @toggle-filter="handleToggleFilter"
      @back-to-list="viewMode = lastCollectionView"
    />

    <main class="flex-1 p-4 max-w-[1600px] w-full mx-auto">
      <div
        v-if="errorMsg"
        class="mb-4 px-4 py-2.5 rounded-lg bg-rose-50 border border-rose-200 text-rose-700 text-xs flex items-center justify-between"
      >
        <span>{{ errorMsg }}</span>
        <button type="button" class="underline" @click="errorMsg = ''">关闭</button>
      </div>

      <template v-if="bundle">
        <KanbanView
          v-if="viewMode === 'kanban'"
          :bundle="bundle"
          :records="records"
          @open="handleOpenRecord"
          @move-stage="handleMoveStage"
          @quick-create="handleCreate"
        />

        <ListView
          v-else-if="viewMode === 'list'"
          :bundle="bundle"
          :records="records"
          :loading="loading"
          @open="handleOpenRecord"
          @delete="handleDelete"
        />

        <FormView
          v-else-if="viewMode === 'form'"
          :bundle="bundle"
          :record="selectedRecord"
          :saving="saving"
          @save="handleSave"
          @cancel="viewMode = lastCollectionView"
          @delete="(id) => handleDelete([id])"
          @workflow="handleWorkflow"
          @refresh="loadMetadataAndRecords(false)"
        />
      </template>
    </main>
  </div>
</template>
