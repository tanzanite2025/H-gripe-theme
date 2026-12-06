<template>
  <TestReportDescriptionVideoAndFourPhotoGridLayout v-bind="props" :test-definition="crossSectionInspectionDefinition">
    <template #header-actions><slot name="header-actions" /></template>
  </TestReportDescriptionVideoAndFourPhotoGridLayout>
</template>

<script setup lang="ts">
import TestReportDescriptionVideoAndFourPhotoGridLayout from '~/components/TestReportDescriptionVideoAndFourPhotoGridLayout.vue'
import { getRimTestReportTestDefinition } from '~/data/rimTestReportTestDefinitionsAndMediaConfiguration'
import type { TestReportBlockPresentationProps } from '~/types/testReportBlock'

const props = defineProps<TestReportBlockPresentationProps>()
const crossSectionInspectionDefinition = getRimTestReportTestDefinition('rim-cross-section-inspection')
</script>
