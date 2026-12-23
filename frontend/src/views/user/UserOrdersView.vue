<template>
  <AppLayout>
    <div class="space-y-4">
      <!-- Filters -->
      <div class="card p-4">
        <div class="flex flex-wrap items-center gap-3">
          <Select v-model="currentFilter" :options="statusFilters" class="w-36" @change="fetchOrders" />
          <div class="flex flex-1 items-center justify-end gap-2">
            <button @click="fetchOrders" :disabled="loading" class="btn btn-secondary" :title="t('common.refresh')">
              <Icon name="refresh" size="md" :class="loading ? 'animate-spin' : ''" />
            </button>
            <button class="btn btn-secondary" @click="openInvoiceDialog">申请开票</button>
            <button class="btn btn-secondary" @click="invoiceHistoryDialog = true; loadInvoiceHistory()">开票历史</button>
            <button class="btn btn-primary" @click="router.push('/purchase')">{{ t('payment.result.backToRecharge') }}</button>
          </div>
        </div>
      </div>

      <!-- Table -->
      <OrderTable :orders="orders" :loading="loading">
        <template #actions="{ row }">
          <div class="flex items-center gap-2">
            <button v-if="row.status === 'PENDING'" @click="handleCancel(row.id)" class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-yellow-600 hover:bg-yellow-50 dark:text-yellow-400 dark:hover:bg-yellow-900/20">
              <Icon name="x" size="sm" />
              <span>{{ t('payment.orders.cancel') }}</span>
            </button>
            <button v-if="canRequestRefund(row)" @click="openRefundDialog(row)" class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-xs font-medium text-purple-600 hover:bg-purple-50 dark:text-purple-400 dark:hover:bg-purple-900/20">
              <Icon name="dollar" size="sm" />
              <span>{{ t('payment.orders.requestRefund') }}</span>
            </button>
          </div>
        </template>
      </OrderTable>

      <!-- Pagination -->
      <Pagination
        v-if="pagination.total > 0"
        :page="pagination.page"
        :total="pagination.total"
        :page-size="pagination.page_size"
        @update:page="handlePageChange"
        @update:pageSize="handlePageSizeChange"
      />
    </div>

    <!-- Cancel Confirm Dialog -->
    <BaseDialog :show="!!cancelTargetId" :title="t('payment.orders.cancel')" width="narrow" @close="cancelTargetId = null">
      <p class="text-sm text-gray-600 dark:text-gray-300">{{ t('payment.confirmCancel') }}</p>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button class="btn btn-secondary" @click="cancelTargetId = null">{{ t('common.cancel') }}</button>
          <button class="btn btn-danger" :disabled="actionLoading" @click="confirmCancel">{{ actionLoading ? t('common.processing') : t('payment.orders.cancel') }}</button>
        </div>
      </template>
    </BaseDialog>

    <BaseDialog :show="invoiceDialog" title="申请开票" width="wide" @close="invoiceDialog = false">
      <div class="space-y-4">
        <div class="rounded-xl border border-amber-200 bg-amber-50 p-4 text-sm text-amber-900 dark:border-amber-800 dark:bg-amber-950/30 dark:text-amber-200">
          <p class="font-semibold">提交前请确认</p>
          <p class="mt-1 font-medium">每笔订单实付满 100 元（含）才可开票。低于 100 元的订单不能合并凑额。</p>
          <p class="mt-1">开票公司为随机公司，大概率为商贸公司，实际名称以票面为准。</p>
          <p>开票主类目为 <strong>生产生活服务</strong>。请按实际交易选择子类目。人工交付后，请到「开票历史」下载票据。</p>
        </div>
        <div v-if="invoiceLoading" class="py-8 text-center text-sm text-gray-500">加载可开票订单...</div>
        <div v-else-if="!invoiceOrders.length" class="py-8 text-center text-sm text-gray-500">暂无符合条件的订单，单笔实付需满 100 元</div>
        <div v-else class="max-h-64 space-y-2 overflow-y-auto rounded-xl border border-gray-200 p-3 dark:border-dark-600">
          <label v-for="order in invoiceOrders" :key="order.id" class="flex cursor-pointer items-center gap-3 rounded-lg p-3 hover:bg-gray-50 dark:hover:bg-dark-700">
            <input v-model="invoiceForm.order_ids" type="checkbox" :value="order.id" class="h-4 w-4 rounded border-gray-300 text-primary-600" />
            <span class="flex-1"><span class="font-mono text-xs">#{{ order.id }}</span><span class="ml-2 text-xs text-gray-500">{{ order.out_trade_no }}</span></span>
            <span class="font-medium">¥{{ order.pay_amount.toFixed(2) }}</span>
          </label>
        </div>
        <div><label class="input-label">开票项目</label><div class="mt-1 flex items-center gap-2"><span class="rounded bg-emerald-100 px-2 py-1 text-xs font-semibold text-emerald-800">生产生活服务</span><select v-model="invoiceForm.invoice_item" class="input flex-1"><option v-for="item in invoiceSubItems" :key="item" :value="item">{{ item }}</option></select></div></div>
        <div class="grid gap-4 sm:grid-cols-2">
          <div><label class="input-label">发票抬头</label><input v-model.trim="invoiceForm.title" class="input mt-1 w-full" placeholder="公司或个人名称" /></div>
          <div><label class="input-label">税号</label><input v-model.trim="invoiceForm.tax_number" class="input mt-1 w-full" placeholder="统一社会信用代码/税号" /></div>
          <div><label class="input-label">联系邮箱（选填）</label><input v-model.trim="invoiceForm.email" type="email" class="input mt-1 w-full" placeholder="仅用于联系，不发送票据" /></div>
          <div><label class="input-label">联系电话（选填）</label><input v-model.trim="invoiceForm.phone" class="input mt-1 w-full" /></div>
        </div>
        <div class="rounded-xl bg-gray-50 p-4 text-sm dark:bg-dark-800">
          <div class="flex justify-between"><span>含税金额</span><strong>¥{{ invoiceTotal.toFixed(2) }}</strong></div>
          <div class="mt-2 flex justify-between"><span>服务费率</span><strong>{{ invoiceRate ? `${invoiceRate}%` : '—' }}</strong></div>
          <div class="mt-2 flex justify-between text-base"><span>需支付服务费</span><strong class="text-primary-600">¥{{ invoiceFee.toFixed(2) }}</strong></div>
          <p class="mt-2 text-xs text-gray-500">费率：100–499.99 元 6%；500–1599.99 元 5%；1600–3999.99 元 4%；4000–9999.99 元 3%；10000 元及以上 2%。</p>
        </div>
        <div class="flex items-center gap-2 text-sm"><img :src="alipayIcon" alt="" class="h-5 w-5" /><span>支付宝</span></div>
        <label class="flex items-start gap-2 text-sm"><input v-model="invoiceConfirmed" type="checkbox" class="mt-1" /><span>我已确认开票公司随机、开票项目为“生产生活服务 · {{ invoiceForm.invoice_item }}”，并同意支付上述服务费后由平台人工交付票据。</span></label>
      </div>
      <template #footer><div class="flex justify-end gap-3"><button class="btn btn-secondary" @click="invoiceDialog = false">取消</button><button class="btn btn-primary" :disabled="!canSubmitInvoice || invoiceSubmitting" @click="submitInvoice">{{ invoiceSubmitting ? '正在提交...' : `确认并支付 ¥${invoiceFee.toFixed(2)}` }}</button></div></template>
    </BaseDialog>

    <BaseDialog :show="invoiceHistoryDialog" title="开票历史" width="wide" @close="invoiceHistoryDialog = false">
      <div v-if="invoiceHistoryLoading" class="py-8 text-center text-sm text-gray-500">加载中...</div>
      <div v-else-if="!invoiceHistory.length" class="py-8 text-center text-sm text-gray-500">暂无开票申请记录</div>
      <div v-else class="space-y-3"> <div v-for="item in invoiceHistory" :key="item.id" class="rounded-xl border border-gray-200 p-4 dark:border-dark-600"><div class="flex items-center justify-between"><div><strong>#{{ item.id }}</strong><span class="ml-3 text-sm text-gray-500">{{ formatInvoiceStatus(item.status) }}</span></div><button v-if="item.has_file" class="btn btn-secondary px-3 py-1 text-xs" @click="downloadInvoiceFile(item.id, item.file_name)">下载票据</button></div><div class="mt-2 text-sm">含税金额 ¥{{ item.total_amount.toFixed(2) }} · 服务费 ¥{{ item.fee_amount.toFixed(2) }} · {{ item.invoice_item === '生产生活服务' ? item.invoice_item : '生产生活服务 · ' + item.invoice_item }}</div><div class="mt-1 text-xs text-gray-500">开票公司：{{ item.invoice_company }} · 申请时间：{{ new Date(item.created_at).toLocaleString() }}</div></div></div>
    </BaseDialog>

    <!-- Refund Dialog -->
    <BaseDialog :show="!!refundTarget" :title="t('payment.orders.requestRefund')" @close="refundTarget = null">
      <div v-if="refundTarget" class="space-y-4">
        <div class="rounded-xl bg-gray-50 p-4 dark:bg-dark-800">
          <div class="flex justify-between text-sm">
            <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.orderId') }}</span>
            <span class="font-mono text-gray-900 dark:text-white">#{{ refundTarget.id }}</span>
          </div>
          <div class="mt-2 flex justify-between text-sm">
            <span class="text-gray-500 dark:text-gray-400">{{ t('payment.orders.amount') }}</span>
            <span class="text-gray-900 dark:text-white">${{ refundTarget.amount.toFixed(2) }}</span>
          </div>
        </div>
        <div>
          <label class="input-label">{{ t('payment.refundReason') }}</label>
          <textarea v-model="refundReason" rows="3" class="input mt-1 w-full" :placeholder="t('payment.refundReasonPlaceholder')" />
        </div>
      </div>
      <template #footer>
        <div class="flex justify-end gap-3">
          <button class="btn btn-secondary" @click="refundTarget = null">{{ t('common.cancel') }}</button>
          <button class="btn btn-primary" :disabled="actionLoading || !refundReason.trim()" @click="confirmRefund">{{ actionLoading ? t('common.processing') : t('payment.orders.requestRefund') }}</button>
        </div>
      </template>
    </BaseDialog>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores'
