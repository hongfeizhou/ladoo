<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { Plus, Trash2, Package } from 'lucide-vue-next'
import { odooApi } from '@/api/client'

const props = defineProps<{
  title: string
  childModel: string
  inverseField: string
  parentId: number
  productModel?: string
  readonly?: boolean
}>()

const emit = defineEmits<{
  (e: 'changed'): void
}>()

const lines = ref<Record<string, any>[]>([])
const products = ref<Record<string, any>[]>([])
const loading = ref(false)
const adding = ref(false)
const errorMsg = ref('')

const draft = reactive({
  product_id: 0,
  name: '',
  product_uom_qty: 1,
  uom_name: '套',
  price_unit: 0,
  discount: 0,
  tax_rate: 13,
})

async function loadLines() {
  if (!props.parentId) {
    lines.value = []
    return
  }
  loading.value = true
  try {
    const res = await odooApi.searchRead(props.childModel, {
      domain: [[props.inverseField, '=', props.parentId]],
      limit: 100,
    })
    lines.value = res.records
  } catch (err: any) {
    errorMsg.value = err?.message || '加载订单行失败'
  } finally {
    loading.value = false
  }
}

async function loadProducts() {
  if (!props.productModel) return
  try {
    const res = await odooApi.searchRead(props.productModel, { limit: 100 })
    products.value = res.records
  } catch {
    products.value = []
  }
}

function onSelectProduct() {
  const p = products.value.find((x) => Number(x.id) === Number(draft.product_id))
  if (!p) return
  draft.name = p.name || ''
  draft.price_unit = Number(p.list_price) || 0
  draft.uom_name = p.uom_name || '套'
  draft.tax_rate = Number(p.tax_rate ?? 13)
}

async function addLine() {
  if (!draft.name.trim() || !props.parentId) return
  adding.value = true
  errorMsg.value = ''
  try {
    await odooApi.create(props.childModel, {
      [props.inverseField]: props.parentId,
      product_id: draft.product_id > 0 ? draft.product_id : null,
      name: draft.name.trim(),
      product_uom_qty: Number(draft.product_uom_qty) || 1,
      uom_name: draft.uom_name || '套',
      price_unit: Number(draft.price_unit) || 0,
      discount: Number(draft.discount) || 0,
      tax_rate: Number(draft.tax_rate) || 0,
    })
    draft.product_id = 0
    draft.name = ''
    draft.product_uom_qty = 1
    draft.price_unit = 0
    draft.discount = 0
    await loadLines()
    emit('changed')
  } catch (err: any) {
    errorMsg.value = err?.message || '添加明细行失败'
  } finally {
    adding.value = false
  }
}

async function removeLine(id: number) {
  errorMsg.value = ''
  try {
    await odooApi.unlink(props.childModel, id)
    await loadLines()
    emit('changed')
  } catch (err: any) {
    errorMsg.value = err?.message || '删除明细行失败'
  }
}

