<template>
  <WheelsetTestReportDescriptionLayout v-bind="props" test-id="environmental">
    <template #header-actions><slot name="header-actions" /></template>
  </WheelsetTestReportDescriptionLayout>
</template>

<script setup lang="ts">
import WheelsetTestReportDescriptionLayout from '~/components/technology/test-reports/wheelset/WheelsetTestReportDescriptionLayout.vue'
import type { TestReportBlockPresentationProps } from '~/types/testReportBlock'

const props = defineProps<TestReportBlockPresentationProps>()
</script>