import { paymentAPI } from '@/api/payment'
import { extractI18nErrorMessage } from '@/utils/apiError'
import type { InvoiceEligibleOrder, PaymentOrder } from '@/types/payment'
import alipayIcon from '@/assets/icons/alipay.svg'
import AppLayout from '@/components/layout/AppLayout.vue'
import Pagination from '@/components/common/Pagination.vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import Select from '@/components/common/Select.vue'
import Icon from '@/components/icons/Icon.vue'
import OrderTable from '@/components/payment/OrderTable.vue'

const { t } = useI18n()
const router = useRouter()
const appStore = useAppStore()

const loading = ref(false)
const actionLoading = ref(false)
const orders = ref<PaymentOrder[]>([])
const refundEligibleProviders = ref<Set<string>>(new Set())
const locallyCancelledOrderIds = ref<Set<number>>(new Set())
const currentFilter = ref('')
const cancelTargetId = ref<number | null>(null)
const refundTarget = ref<PaymentOrder | null>(null)
const refundReason = ref('')
const pagination = reactive({ page: 1, page_size: 20, total: 0 })
const invoiceDialog = ref(false)
const invoiceHistoryDialog = ref(false)
const invoiceHistoryLoading = ref(false)
const invoiceHistory = ref<any[]>([])
const invoiceLoading = ref(false)
const invoiceSubmitting = ref(false)
const invoiceConfirmed = ref(false)
const invoiceMinimumOrderAmount = 100
const invoiceOrders = ref<InvoiceEligibleOrder[]>([])
const invoiceSubItems = ['技术服务费', '软件服务费', '信息技术服务', 'AI订阅服务费']
const invoiceForm = reactive({ order_ids: [] as number[], title: '', tax_number: '', email: '', phone: '', payment_type: 'alipay' as const, invoice_item: invoiceSubItems[0] })
const invoiceTotal = computed(() => invoiceOrders.value.filter(o => invoiceForm.order_ids.includes(o.id)).reduce((sum, o) => sum + Math.round(o.pay_amount * 100), 0) / 100)
const invoiceRate = computed(() => invoiceTotal.value < invoiceMinimumOrderAmount ? 0 : invoiceTotal.value < 500 ? 6 : invoiceTotal.value < 1600 ? 5 : invoiceTotal.value < 4000 ? 4 : invoiceTotal.value < 10000 ? 3 : 2)
const invoiceFee = computed(() => Math.round(invoiceTotal.value * invoiceRate.value) / 100)
const canSubmitInvoice = computed(() => invoiceForm.order_ids.length > 0 && !!invoiceForm.title && !!invoiceForm.tax_number && invoiceConfirmed.value && invoiceFee.value > 0)

