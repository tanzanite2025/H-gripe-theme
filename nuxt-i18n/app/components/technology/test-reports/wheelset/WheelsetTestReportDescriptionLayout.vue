<template>
  <TestReportDescriptionVideoAndFourPhotoGridLayout
    :heading-tag="props.headingTag"
    :use-page-anchor="props.usePageAnchor"
    :presentation="props.presentation"
    :test-definition="testDefinition"
    message-namespace="testReportWheelset"
  >
    <template #header-actions>
      <slot name="header-actions" />
    </template>
  </TestReportDescriptionVideoAndFourPhotoGridLayout>
</template>

<script setup lang="ts">
import TestReportDescriptionVideoAndFourPhotoGridLayout from '~/components/TestReportDescriptionVideoAndFourPhotoGridLayout.vue'
import { getWheelsetTestReportTestDefinition, type WheelsetTestReportTestId } from '~/data/wheelsetTestReportTestDefinitions'
import type { TestReportBlockPresentationProps } from '~/types/testReportBlock'

const props = defineProps<TestReportBlockPresentationProps & {
  testId: WheelsetTestReportTestId
}>()

const testDefinition = getWheelsetTestReportTestDefinition(props.testId)
</script>
