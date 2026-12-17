<template>
  <AdminFilterPanel>
    <form class="grid grid-cols-1 gap-3 md:grid-cols-2 xl:grid-cols-4 2xl:grid-cols-[minmax(260px,1.6fr)_repeat(8,minmax(112px,1fr))_auto]" @submit.prevent="emit('apply')">
      <label class="space-y-1 block md:col-span-2 xl:col-span-1">
        <span class="block whitespace-nowrap text-[14px] font-black text-muted-foreground/70">搜索</span>
        <div class="relative">
          <Search class="pointer-events-none absolute left-3 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground/60" />
          <Input v-model="filters.search" class="h-9 pl-9" placeholder="邮箱、用户 ID、访客标识、购物车会话、地区" />
        </div>
      </label>

      <AdminFilterSelect v-model="filters.identity" label="身份" :options="identityOptions" />
      <AdminFilterSelect v-model="filters.email" label="邮箱" :options="emailOptions" />
      <AdminFilterSelect v-model="filters.cartSession" label="购物车" :options="cartOptions" />
      <AdminFilterSelect v-model="filters.customerServiceVisitor" label="聊天" :options="chatOptions" />
      <AdminFilterSelect v-model="filters.lastSeen" label="最近活跃" :options="lastSeenOptions" />
      <AdminFilterSelect v-model="filters.lastMeaningful" label="最近有效活动" :options="lastSeenOptions" />
      <AdminFilterSelect v-model="filters.status" label="状态" :options="statusOptions" />

      <label class="space-y-1 block">
        <span class="block whitespace-nowrap text-[14px] font-black text-muted-foreground/70">国家/地区</span>
        <Input v-model="filters.countryCode" class="h-9 font-mono uppercase" placeholder="US" maxlength="8" />
      </label>

      <label class="space-y-1 block">
        <span class="block select-none whitespace-nowrap text-[14px] font-black text-transparent">操作</span>
        <div class="flex items-center gap-2">
          <Button type="submit" class="h-9 rounded-full px-3 font-black text-[14px]" :disabled="loading">
            <Search class="size-3.5" />
            查询
          </Button>
          <Button type="button" variant="outline" class="h-9 rounded-full px-3 font-black text-[14px]" @click="emit('reset')">
            <RotateCcw class="size-3.5" />
            重置
          </Button>
        </div>
      </label>
    </form>
  </AdminFilterPanel>
</template>

<script setup lang="ts">
import { RotateCcw, Search } from '@lucide/vue'
import AdminFilterPanel from '@/components/admin/AdminFilterPanel.vue'
import AdminFilterSelect from '@/components/admin/AdminFilterSelect.vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'

interface VisitorProfileFilters {
  search: string
  identity: string
  email: string
  cartSession: string
  customerServiceVisitor: string
  lastSeen: string
  lastMeaningful: string
  status: string
  countryCode: string
  locale: string
}

const props = withDefaults(defineProps<{
  filters: VisitorProfileFilters
  loading?: boolean
}>(), {
  loading: false,
})

const emit = defineEmits<{
  (event: 'apply'): void
  (event: 'reset'): void
}>()

const identityOptions = [
  { label: '全部', value: 'all' },
  { label: '会员', value: 'account' },
  { label: '匿名', value: 'anonymous' },
]
const emailOptions = [
  { label: '全部', value: 'all' },
  { label: '已采集', value: 'yes' },
  { label: '未采集', value: 'no' },
]
const cartOptions = [
  { label: '全部', value: 'all' },
  { label: '已绑定', value: 'yes' },
  { label: '未绑定', value: 'no' },
]
const chatOptions = cartOptions
const statusOptions = [
  { label: '有效', value: 'active' },
  { label: '全部', value: 'all' },
  { label: '候选', value: 'candidate' },
  { label: '归档', value: 'archived' },
  { label: '抑制', value: 'suppressed' },
]
const lastSeenOptions = [
  { label: '全部', value: 'all' },
  { label: '24小时', value: '24h' },
  { label: '7天', value: '7d' },
  { label: '30天', value: '30d' },
]
</script>