const statusFilters = computed(() => [
  { value: '', label: t('common.all') },
  { value: 'PENDING', label: t('payment.status.pending') },
  { value: 'COMPLETED', label: t('payment.status.completed') },
  { value: 'FAILED', label: t('payment.status.failed') },
  { value: 'REFUNDED', label: t('payment.status.refunded') },
])

async function fetchOrders() {
  loading.value = true
  try {
    const res = await paymentAPI.getMyOrders({
      page: pagination.page,
      page_size: pagination.page_size,
      status: currentFilter.value || undefined,
    })
    orders.value = reconcileOrders(res.data.items || [])
    pagination.total = res.data.total || 0
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    loading.value = false
  }
}

function handlePageChange(page: number) { pagination.page = page; fetchOrders() }
function handlePageSizeChange(size: number) { pagination.page_size = size; pagination.page = 1; fetchOrders() }

async function openInvoiceDialog() {
  invoiceDialog.value = true; invoiceLoading.value = true; invoiceConfirmed.value = false; invoiceForm.order_ids = []
  try { const res = await paymentAPI.getInvoiceEligibleOrders(); invoiceOrders.value = (res.data || []).filter(order => order.pay_amount >= invoiceMinimumOrderAmount) }
  catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) }
  finally { invoiceLoading.value = false }
}

