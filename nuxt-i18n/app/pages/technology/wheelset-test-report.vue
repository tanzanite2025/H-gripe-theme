<template>
  <div class="technology-wheelset-test-report-page">
    <SupportWheelsetTestReportSection heading-tag="h1" />
  </div>
</template>

<script setup lang="ts">
import { watch } from 'vue'
import { definePageMeta, useHead, useI18n } from '#imports'
import SupportWheelsetTestReportSection from '~/components/SupportWheelsetTestReportSection.vue'
import { usePageMessages } from '~/composables/usePageMessages'

definePageMeta({
  layout: 'products',
  footerLabelKey: 'supportTestReport.tabs.wheelset.label',
  footerLabelFallback: 'Wheelset Test',
})

const { locale, t } = useI18n()
const { loadPageMessages } = usePageMessages('supportTestReport')
await loadPageMessages(locale.value)
watch(locale, nextLocale => { void loadPageMessages(nextLocale) })

useHead(() => ({
  title: t('supportTestReport.tabs.wheelset.label'),
  meta: [{ name: 'description', content: t('supportTestReport.tabs.wheelset.description') }],
}))
</script>
