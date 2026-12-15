<template>
  <AppLayout>
    <div class="mx-auto max-w-7xl space-y-6">
      <section class="relative overflow-hidden rounded-[1.75rem] border border-gray-200/70 bg-white/75 p-6 text-gray-950 shadow-[0_24px_90px_rgba(15,23,42,0.10)] backdrop-blur-2xl dark:border-white/10 dark:bg-slate-950/70 dark:text-white dark:shadow-[0_24px_90px_rgba(0,0,0,0.32)]">
        <div class="absolute right-0 top-0 h-40 w-40 rounded-full bg-cyan-300/25 blur-3xl dark:bg-cyan-400/20"></div>
        <div class="relative flex flex-col justify-between gap-6 md:flex-row md:items-end">
          <div>
            <p class="text-sm font-medium text-cyan-600 dark:text-cyan-300">{{ $t('dashboard.platformEyebrow') }}</p>
            <h2 class="mt-2 text-3xl font-semibold tracking-tight sm:text-4xl">{{ $t('dashboard.title') }}</h2>
            <p class="mt-3 max-w-2xl text-sm leading-6 text-gray-600 dark:text-slate-400">{{ $t('dashboard.welcomeMessage') }}</p>
          </div>
          <button class="btn btn-secondary" @click="refreshAll">
            {{ $t('common.refresh') }}
          </button>
        </div>
      </section>
      <div v-if="loading" class="flex items-center justify-center py-12"><LoadingSpinner /></div>
      <template v-else-if="stats">
        <UserDashboardStats :stats="stats" :balance="paidBalance" :display-balance="dashboardBalance" :free-quota="freeQuotaAmount" :is-simple="authStore.isSimpleMode" />
        <UserDashboardCharts v-model:startDate="startDate" v-model:endDate="endDate" v-model:granularity="granularity" :loading="loadingCharts" :trend="trendData" :models="modelStats" @dateRangeChange="loadCharts" @granularityChange="loadCharts" @refresh="refreshAll" />
        <div class="grid grid-cols-1 gap-6 lg:grid-cols-3">
          <div class="lg:col-span-2"><UserDashboardRecentUsage :data="recentUsage" :loading="loadingUsage" /></div>
          <div class="lg:col-span-1"><UserDashboardQuickActions /></div>
        </div>
      </template>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'; import { useAuthStore, useFreeQuotaStore } from '@/stores'; import { usageAPI, type UserDashboardStats as UserStatsType } from '@/api/usage'
import AppLayout from '@/components/layout/AppLayout.vue'; import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import UserDashboardStats from '@/components/user/dashboard/UserDashboardStats.vue'; import UserDashboardCharts from '@/components/user/dashboard/UserDashboardCharts.vue'
import UserDashboardRecentUsage from '@/components/user/dashboard/UserDashboardRecentUsage.vue'; import UserDashboardQuickActions from '@/components/user/dashboard/UserDashboardQuickActions.vue'
import type { UsageLog, TrendDataPoint, ModelStat } from '@/types'

const authStore = useAuthStore(); const freeQuotaStore = useFreeQuotaStore(); const user = computed(() => authStore.user)
const stats = ref<UserStatsType | null>(null); const loading = ref(false); const loadingUsage = ref(false); const loadingCharts = ref(false)
const trendData = ref<TrendDataPoint[]>([]); const modelStats = ref<ModelStat[]>([]); const recentUsage = ref<UsageLog[]>([])
const paidBalance = computed(() => (freeQuotaStore.loaded ? freeQuotaStore.summary.balance_amount : (user.value?.balance ?? 0)))
const freeQuotaAmount = computed(() => (freeQuotaStore.loaded ? freeQuotaStore.summary.free_quota_amount : 0))
const dashboardBalance = computed(() => (freeQuotaStore.loaded ? freeQuotaStore.summary.total_amount : (user.value?.balance ?? 0)))

const formatLD = (d: Date) => d.toISOString().split('T')[0]
const startDate = ref(formatLD(new Date(Date.now() - 6 * 86400000))); const endDate = ref(formatLD(new Date())); const granularity = ref('day')

const loadStats = async () => { loading.value = true; try { await authStore.refreshUser(); if (authStore.user?.balance != null) { freeQuotaStore.setBalanceAmount(authStore.user.balance) }; await freeQuotaStore.fetchSummary(true).catch((error) => { console.error('Failed to fetch free quota summary:', error) }); stats.value = await usageAPI.getDashboardStats() } catch (error) { console.error('Failed to load dashboard stats:', error) } finally { loading.value = false } }
const loadCharts = async () => { loadingCharts.value = true; try { const res = await Promise.all([usageAPI.getDashboardTrend({ start_date: startDate.value, end_date: endDate.value, granularity: granularity.value as any }), usageAPI.getDashboardModels({ start_date: startDate.value, end_date: endDate.value })]); trendData.value = res[0].trend || []; modelStats.value = res[1].models || [] } catch (error) { console.error('Failed to load charts:', error) } finally { loadingCharts.value = false } }
const loadRecent = async () => { loadingUsage.value = true; try { const res = await usageAPI.getByDateRange(startDate.value, endDate.value); recentUsage.value = res.items.slice(0, 5) } catch (error) { console.error('Failed to load recent usage:', error) } finally { loadingUsage.value = false } }
const refreshAll = () => { loadStats(); loadCharts(); loadRecent() }

onMounted(() => { refreshAll() })
</script>
