<template>
  <AppLayout>
    <div class="card p-4">
      <div class="mb-4 flex items-center justify-between"><div><h1 class="text-lg font-semibold">开票申请</h1><p class="text-sm text-gray-500">上传票据后，用户可在开票历史中下载</p></div><button class="btn btn-secondary" @click="load">刷新</button></div>
      <div class="overflow-x-auto"><table class="min-w-full text-sm"><thead><tr class="border-b text-left text-xs text-gray-500"><th class="p-2">申请人</th><th class="p-2">发票信息</th><th class="p-2">金额</th><th class="p-2">状态</th><th class="p-2">票据</th><th class="p-2">操作</th></tr></thead><tbody><tr v-for="item in items" :key="item.id" class="border-b dark:border-dark-700"><td class="p-2">{{ item.user_email }}<div class="text-xs text-gray-500">#{{ item.id }}</div></td><td class="p-2">{{ item.title }}<div class="text-xs text-gray-500">{{ item.tax_number }} · {{ item.email }}</div></td><td class="p-2">¥{{ item.total_amount.toFixed(2) }}<div class="text-xs text-gray-500">服务费 ¥{{ item.fee_amount.toFixed(2) }}</div></td><td class="p-2">{{ item.status }}</td><td class="p-2"><input type="file" accept=".pdf,.png,.jpg,.jpeg" @change="upload(item.id, $event)" /><button v-if="item.file_name" class="mt-1 text-xs text-primary-600" @click="download(item.id, item.file_name)">{{ item.file_name }}</button></td><td class="p-2"><button v-if="item.status === 'PENDING' && item.file_name" class="btn btn-primary px-3 py-1 text-xs" @click="deliver(item.id)">标记已交付</button></td></tr></tbody></table></div>
    </div>
  </AppLayout>
</template>
<script setup lang="ts">
import { onMounted, ref } from 'vue'
import AppLayout from '@/components/layout/AppLayout.vue'
import { adminPaymentAPI, type AdminInvoiceRequest } from '@/api/admin/payment'
import { useAppStore } from '@/stores/app'
const appStore = useAppStore(); const items = ref<AdminInvoiceRequest[]>([])
async function load() { try { const res = await adminPaymentAPI.getInvoiceRequests({ page: 1, page_size: 100 }); items.value = res.data.items || [] } catch { appStore.showError('加载开票申请失败') } }
async function upload(id: number, event: Event) { const file = (event.target as HTMLInputElement).files?.[0]; if (!file) return; try { await adminPaymentAPI.uploadInvoiceFile(id, file); appStore.showSuccess('票据上传成功'); await load() } catch { appStore.showError('票据上传失败') } }
async function deliver(id: number) { try { await adminPaymentAPI.markInvoiceDelivered(id); appStore.showSuccess('已标记交付'); await load() } catch { appStore.showError('操作失败') } }
async function download(id: number, name?: string) { try { const res = await adminPaymentAPI.downloadInvoice(id); const url = URL.createObjectURL(new Blob([res.data])); const a = document.createElement('a'); a.href = url; a.download = name || `invoice-${id}`; a.click(); URL.revokeObjectURL(url) } catch { appStore.showError('下载失败') } }
onMounted(load)
</script>