async function loadInvoiceHistory() { invoiceHistoryLoading.value = true; try { const res = await paymentAPI.getInvoiceHistory(); invoiceHistory.value = res.data || [] } catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) } finally { invoiceHistoryLoading.value = false } }
function formatInvoiceStatus(status: string) { return status === 'DELIVERED' ? '已交付' : status === 'PENDING' ? '待人工处理' : '待支付' }
async function downloadInvoiceFile(id: number, name?: string) { try { const res = await paymentAPI.downloadInvoice(id); const blob = new Blob([res.data]); const url = URL.createObjectURL(blob); const a = document.createElement('a'); a.href = url; a.download = name || `invoice-${id}`; a.click(); URL.revokeObjectURL(url) } catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) } }

async function submitInvoice() {
  if (!canSubmitInvoice.value) return
  invoiceSubmitting.value = true
  try {
    const res = await paymentAPI.createInvoiceRequest({ ...invoiceForm, return_url: `${window.location.origin}/payment/result` })
    const payment = res.data.payment
    invoiceDialog.value = false
    if (payment.qr_code) {
      await router.push({ path: '/payment/qrcode', query: { order_id: String(payment.order_id), qr: payment.qr_code, pay_url: payment.pay_url || '', payment_type: payment.payment_type || invoiceForm.payment_type, expires_at: payment.expires_at } })
    } else if (payment.pay_url) {
      window.location.href = payment.pay_url
    } else {
      await router.push({ path: '/payment/result', query: { order_id: String(payment.order_id), out_trade_no: payment.out_trade_no || '' } })
    }
  } catch (err: unknown) { appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error'))) }
  finally { invoiceSubmitting.value = false }
}

function handleCancel(orderId: number) { cancelTargetId.value = orderId }

async function confirmCancel() {
  const orderId = cancelTargetId.value
  if (!orderId) return
  actionLoading.value = true
  try {
    const res = await paymentAPI.cancelOrder(orderId)
    if (res.data.message === 'cancelled') {
      markOrderCancelled(orderId)
      appStore.showSuccess(t('common.success'))
    } else if (res.data.message === 'already_paid') {
      appStore.showInfo(t('payment.status.paid'))
    }
    cancelTargetId.value = null
    await fetchOrders()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    actionLoading.value = false
  }
}

function reconcileOrders(items: PaymentOrder[]): PaymentOrder[] {
  return items.map((order) => {
    if (locallyCancelledOrderIds.value.has(order.id) && order.status === 'PENDING') {
      return { ...order, status: 'CANCELLED' }
    }
    if (order.status !== 'PENDING') {
      locallyCancelledOrderIds.value.delete(order.id)
    }
    return order
  })
}

function markOrderCancelled(orderId: number) {
  locallyCancelledOrderIds.value.add(orderId)
  orders.value = orders.value.map((order) => (
    order.id === orderId ? { ...order, status: 'CANCELLED' } : order
  ))
}

function openRefundDialog(order: PaymentOrder) { refundTarget.value = order; refundReason.value = '' }

async function confirmRefund() {
  if (!refundTarget.value || !refundReason.value.trim()) return
  actionLoading.value = true
  try {
    await paymentAPI.requestRefund(refundTarget.value.id, { reason: refundReason.value.trim() })
    appStore.showSuccess(t('common.success'))
    refundTarget.value = null
    refundReason.value = ''
    await fetchOrders()
  } catch (err: unknown) {
    appStore.showError(extractI18nErrorMessage(err, t, 'payment.errors', t('common.error')))
  } finally {
    actionLoading.value = false
  }
}

function canRequestRefund(order: PaymentOrder): boolean {
  if (order.status !== 'COMPLETED') return false
  if (order.order_type === 'invoice') return false
  if (!order.provider_instance_id) return false
  return refundEligibleProviders.value.has(order.provider_instance_id)
}

async function loadRefundEligibility() {
  try {
    const res = await paymentAPI.getRefundEligibleProviders()
    refundEligibleProviders.value = new Set(res.data.provider_instance_ids || [])
  } catch { /* ignore — default to hiding refund button */ }
}

onMounted(() => { fetchOrders(); loadRefundEligibility() })
</script>