function fmtMoney(v: unknown) {
  return `¥ ${Number(v || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
}

watch(() => props.parentId, loadLines, { immediate: true })
onMounted(loadProducts)
</script>

<template>
  <div class="mt-7 pt-5 border-t border-slate-200">
    <div class="flex items-center justify-between mb-3">
      <div class="flex items-center gap-2">
        <Package class="w-4 h-4 text-[#714B67]" />
        <h4 class="text-xs font-bold text-slate-800 uppercase tracking-wider">{{ title }}</h4>
        <span class="px-1.5 py-0.5 rounded bg-slate-100 text-[11px] font-semibold text-slate-600 tabular-nums">
          {{ lines.length }} 行
        </span>
      </div>
    </div>

    <div v-if="errorMsg" class="mb-3 px-3 py-2 rounded bg-rose-50 border border-rose-200 text-rose-700 text-xs">
      {{ errorMsg }}
    </div>

    <div class="border border-slate-200 rounded-lg overflow-x-auto">
      <table class="w-full text-left text-xs border-collapse">
        <thead class="bg-[#F8F9FB] border-b border-slate-200 text-slate-600">
          <tr>
            <th class="px-3 py-2 font-semibold">产品 / 说明</th>
            <th class="px-2.5 py-2 font-semibold text-right w-20">数量</th>
            <th class="px-2 py-2 font-semibold w-14">单位</th>
            <th class="px-2.5 py-2 font-semibold text-right w-28">单价</th>
            <th class="px-2 py-2 font-semibold text-right w-20">折扣%</th>
            <th class="px-2 py-2 font-semibold text-right w-20">税率%</th>
            <th class="px-3 py-2 font-semibold text-right w-32">未税小计</th>
            <th class="px-3 py-2 font-semibold text-right w-32">含税合计</th>
            <th v-if="!readonly" class="px-2 py-2 w-10"></th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-if="loading && lines.length === 0">
            <td colspan="9" class="px-3 py-6 text-center text-slate-400">加载订单明细中...</td>
          </tr>
          <tr v-else-if="lines.length === 0">
            <td colspan="9" class="px-3 py-6 text-center text-slate-400">暂无明细行，可在下方选择产品并添加。</td>
          </tr>
          <tr v-for="line in lines" :key="line.id" class="hover:bg-slate-50/70">
            <td class="px-3 py-2 font-medium text-slate-800">{{ line.name }}</td>
            <td class="px-2.5 py-2 text-right tabular-nums text-slate-700">{{ line.product_uom_qty }}</td>
            <td class="px-2 py-2 text-slate-500">{{ line.uom_name || '套' }}</td>
            <td class="px-2.5 py-2 text-right tabular-nums text-slate-700">{{ fmtMoney(line.price_unit) }}</td>
            <td class="px-2 py-2 text-right tabular-nums text-slate-500">{{ line.discount || 0 }}%</td>
            <td class="px-2 py-2 text-right tabular-nums text-slate-500">{{ line.tax_rate || 0 }}%</td>
            <td class="px-3 py-2 text-right tabular-nums font-medium text-slate-800">{{ fmtMoney(line.price_subtotal) }}</td>
            <td class="px-3 py-2 text-right tabular-nums font-semibold text-[#714B67]">{{ fmtMoney(line.price_total) }}</td>
            <td v-if="!readonly" class="px-2 py-2 text-center">
              <button
                type="button"
                class="p-1 rounded text-slate-400 hover:text-rose-600 hover:bg-rose-50 transition cursor-pointer"
                title="删除行"
                @click="removeLine(Number(line.id))"
              >
                <Trash2 class="w-3.5 h-3.5" />
              </button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Inline Add Order Line Bar -->
    <div v-if="!readonly" class="mt-3 p-3 rounded-lg bg-[#F8F9FB] border border-slate-200 grid grid-cols-1 md:grid-cols-12 gap-2 items-end">
      <div v-if="products.length > 0" class="md:col-span-3">
        <label class="block text-[11px] font-medium text-slate-500 mb-1">从产品目录选择</label>
        <select
          v-model.number="draft.product_id"
          class="w-full h-8 px-2 rounded border border-slate-300 bg-white text-xs text-slate-800"
          @change="onSelectProduct"
        >
          <option :value="0">-- 手动填写 / 选产品 --</option>
          <option v-for="p in products" :key="p.id" :value="p.id">
            [{{ p.default_code }}] {{ p.name }} (¥{{ Number(p.list_price).toLocaleString() }})
          </option>
        </select>
      </div>
      <div :class="products.length > 0 ? 'md:col-span-3' : 'md:col-span-5'">
        <label class="block text-[11px] font-medium text-slate-500 mb-1">明细说明</label>
        <input
          v-model="draft.name"
          type="text"
          placeholder="输入产品或服务说明..."
          class="w-full h-8 px-2.5 rounded border border-slate-300 bg-white text-xs"
        />
      </div>
      <div class="md:col-span-1">
        <label class="block text-[11px] font-medium text-slate-500 mb-1">数量</label>
        <input v-model.number="draft.product_uom_qty" type="number" min="1" class="w-full h-8 px-2 rounded border border-slate-300 bg-white text-xs tabular-nums" />
      </div>
      <div class="md:col-span-2">
        <label class="block text-[11px] font-medium text-slate-500 mb-1">单价 (¥)</label>
        <input v-model.number="draft.price_unit" type="number" min="0" class="w-full h-8 px-2 rounded border border-slate-300 bg-white text-xs tabular-nums" />
      </div>
      <div class="md:col-span-1">
        <label class="block text-[11px] font-medium text-slate-500 mb-1">折扣%</label>
        <input v-model.number="draft.discount" type="number" min="0" max="100" class="w-full h-8 px-2 rounded border border-slate-300 bg-white text-xs tabular-nums" />
      </div>
      <div class="md:col-span-1">
        <label class="block text-[11px] font-medium text-slate-500 mb-1">税率%</label>
        <input v-model.number="draft.tax_rate" type="number" min="0" max="100" class="w-full h-8 px-2 rounded border border-slate-300 bg-white text-xs tabular-nums" />
      </div>
      <div class="md:col-span-1">
        <button
          type="button"
          :disabled="adding || !draft.name.trim()"
          class="w-full h-8 px-2 rounded bg-[#714B67] hover:bg-[#5B3B53] disabled:opacity-50 text-white text-xs font-medium inline-flex items-center justify-center gap-1 transition cursor-pointer"
          @click="addLine"
        >
          <Plus class="w-3.5 h-3.5" />
          添加
        </button>
      </div>
    </div>
  </div>
</template>
