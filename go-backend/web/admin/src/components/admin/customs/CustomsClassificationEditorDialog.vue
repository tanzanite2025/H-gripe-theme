<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent class="max-w-3xl">
      <DialogHeader>
        <DialogTitle>{{ form.id ? t('customsCenter.editor.editTitle') : t('customsCenter.editor.createTitle') }}</DialogTitle>
        <DialogDescription>{{ t('customsCenter.editor.description') }}</DialogDescription>
      </DialogHeader>
      <div v-if="form.id" class="rounded-md border bg-muted/30 px-3 py-2 text-[14px] text-muted-foreground">
        <p>{{ t('customsCenter.editor.verifiedThrough', { date: formatCustomsVerificationDate(form.verified_at) }) }}</p>
        <p class="mt-1">
          {{ t('customsCenter.editor.reviewDue', { date: formatCustomsVerificationDate(form.review_due_at) }) }}
          <span
            class="ml-1 inline-flex rounded-full border px-2 py-0.5 font-medium"
            :class="getCustomsReviewLifecycleStatusBadgeClass(getCustomsReviewLifecycleStatus(form.verified_at, form.review_due_at))"
          >
            {{ t(`productManagement.editor.customs.reviewLifecycle.${reviewLifecycleTranslationKey(form.verified_at, form.review_due_at)}`) }}
          </span>
        </p>
        <p class="mt-1">{{ t('customsCenter.editor.reverificationNote') }}</p>
      </div>
      <form class="space-y-4" @submit.prevent="emit('save')">
        <div class="grid gap-4 sm:grid-cols-2">
          <AdminFormField :label="t('customsCenter.editor.name')" required>
            <Input v-model="form.name" :placeholder="t('customsCenter.editor.namePlaceholder')" />
          </AdminFormField>
          <AdminFormField :label="t('customsCenter.editor.slug')" required>
            <Input v-model="form.slug" class="font-mono" :placeholder="t('customsCenter.editor.slugPlaceholder')" />
          </AdminFormField>
          <AdminFormField :label="t('customsCenter.editor.status')">
            <Select v-model="form.status">
              <SelectTrigger><SelectValue /></SelectTrigger>
              <SelectContent>
                <SelectItem value="active">{{ t('common.enabled') }}</SelectItem>
                <SelectItem value="draft">{{ t('customsCenter.templatePanel.status.draft') }}</SelectItem>
                <SelectItem value="paused">{{ t('customsCenter.templatePanel.status.paused') }}</SelectItem>
              </SelectContent>
            </Select>
          </AdminFormField>
          <AdminFormField :label="t('customsCenter.editor.componentKind')" :description="t('customsCenter.editor.componentKindDescription')">
            <Input v-model="form.component_kind" class="font-mono" placeholder="rim" />
          </AdminFormField>
          <AdminFormField :label="t('customsCenter.editor.material')" :description="t('customsCenter.editor.materialDescription')">
            <Input v-model="form.material" class="font-mono" placeholder="carbon_fiber" />
          </AdminFormField>
          <AdminFormField label="HS Code" required :description="t('customsCenter.editor.hsDescription')">
            <Input v-model="form.hs_code" inputmode="numeric" maxlength="6" class="font-mono" />
          </AdminFormField>
          <AdminFormField label="CN Code" :description="t('customsCenter.editor.cnDescription')">
            <Input v-model="form.cn_code" inputmode="numeric" maxlength="8" class="font-mono" />
          </AdminFormField>
          <AdminFormField :label="t('customsCenter.editor.originCountry')" :description="t('customsCenter.editor.originCountryDescription')">
            <Input v-model="form.country_of_origin" maxlength="2" class="font-mono uppercase" />
          </AdminFormField>
          <AdminFormField :label="t('customsCenter.editor.englishDescription')" class="sm:col-span-2">
            <Input v-model="form.customs_description" maxlength="255" :placeholder="t('customsCenter.editor.englishDescriptionPlaceholder')" />
          </AdminFormField>
          <AdminFormField :label="t('customsCenter.editor.source')">
            <Input v-model="form.source" class="font-mono" placeholder="us_hts" :disabled="form.source === 'built_in'" />
          </AdminFormField>
          <AdminFormField :label="t('customsCenter.editor.sourceCode')">
            <Input v-model="form.source_code" class="font-mono" />
          </AdminFormField>
          <AdminFormField :label="t('customsCenter.editor.usSourceUrl')" :description="t('customsCenter.editor.usSourceUrlDescription')">
            <Input v-model="form.source_url_us" type="url" placeholder="https://hts.usitc.gov/..." />
          </AdminFormField>
          <AdminFormField :label="t('customsCenter.editor.euSourceUrl')">
            <Input v-model="form.source_url_eu" type="url" placeholder="https://ec.europa.eu/taxation_customs/dds2/taric" />
          </AdminFormField>
          <AdminFormField :label="t('customsCenter.editor.ukSourceUrl')">
            <Input v-model="form.source_url_uk" type="url" placeholder="https://www.gov.uk/trade-tariff/..." />
          </AdminFormField>
          <AdminFormField :label="t('customsCenter.editor.notes')" class="sm:col-span-2">
            <Textarea v-model="form.notes" class="min-h-20" :placeholder="t('customsCenter.editor.notesPlaceholder')" />
          </AdminFormField>
          <div class="sm:col-span-2 rounded-lg border border-amber-500/30 bg-amber-500/5 p-3">
            <div class="flex flex-wrap items-center justify-between gap-2">
              <div>
                <p class="text-sm font-semibold">{{ t('customsCenter.editor.tradeRemedySensitivity') }}</p>
                <p class="mt-1 text-[14px] text-muted-foreground">{{ t('customsCenter.editor.tradeRemedyDescription') }}</p>
              </div>
              <Select
                :model-value="form.trade_remedy_risk_level"
                @update:model-value="setTradeRemedyRiskLevel(form, $event)"
              >
                <SelectTrigger class="w-36"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="value in customsTradeRemedyRiskLevelOptions" :key="value" :value="value">
                    {{ t(`productManagement.editor.customs.riskLevels.${value}`) }}
                  </SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="mt-3 grid gap-2 sm:grid-cols-3">
              <label
                v-for="value in customsTradeRemedyRiskTagValues"
                :key="value"
                class="flex items-start gap-2 rounded-md border bg-background/70 px-2.5 py-2 text-[14px]"
              >
                <input
                  type="checkbox"
                  class="mt-0.5 size-3.5 accent-amber-600"
                  :checked="form.trade_remedy_risk_tags.includes(value)"
                  @change="toggleTradeRemedyRiskTag(form, value, $event)"
                />
                <span>{{ t(`productManagement.editor.customs.riskTags.${customsTradeRemedyRiskTagTranslationKeys[value]}`) }}</span>
              </label>
            </div>
            <AdminFormField :label="t('customsCenter.editor.declarationAdvice')" class="mt-3">
              <Textarea
                v-model="form.trade_remedy_declaration_advice"
                class="min-h-28"
                maxlength="4000"
                :placeholder="t('customsCenter.editor.declarationAdvicePlaceholder')"
              />
            </AdminFormField>
          </div>
        </div>
        <DialogFooter>
          <Button type="button" variant="outline" @click="emit('update:open', false)">{{ t('common.cancel') }}</Button>
          <Button type="submit" :disabled="saving">
            <LoaderCircle v-if="saving" class="size-4 animate-spin" />
            {{ t('customsCenter.editor.save') }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { LoaderCircle } from '@lucide/vue'
import AdminFormField from '@/components/admin/AdminFormField.vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'
import {
  type CustomsClassificationForm,
  type CustomsTradeRemedyRiskTag,
  customsTradeRemedyRiskTagTranslationKeys,
} from '@/modules/customs/customsClassificationTypes'
import {
  getCustomsReviewLifecycleStatus,
  getCustomsReviewLifecycleStatusBadgeClass,
} from '@/modules/customs/customsReviewLifecycle'
import { useAdminI18n } from '@/i18n'

withDefaults(defineProps<{
  open: boolean
  form: CustomsClassificationForm
  saving?: boolean
}>(), {
  saving: false,
})
const { t } = useAdminI18n()
const customsTradeRemedyRiskLevelOptions = ['none', 'low', 'medium', 'high', 'critical'] as const
const customsTradeRemedyRiskTagValues = ['eu_anti_dumping_attention', 'eu_complete_wheelset_anti_circumvention', 'us_section_301_list_3_review'] as const

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'save'): void
}>()

const formatCustomsVerificationDate = (value: string | null | undefined) => (
  value ? value.slice(0, 10) : t('customsCenter.templatePanel.notRecorded')
)

const reviewLifecycleTranslationKey = (verifiedAt: string | null | undefined, reviewDueAt: string | null | undefined): string => ({
  healthy: 'healthy',
  expiring_soon: 'expiringSoon',
  expired: 'expired',
  pending: 'pending',
}[getCustomsReviewLifecycleStatus(verifiedAt, reviewDueAt)])

const toggleTradeRemedyRiskTag = (form: CustomsClassificationForm, tag: CustomsTradeRemedyRiskTag, event: Event): void => {
  const checked = (event.target as HTMLInputElement | null)?.checked === true
  const tags = new Set(form.trade_remedy_risk_tags)
  if (checked) tags.add(tag)
  else tags.delete(tag)
  form.trade_remedy_risk_tags = Array.from(tags) as CustomsTradeRemedyRiskTag[]
}

const setTradeRemedyRiskLevel = (form: CustomsClassificationForm, value: unknown): void => {
  form.trade_remedy_risk_level = String(value) as CustomsClassificationForm['trade_remedy_risk_level']
}
</script>
