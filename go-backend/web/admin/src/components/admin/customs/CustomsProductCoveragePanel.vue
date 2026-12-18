<template>
  <Card class="overflow-hidden">
    <CardHeader class="border-b">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <CardTitle>{{ t('customsCenter.coverage.title') }}</CardTitle>
          <CardDescription>{{ t('customsCenter.coverage.description') }}</CardDescription>
        </div>
        <div class="flex items-center gap-2">
          <span class="rounded-full bg-amber-500/10 px-2.5 py-1 text-[14px] font-semibold text-amber-700">
            {{ t('customsCenter.coverage.currentCount', { count: productTotal }) }}
          </span>
          <Button variant="ghost" size="icon" :aria-label="t('customsCenter.coverage.refresh')" @click="emit('refresh')">
            <RefreshCw class="size-4" :class="{ 'animate-spin': productLoading }" />
          </Button>
        </div>
      </div>
    </CardHeader>
    <CardContent class="space-y-3 p-4">
      <div class="grid gap-3 md:grid-cols-[minmax(0,1fr)_12rem_auto]">
        <div class="relative">
          <Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
          <Input
            v-model="filters.search"
            class="pl-9"
            :placeholder="t('customsCenter.coverage.searchPlaceholder')"
            @keyup.enter="emit('apply')"
          />
        </div>
        <Select v-model="filters.customs_status">
          <SelectTrigger><SelectValue :placeholder="t('customsCenter.coverage.status')" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="incomplete">{{ t('customsCenter.coverage.statusOptions.incomplete') }}</SelectItem>
            <SelectItem value="complete">{{ t('customsCenter.coverage.statusOptions.complete') }}</SelectItem>
            <SelectItem value="missing_hs_code">{{ t('customsCenter.coverage.statusOptions.missingHs') }}</SelectItem>
            <SelectItem value="missing_cn_code">{{ t('customsCenter.coverage.statusOptions.missingCn') }}</SelectItem>
            <SelectItem value="missing_country_of_origin">{{ t('customsCenter.coverage.statusOptions.missingOrigin') }}</SelectItem>
            <SelectItem value="missing_customs_description">{{ t('customsCenter.coverage.statusOptions.missingDescription') }}</SelectItem>
            <SelectItem value="all">{{ t('customsCenter.coverage.statusOptions.all') }}</SelectItem>
          </SelectContent>
        </Select>
        <Button :disabled="productLoading" @click="emit('apply')">
          <Search class="size-4" />
          {{ t('customsCenter.coverage.filter') }}
        </Button>
      </div>

      <div class="overflow-x-auto rounded-lg border">
        <table class="w-full min-w-[640px] text-sm">
          <thead class="bg-muted/40 text-left text-[14px] text-muted-foreground">
            <tr>
              <th class="px-3 py-2.5 font-medium">{{ t('customsCenter.coverage.columns.product') }}</th>
              <th class="px-3 py-2.5 font-medium">{{ t('customsCenter.coverage.columns.status') }}</th>
              <th class="px-3 py-2.5 font-medium">{{ t('customsCenter.coverage.columns.missingFields') }}</th>
              <th class="px-3 py-2.5 text-right font-medium">{{ t('customsCenter.coverage.columns.actions') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y">
            <tr v-if="productLoading">
              <td colspan="4" class="px-3 py-10 text-center text-sm text-muted-foreground">{{ t('common.loading') }}…</td>
            </tr>
            <tr v-else-if="!productRows.length">
              <td colspan="4" class="px-3 py-10 text-center text-sm text-muted-foreground">{{ t('customsCenter.coverage.empty') }}</td>
            </tr>
            <tr v-for="product in productRows" v-else :key="product.id" class="align-top">
              <td class="px-3 py-3">
                <p class="font-semibold">{{ product.name }}</p>
                <p class="mt-1 font-mono text-[14px] text-muted-foreground">{{ product.sku }}</p>
              </td>
              <td class="px-3 py-3">
                <span
                  class="inline-flex items-center gap-1 rounded-full px-2 py-1 text-[14px] font-medium"
 :class="missingFields(product).length ? 'bg-amber-500/10 text-amber-700': 'bg-emerald-500/10 text-emerald-700'"
                >
                  <CircleAlert v-if="missingFields(product).length" class="size-3.5" />
                  <CheckCircle2 v-else class="size-3.5" />
                  {{ missingFields(product).length ? t('customsCenter.coverage.incomplete') : t('customsCenter.coverage.complete') }}
                </span>
              </td>
              <td class="px-3 py-3">
                <div v-if="missingFields(product).length" class="flex flex-wrap gap-1.5">
                  <span
                    v-for="field in missingFields(product)"
                    :key="field"
                    class="rounded-full bg-amber-500/10 px-2 py-0.5 text-[14px] text-amber-700"
                  >
                    {{ customsFieldLabel(field) }}
                  </span>
                </div>
                <span v-else class="text-[14px] text-muted-foreground">{{ t('customsCenter.coverage.completeFields') }}</span>
              </td>
              <td class="px-3 py-3 text-right">
                <Button variant="outline" size="sm" @click="emit('edit-product', product)">
                  <Pencil class="size-3.5" />
                  {{ t('customsCenter.coverage.completeAction') }}
                </Button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <AdminPagination
        :page="productPage"
        :page-size="productPageSize"
        :total="productTotal"
        @update:page="emit('update:page', $event)"
        @update:page-size="emit('update:page-size', $event)"
      />
    </CardContent>
  </Card>
</template>

<script setup lang="ts">
import { CheckCircle2, CircleAlert, Pencil, RefreshCw, Search } from '@lucide/vue'
import AdminPagination from '@/components/admin/AdminPagination.vue'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { customsFieldDefinitions, missingCustomsFields, type CustomsProductFilters } from '@/modules/customs/customsClassificationTypes'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

withDefaults(defineProps<{
  productRows?: Record<string, any>[]
  productLoading?: boolean
  productPage?: number
  productPageSize?: number
  productTotal?: number
  filters: CustomsProductFilters
}>(), {
  productRows: () => [],
  productLoading: false,
  productPage: 1,
  productPageSize: 20,
  productTotal: 0,
})

const emit = defineEmits<{
  (event: 'refresh'): void
  (event: 'apply'): void
  (event: 'update:page', page: number): void
  (event: 'update:page-size', pageSize: number): void
  (event: 'edit-product', product: Record<string, any>): void
}>()

const missingFields = missingCustomsFields
const customsFieldLabel = (label: string): string => {
  const field = customsFieldDefinitions.find((definition) => definition.label === label)
  return field ? t(`customsCenter.coverage.fields.${field.key}`) : label
}
</script>
