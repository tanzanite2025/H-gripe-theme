<template>
  <AdminFormSection :title="t('productManagement.editor.publishing.title')" :description="description || t('productManagement.editor.publishing.description')">
    <div class="grid gap-4 md:grid-cols-2">
      <div v-if="notice" class="md:col-span-2 rounded-lg border bg-muted/30 px-3 py-2.5 text-[14px] text-muted-foreground">
        {{ notice }}
      </div>
      <AdminFormField :label="t('productManagement.editor.publishing.status')" required>
        <Select v-model="form.status">
          <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
          <SelectContent>
            <SelectItem value="active">{{ t('productManagement.editor.publishing.listed') }}</SelectItem>
            <SelectItem value="inactive">{{ t('productManagement.editor.publishing.unlisted') }}</SelectItem>
            <SelectItem value="out_of_stock">{{ t('productManagement.editor.publishing.outOfStock') }}</SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.publishing.afterSalesTemplate')">
        <Select :model-value="afterSalesTemplateSelectValue" @update:model-value="emit('product-information-template-select', 'after_sales_template_id', $event)">
          <SelectTrigger class="w-full"><SelectValue :placeholder="t('productManagement.editor.publishing.unset')" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="__none__">{{ t('productManagement.editor.publishing.unset') }}</SelectItem>
            <SelectItem v-for="template in afterSalesTemplates" :key="template.id" :value="String(template.id)">
              {{ template.name }}{{ template.locale ? t('productManagement.editor.publishing.templateLocale', { locale: template.locale }) : '' }}{{ template.is_enabled === false ? t('productManagement.editor.publishing.disabledOption') : '' }}
            </SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
      <AdminFormField :label="t('productManagement.editor.publishing.packagingTemplate')">
        <Select :model-value="packagingTemplateSelectValue" @update:model-value="emit('product-information-template-select', 'packaging_template_id', $event)">
          <SelectTrigger class="w-full"><SelectValue :placeholder="t('productManagement.editor.publishing.unset')" /></SelectTrigger>
          <SelectContent>
            <SelectItem value="__none__">{{ t('productManagement.editor.publishing.unset') }}</SelectItem>
            <SelectItem v-for="template in packagingTemplates" :key="template.id" :value="String(template.id)">
              {{ template.name }}{{ template.locale ? t('productManagement.editor.publishing.templateLocale', { locale: template.locale }) : '' }}{{ template.is_enabled === false ? t('productManagement.editor.publishing.disabledOption') : '' }}
            </SelectItem>
          </SelectContent>
        </Select>
      </AdminFormField>
      <div class="flex items-center justify-between gap-4 rounded-lg border px-3 py-2.5 md:col-span-2">
        <div>
          <Label :for="`${idPrefix}-featured`">{{ t('productManagement.editor.publishing.featured') }}</Label>
          <p class="mt-0.5 text-[14px] text-muted-foreground">{{ t('productManagement.editor.publishing.featuredDescription') }}</p>
        </div>
        <Switch :id="`${idPrefix}-featured`" v-model="form.featured" />
      </div>
    </div>
  </AdminFormSection>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import { Label } from '@/components/ui/label'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Switch } from '@/components/ui/switch'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()

interface TemplateRecord {
  id: number | string
  name: string
  locale?: string
  enabled?: boolean
  is_enabled?: boolean
}

const props = withDefaults(defineProps<{
  form: Record<string, any>
  afterSalesTemplates?: TemplateRecord[]
  packagingTemplates?: TemplateRecord[]
  idPrefix?: string
  description?: string
  notice?: string
}>(), {
  afterSalesTemplates: () => [],
  packagingTemplates: () => [],
  idPrefix: 'product',
  description: '',
  notice: '',
})

const emit = defineEmits<{
  (event: 'product-information-template-select', field: 'after_sales_template_id' | 'packaging_template_id', value: unknown): void
}>()

const afterSalesTemplateSelectValue = computed(() => props.form.after_sales_template_id ? String(props.form.after_sales_template_id) : '__none__')
const packagingTemplateSelectValue = computed(() => props.form.packaging_template_id ? String(props.form.packaging_template_id) : '__none__')
</script>
