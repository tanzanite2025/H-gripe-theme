import type {
  WheelsetSelectionAssistantFlow,
  WheelsetSelectionAssistantSource,
  WheelsetSelectionAnswers,
  WheelsetSelectionCompletionStatus,
  WheelsetSelectionKnownSections,
  WheelsetSelectionPathEntry,
  WheelsetSelectionProductQuery,
  WheelsetSelectionRequestDraft,
} from '~/types/wheelsetSelectionAssistant'
import { WHEELSET_SELECTION_REQUEST_MESSAGE_TYPE } from '~/types/wheelsetSelectionAssistant'

interface WheelsetSelectionPayloadInput {
  source: WheelsetSelectionAssistantSource
  flow: WheelsetSelectionAssistantFlow | null
  answers: WheelsetSelectionAnswers
  answerLabels: Record<string, string>
  selectedPath: WheelsetSelectionPathEntry[]
  productQuery: WheelsetSelectionProductQuery
  knownSections?: WheelsetSelectionKnownSections
  unknowns?: string[]
  completionStatus?: WheelsetSelectionCompletionStatus
}

interface BicycleModelWheelsetSelectionPayloadInput {
  source: WheelsetSelectionAssistantSource
  modelLabel: string
  rearWheelSize: string
  rearAxleStandards: string[]
  frontWheelSize: string
  frontAxleStandards: string[]
  productQuery: WheelsetSelectionProductQuery
}

export const buildWheelsetSelectionRequestDraft = (
  input: WheelsetSelectionPayloadInput,
): WheelsetSelectionRequestDraft => {
  const answerLines = input.selectedPath.length
    ? input.selectedPath.map((entry, index) => `${index + 1}. ${entry.label}`).join('\n')
    : 'No fit answers selected yet.'
  const filterLines = Object.entries(input.productQuery.spec_filters)
    .map(([key, values]) => `${key}: ${values.join(', ')}`)
  const message = [
    'Wheelset fit request',
    answerLines,
    filterLines.length ? `Product filters:\n${filterLines.join('\n')}` : 'Product filters: wheelset category only',
  ].join('\n')

  return {
    message,
    message_type: WHEELSET_SELECTION_REQUEST_MESSAGE_TYPE,
    metadata: {
      kind: WHEELSET_SELECTION_REQUEST_MESSAGE_TYPE,
      version: 1,
      source: input.source,
      flow_slug: input.flow?.slug,
      flow_version: input.flow?.version?.version_number,
      completion_status: input.completionStatus || 'partial',
      known_sections: input.knownSections || {},
      answers: input.answers,
      answer_labels: input.answerLabels,
      selected_path: input.selectedPath,
      product_query: input.productQuery,
      unknowns: input.unknowns || [],
      recommended_next_action: 'support_review',
    },
  }
}

export const buildBicycleModelWheelsetSelectionRequestDraft = (
  input: BicycleModelWheelsetSelectionPayloadInput,
): WheelsetSelectionRequestDraft => {
  const answers = {
    bike_model: input.modelLabel,
    rear_wheel_size: input.rearWheelSize,
    rear_axle_standards: input.rearAxleStandards,
    front_wheel_size: input.frontWheelSize,
    front_axle_standards: input.frontAxleStandards,
  }
  const answerLabels = {
    bike_model: input.modelLabel,
    rear_wheel_size: input.rearWheelSize,
    rear_axle_standards: input.rearAxleStandards.join(', '),
    front_wheel_size: input.frontWheelSize,
    front_axle_standards: input.frontAxleStandards.join(', '),
  }
  const message = [
    'Wheelset fit request',
    `Bike model: ${input.modelLabel}`,
    `Rear wheel size: ${input.rearWheelSize}`,
    `Rear axle standards: ${input.rearAxleStandards.join(', ')}`,
    `Front wheel size: ${input.frontWheelSize}`,
    `Front axle standards: ${input.frontAxleStandards.join(', ')}`,
  ].join('\n')

  return {
    message,
    message_type: WHEELSET_SELECTION_REQUEST_MESSAGE_TYPE,
    metadata: {
      kind: WHEELSET_SELECTION_REQUEST_MESSAGE_TYPE,
      version: 1,
      source: input.source,
      completion_status: 'complete',
      known_sections: {},
      answers,
      answer_labels: answerLabels,
      selected_path: [],
      product_query: input.productQuery,
      unknowns: [],
      recommended_next_action: 'support_review',
    },
  }
}
