<template>
  <AppLayout>
    <div class="space-y-4">
      <section class="card flex flex-wrap items-center gap-3 p-4">
        <div class="flex-1">
          <h2 class="font-semibold">开票申请</h2>
          <p class="mt-1 text-xs text-gray-500">核对票据后确认交付，申请人即可在「开票历史」下载。支持 PDF、PNG、JPG，最大 20 MB。</p>
        </div>
        <select v-model="status" class="input w-36" aria-label="申请状态" :disabled="busy" @change="load(1)">
          <option value="">全部状态</option>
          <option v-for="(label, key) in labels" :key="key" :value="key">{{ label }}</option>
        </select>
        <button class="btn btn-secondary" :disabled="busy" @click="load(page)">刷新</button>
      </section>
      <section class="card overflow-x-auto">
        <div v-if="loading || !items.length" class="p-8 text-center text-sm text-gray-500">{{ loading ? '加载中…' : '暂无开票申请' }}</div>
        <table v-else class="w-full text-left text-sm">
          <thead class="bg-gray-50 text-xs text-gray-500 dark:bg-dark-800">
            <tr><th class="p-4">申请人 / 时间</th><th>抬头 / 税号</th><th>开票项目 / 订单</th><th>含税金额 / 服务费</th><th>状态</th><th>票据交付</th></tr>
          </thead>
          <tbody>
            <tr v-for="item in items" :key="item.id" class="border-t border-gray-100 dark:border-dark-700">
              <td class="p-4">#{{ item.id }} · {{ item.user_email || item.user_id }}
                <p class="text-xs text-gray-500">{{ new Date(item.created_at).toLocaleString() }}</p>
              </td>
              <td class="pr-3">{{ item.title }}<p class="text-xs">{{ item.tax_number }}</p><p class="text-xs text-gray-500">{{ item.phone }}</p></td>
              <td class="max-w-xs pr-3">生产生活服务<span v-if="item.invoice_item !== '生产生活服务'"> · {{ item.invoice_item }}</span>
                <p class="text-xs text-gray-500">{{ item.order_ids.map(id => '#' + id).join('、') }}</p>
              </td>
              <td class="pr-3 tabular-nums">¥{{ item.total_amount.toFixed(2) }}<p class="text-xs text-gray-500">¥{{ item.fee_amount.toFixed(2) }} · {{ item.fee_rate }}%</p></td>
              <td class="whitespace-nowrap pr-3">{{ labels[item.status] || item.status }}</td>
              <td class="py-3 pr-4">
                <button v-if="item.file_name" class="block max-w-52 truncate text-primary-600" @click="download(item.id, item.file_name)">{{ item.file_name }}</button>
                <div class="flex items-center gap-2">
                  <label v-if="item.status === 'PENDING' || (item.status === 'DELIVERED' && !item.file_name)" class="btn btn-secondary cursor-pointer whitespace-nowrap px-3 py-1 text-xs">
                    {{ item.file_name ? '更换票据' : '上传票据' }}
                    <input class="sr-only" type="file" accept=".pdf,.png,.jpg,.jpeg" :disabled="busy" @change="upload(item, $event)" />
                  </label>
                  <button v-if="item.status === 'PENDING' && item.file_name" class="btn btn-primary whitespace-nowrap px-3 py-1 text-xs" :disabled="busy" @click="deliver(item)">确认交付</button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </section>
      <Pagination v-if="total > 0" :page="page" :total="total" :page-size="pageSize" @update:page="load" @update:pageSize="changeSize" />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import Pagination from '@/components/common/Pagination.vue'
import { adminPaymentAPI, type AdminInvoiceRequest } from '@/api/admin/payment'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()
const items = ref<AdminInvoiceRequest[]>([])
const labels = { AWAITING_PAYMENT: '待支付', PENDING: '待人工处理', DELIVERED: '已交付' }
const status = ref('')
const loading = ref(false)
const saving = ref(false)
const busy = computed(() => loading.value || saving.value)
const page = ref(1)
const pageSize = ref(20)
const total = ref(0)
let sequence = 0

async function load(next: number) {
  const current = ++sequence
  loading.value = true
  try {
    const { data } = await adminPaymentAPI.getInvoiceRequests({ page: next, page_size: pageSize.value, status: status.value || undefined })
    if (current !== sequence) return
    items.value = data.items || []
    total.value = data.total
    page.value = next
  } catch {
    if (current === sequence) appStore.showError('加载开票申请失败')
  } finally {
    if (current === sequence) loading.value = false
  }
}

function changeSize(size: number) {
  pageSize.value = size
  void load(1)
}

async function upload(item: AdminInvoiceRequest, event: Event) {
  const input = event.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file || busy.value) return
  if (!file.size || file.size > 20 * 1024 * 1024) return appStore.showError('文件不能为空或超过 20 MB')
  if (!window.confirm('确认将 ' + file.name + ' 上传至申请 #' + item.id + '（' + item.title + '）？')) return
  saving.value = true
  try {
    await adminPaymentAPI.uploadInvoiceFile(item.id, file)
    appStore.showSuccess('票据上传成功')
    await load(page.value)
  } catch { appStore.showError('票据上传失败，请检查文件类型和申请状态') }
  finally { saving.value = false }
}

async function deliver(item: AdminInvoiceRequest) {
  if (busy.value || !window.confirm('确认向 ' + item.title + ' 交付 ' + item.file_name + '？')) return
  saving.value = true
  try {
    await adminPaymentAPI.markInvoiceDelivered(item.id)
    appStore.showSuccess('已交付，用户可在开票历史下载')
    await load(page.value)
  } catch { appStore.showError('交付失败，请刷新后重试') }
  finally { saving.value = false }
}

async function download(id: number, name: string) {
  try {
    const res = await adminPaymentAPI.downloadInvoice(id)
    const url = URL.createObjectURL(res.data)
    const a = document.createElement('a')
    a.href = url
    a.download = name
    a.click()
    setTimeout(() => URL.revokeObjectURL(url), 1000)
  } catch { appStore.showError('票据下载失败') }
}

onMounted(() => load(1))
</script>
