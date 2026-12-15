import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import UserDashboardStats from '../UserDashboardStats.vue'
import type { UserDashboardStats as UserStatsType } from '@/api/usage'

vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params ? `${key}:${JSON.stringify(params)}` : key,
  }),
}))

const baseStats: UserStatsType = {
  total_api_keys: 2,
  active_api_keys: 1,
  total_requests: 10,
  total_input_tokens: 1000,
  total_output_tokens: 500,
  total_cache_creation_tokens: 0,
  total_cache_read_tokens: 0,
  total_tokens: 1500,
  total_cost: 0.1,
  total_actual_cost: 0.1,
  today_requests: 2,
  today_input_tokens: 200,
  today_output_tokens: 100,
  today_cache_creation_tokens: 0,
  today_cache_read_tokens: 0,
  today_tokens: 300,
  today_cost: 0.02,
  today_actual_cost: 0.02,
  total_recharged: 1.0,
  average_duration_ms: 420,
  rpm: 1,
  tpm: 100,
  by_platform: [],
}

describe('UserDashboardStats balance display', () => {
  it('formats negative balance as -$0.09 instead of $-0.09', () => {
    const wrapper = mount(UserDashboardStats, {
      props: {
        stats: baseStats,
        balance: -0.09,
        displayBalance: -0.09,
        freeQuota: 0,
        isSimple: false,
      },
      global: {
        stubs: {
          Icon: true,
        },
      },
    })

    const text = wrapper.text()
    expect(text).toContain('-$0.09')
    expect(text).not.toContain('$-0.09')
    expect(text).toContain('common.available')
  })

  it('shows total headline and paid vs free quota breakdown when freeQuota > 0', () => {
    const wrapper = mount(UserDashboardStats, {
      props: {
        stats: baseStats,
        balance: -0.09,
        displayBalance: 0.91,
        freeQuota: 1.0,
        isSimple: false,
      },
      global: {
        stubs: {
          Icon: true,
        },
      },
    })

    const text = wrapper.text()
    expect(text).toContain('$0.91')
    expect(text).toContain('dashboard.balanceBreakdown:{"paid":"-$0.09","free":"$1.00"}')
    expect(text).not.toContain('$-0.09')
  })

  it('displays $0.00 cleanly when balance is zero', () => {
    const wrapper = mount(UserDashboardStats, {
      props: {
        stats: baseStats,
        balance: 0,
        displayBalance: 0,
        freeQuota: 0,
        isSimple: false,
      },
      global: {
        stubs: {
          Icon: true,
        },
      },
    })

    expect(wrapper.text()).toContain('$0.00')
  })
})
