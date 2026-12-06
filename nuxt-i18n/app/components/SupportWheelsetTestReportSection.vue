<template>
  <div class="support-wheelset-test-report rounded-2xl bg-[var(--tz-card-surface)] shadow-md p-3 md:p-6">
    <component :is="headingTag" class="support-section__title text-center">
      {{ t('testReportWheelset.title') }}
    </component>

    <p class="support-section__body mt-4 text-center">
      {{ t('testReportWheelset.intro') }}
    </p>

    <div class="mt-3 flex justify-center">
      <div class="support-wheelset-test-report__assembly-note rounded-full px-3 py-1 text-center text-[14px]">
        <span>{{ t('testReportWheelset.assemblyNote.prefix') }}</span>
        <NuxtLink
          :to="localePath('/technology/wheel-building-quality-checks')"
          class="support-wheelset-test-report__assembly-note-action ms-1 underline underline-offset-2 transition-colors duration-150"
        >
          {{ t('testReportWheelset.assemblyNote.link') }}
        </NuxtLink>
      </div>
    </div>

    <TestReportTabbedTestSelection
      :tests="wheelsetTestReportTestDefinitions"
      message-namespace="testReportWheelset"
    >
      <template #default="{ test }">
        <component
          :is="wheelsetTestComponents[test.id]"
          :heading-tag="headingTag === 'h1' ? 'h2' : 'h4'"
          use-page-anchor
        />
      </template>
    </TestReportTabbedTestSelection>

    <div class="support-wheelset-test-report__disclaimer mt-6 rounded-lg px-4 py-3 text-sm leading-relaxed">
      <component :is="headingTag === 'h1' ? 'h2' : 'h4'" class="support-wheelset-test-report__disclaimer-label mb-3 font-semibold">
        {{ t('testReportWheelset.disclaimer.title') }}
      </component>
      <p class="mb-2">{{ t('testReportWheelset.disclaimer.body.0') }}</p>
      <p>{{ t('testReportWheelset.disclaimer.body.1') }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { watch, type Component } from 'vue'
import { useI18n, useLocalePath } from '#imports'
import TestReportTabbedTestSelection from '~/components/technology/test-reports/TestReportTabbedTestSelection.vue'
import WheelsetBrakingPerformanceTestReportBlock from '~/components/technology/test-reports/wheelset/WheelsetBrakingPerformanceTestReportBlock.vue'
import WheelsetDynamicBalanceTestReportBlock from '~/components/technology/test-reports/wheelset/WheelsetDynamicBalanceTestReportBlock.vue'
import WheelsetEnvironmentalDurabilityTestReportBlock from '~/components/technology/test-reports/wheelset/WheelsetEnvironmentalDurabilityTestReportBlock.vue'
import WheelsetFatigueTestReportBlock from '~/components/technology/test-reports/wheelset/WheelsetFatigueTestReportBlock.vue'
import WheelsetLateralLoadTestReportBlock from '~/components/technology/test-reports/wheelset/WheelsetLateralLoadTestReportBlock.vue'
import WheelsetTorsionalStiffnessTestReportBlock from '~/components/technology/test-reports/wheelset/WheelsetTorsionalStiffnessTestReportBlock.vue'
import { usePageMessages } from '~/composables/usePageMessages'
import { wheelsetTestReportTestDefinitions, type WheelsetTestReportTestId } from '~/data/wheelsetTestReportTestDefinitions'

const { headingTag = 'h3' } = defineProps<{
  headingTag?: 'h1' | 'h2' | 'h3'
}>()

const localePath = useLocalePath()
const { locale, t } = useI18n()
const { loadPageMessages } = usePageMessages('testReportWheelset')

const wheelsetTestComponents = {
  lateral: WheelsetLateralLoadTestReportBlock,
  torsional: WheelsetTorsionalStiffnessTestReportBlock,
  environmental: WheelsetEnvironmentalDurabilityTestReportBlock,
  balance: WheelsetDynamicBalanceTestReportBlock,
  fatigue: WheelsetFatigueTestReportBlock,
  braking: WheelsetBrakingPerformanceTestReportBlock,
} satisfies Record<WheelsetTestReportTestId, Component>

await loadPageMessages(locale.value)

watch(locale, (nextLocale) => {
  void loadPageMessages(nextLocale)
})
</script>

<style scoped>
.support-section__title {
  margin: 0 0 0.5rem;
  font-size: var(--tz-type-section-title);
  line-height: 1.35;
  font-weight: 600;
  color: var(--tz-text-primary);
}

.support-section__body {
  margin: 0;
  font-size: 0.9rem;
  line-height: 1.6;
  color: var(--tz-text-secondary);
}

.support-wheelset-test-report__assembly-note {
  border: 1px solid rgba(5, 150, 105, 0.28);
  background: rgba(5, 150, 105, 0.04);
  color: var(--tz-text-secondary);
}

.support-wheelset-test-report__assembly-note-action {
  color: var(--tz-site-accent);
  text-underline-offset: 0.2em;
}

.support-wheelset-test-report__assembly-note-action:hover {
  color: var(--tz-site-accent-hover);
}

.support-wheelset-test-report__disclaimer {
  border: 1px solid rgba(5, 150, 105, 0.22);
  background: rgba(5, 150, 105, 0.04);
  color: var(--tz-text-secondary);
}

.support-wheelset-test-report__disclaimer-label {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  border: 1px solid rgba(5, 150, 105, 0.34);
  border-radius: 9999px;
  padding: 0.22rem 0.7rem;
  background: rgba(0, 0, 0, 0.22);
  color: var(--tz-site-accent);
  font-size: var(--tz-type-micro-label);
  letter-spacing: 0.08em;
  line-height: 1.2;
  text-transform: uppercase;
}

.support-wheelset-test-report__disclaimer-label::before {
  width: 0.38rem;
  height: 0.38rem;
  border-radius: 9999px;
  background: var(--tz-site-accent);
  box-shadow: 0 0 10px rgba(5, 150, 105, 0.7);
  content: '';
}
</style>
