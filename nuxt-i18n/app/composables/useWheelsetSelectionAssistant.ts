import { computed, ref, watch } from 'vue'
import { useAsyncData, useI18n } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'
import type {
  WheelsetSelectionAnswerValue,
  WheelsetSelectionAnswers,
  WheelsetSelectionAssistantConfig,
  WheelsetSelectionAssistantFlow,
  WheelsetSelectionGraphNode,
  WheelsetSelectionPathEntry,
  WheelsetSelectionProductQuery,
  WheelsetSelectionQuestion,
} from '~/types/wheelsetSelectionAssistant'
import {
  WHEELSET_PRODUCT_CATEGORY_SLUG,
  WHEELSET_SELECTION_ASSISTANT_SLUG,
} from '~/types/wheelsetSelectionAssistant'
import { normalizeStorefrontLocaleCode } from '~/utils/storefrontLocales'
import { toUserFacingApiError } from '~/utils/storefrontApiFailures'

interface AssistantSelectionState {
  nodeKey: string
  optionKey: string
  label: string
  nextNodeKey: string
  unknownAnswerKeys: string[]
  answerEffects: Record<string, WheelsetSelectionAnswerValue>
  queryEffects: {
    keyword?: string
    spec_filters?: Record<string, string[]>
  }
}

const normalizeLocale = (value: unknown) => String(value || '').trim().replace(/-/g, '_').toLowerCase()

const localizedText = (
  value: Record<string, string> | undefined,
  locale: string,
): string => {
  if (!value) return ''
  const normalized = normalizeStorefrontLocaleCode(locale) || normalizeLocale(locale)
  const base = normalized.split('_')[0] || ''
  return String(value[normalized] || value[base] || value.en || '')
}

const cloneFilters = (filters: Record<string, string[]>): Record<string, string[]> => (
  Object.fromEntries(
    Object.entries(filters).map(([key, values]) => [key, [...values]]),
  )
)

const mergeQueryEffects = (
  target: Record<string, string[]>,
  effects: AssistantSelectionState['queryEffects'],
) => {
  for (const [key, values] of Object.entries(effects.spec_filters || {})) {
    const current = target[key] || []
    target[key] = Array.from(new Set([...current, ...values.map(value => String(value).trim()).filter(Boolean)]))
  }
}

export const useWheelsetSelectionAssistant = (
  flowSlug = WHEELSET_SELECTION_ASSISTANT_SLUG,
) => {
  const { locale, t } = useI18n()
  const { request } = useApiRequest()
  const flow = ref<WheelsetSelectionAssistantFlow | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)
  const currentNodeKey = ref('')
  const path = ref<AssistantSelectionState[]>([])

  const assistantConfig = computed<WheelsetSelectionAssistantConfig | null>(() => flow.value?.version?.config || null)
  const nodesByKey = computed(() => new Map(
    (assistantConfig.value?.nodes || []).map(node => [node.key, node]),
  ))
  const currentNode = computed<WheelsetSelectionGraphNode | null>(() => (
    nodesByKey.value.get(currentNodeKey.value) || null
  ))
  const currentQuestion = computed<WheelsetSelectionQuestion | null>(() => {
    const node = currentNode.value
    if (!node || node.type !== 'question') return null
    return {
      key: node.key,
      answerKey: node.answer_key,
      inputMode: node.input_mode,
      prompt: localizedText(node.prompt, String(locale.value)),
      helper: localizedText(node.helper, String(locale.value)) || undefined,
      helpTitle: localizedText(node.help_title, String(locale.value)) || undefined,
      helpBody: localizedText(node.help_body, String(locale.value)) || undefined,
      options: (node.options || []).map(option => ({
        value: option.key,
        label: localizedText(option.label, String(locale.value)) || option.key,
        description: localizedText(option.description, String(locale.value)) || undefined,
      })),
    }
  })

  const answers = computed<WheelsetSelectionAnswers>(() => {
    const result: WheelsetSelectionAnswers = {}
    for (const entry of path.value) {
      Object.assign(result, entry.answerEffects)
    }
    return result
  })

  const answerLabels = computed<Record<string, string>>(() => {
    const result: Record<string, string> = {}
    for (const entry of path.value) {
      for (const key of Object.keys(entry.answerEffects)) {
        result[key] = entry.label
      }
    }
    return result
  })

  const specFilters = computed(() => {
    const result: Record<string, string[]> = {}
    for (const entry of path.value) {
      mergeQueryEffects(result, entry.queryEffects)
    }
    return result
  })

  const keyword = computed(() => {
    const values = path.value
      .map(entry => String(entry.queryEffects.keyword || '').trim())
      .filter(Boolean)
    return Array.from(new Set(values)).join(' ')
  })

  const productQuery = computed<WheelsetSelectionProductQuery>(() => ({
    category_slug: assistantConfig.value?.base_product_query?.category_slug
      || flow.value?.product_category_slug
      || WHEELSET_PRODUCT_CATEGORY_SLUG,
    keyword: keyword.value || undefined,
    spec_filters: cloneFilters(specFilters.value),
  }))

  const selectedPath = computed<WheelsetSelectionPathEntry[]>(() => path.value.map(entry => ({
    node_key: entry.nodeKey,
    option_key: entry.optionKey,
    label: entry.label,
    next_node_key: entry.nextNodeKey,
  })))
  const unknowns = computed(() => path.value.flatMap(entry => (
    entry.unknownAnswerKeys
  )))

  const isComplete = computed(() => (
    Boolean(currentNode.value && currentNode.value.type !== 'question')
    || Boolean(currentNodeKey.value && !currentNode.value)
  ))
  const canGoBack = computed(() => path.value.length > 0)

  const rebuildFromPath = () => {
    const entryNodeKey = assistantConfig.value?.entry_node_key || ''
    const lastEntry = path.value[path.value.length - 1]
    currentNodeKey.value = lastEntry?.nextNodeKey || entryNodeKey
  }

  const reset = () => {
    path.value = []
    currentNodeKey.value = assistantConfig.value?.entry_node_key || ''
  }

  const selectOption = (optionKey: string) => {
    const node = currentNode.value
    const option = node?.options?.find(item => item.key === optionKey)
    if (!node || node.type !== 'question' || !option) return

    const effects = option.query_effects || {}
    const unknownAnswerKey = String(option.unknown_answer_key || '')
    path.value.push({
      nodeKey: node.key,
      optionKey: option.key,
      label: localizedText(option.label, String(locale.value)) || option.key,
      nextNodeKey: String(option.next_node_key || ''),
      unknownAnswerKeys: unknownAnswerKey ? [unknownAnswerKey] : [],
      answerEffects: { ...(option.answer_effects || {}) },
      queryEffects: {
        keyword: effects.keyword,
        spec_filters: cloneFilters(effects.spec_filters || {}),
      },
    })
    rebuildFromPath()
  }

  const selectFrontRearAxleInterfaceStandards = (selection: {
    front: { standardCode: string, label: string }
    rear: { standardCode: string, label: string }
  }) => {
    const node = currentNode.value
    const answerKey = String(node?.answer_key || '').trim()
    const frontStandardCode = String(selection.front.standardCode || '').trim()
    const rearStandardCode = String(selection.rear.standardCode || '').trim()
    if (
      !node
      || node.type !== 'question'
      || node.input_mode !== 'front_rear_axle_interface_select'
      || !answerKey
      || !frontStandardCode
      || !rearStandardCode
    ) return

    const label = `${selection.front.label} / ${selection.rear.label}`
    path.value.push({
      nodeKey: node.key,
      optionKey: `${frontStandardCode}|${rearStandardCode}`,
      label,
      nextNodeKey: String(node.next_node_key || ''),
      unknownAnswerKeys: [
        ...(frontStandardCode === 'unknown' ? ['front_axle'] : []),
        ...(rearStandardCode === 'unknown' ? ['rear_axle'] : []),
      ],
      answerEffects: {
        [answerKey]: {
          front: frontStandardCode,
          rear: rearStandardCode,
        },
      },
      queryEffects: {
        spec_filters: {
          ...(frontStandardCode === 'unknown' ? {} : { front_axle: [frontStandardCode] }),
          ...(rearStandardCode === 'unknown' ? {} : { rear_axle: [rearStandardCode] }),
        },
      },
    })
    rebuildFromPath()
  }

  const goBack = () => {
    if (!path.value.length) return
    path.value = path.value.slice(0, -1)
    rebuildFromPath()
  }

  const jumpToPathIndex = (targetIndex: number) => {
    const normalizedTargetIndex = Math.max(
      0,
      Math.min(Number.isFinite(targetIndex) ? Math.trunc(targetIndex) : 0, path.value.length),
    )

    path.value = path.value.slice(0, normalizedTargetIndex)
    rebuildFromPath()
  }

  const endpoint = flowSlug === WHEELSET_SELECTION_ASSISTANT_SLUG
    ? '/wheelset-fit-questionnaire/current'
    : `/selection-assistant/flows/${encodeURIComponent(flowSlug)}`
  const { data: initialFlow, pending: initialFlowPending, error: initialFlowError, refresh } = useAsyncData<WheelsetSelectionAssistantFlow | null>(
    `wheelset-selection-assistant:${flowSlug}`,
    async () => {
      const response = await request<{ data: WheelsetSelectionAssistantFlow }>(
        endpoint,
        {},
        'Failed to load wheelset selection assistant',
      )
      const nextFlow = response?.data
      if (!nextFlow?.version?.config?.nodes?.length) {
        throw new Error('Published selection assistant is empty.')
      }
      return nextFlow
    },
    { server: true, lazy: false, default: () => null, dedupe: 'defer' },
  )

  const applyFlow = (nextFlow: WheelsetSelectionAssistantFlow | null, cause?: unknown) => {
    if (!nextFlow) {
      flow.value = null
      currentNodeKey.value = ''
      if (cause) {
        error.value = toUserFacingApiError(
          cause,
          t(
            'wheelsetSelectionAssistant.states.unavailable',
            'The fit service is temporarily unavailable. Please try again.',
          ),
        )
      }
      return
    }
    error.value = null
    flow.value = nextFlow
    reset()
  }

  watch(initialFlow, nextFlow => {
    applyFlow(nextFlow, initialFlowError.value)
  }, { immediate: true })
  watch(initialFlowError, cause => {
    if (cause) applyFlow(null, cause)
  }, { immediate: true })
  watch(initialFlowPending, pending => {
    loading.value = pending
  }, { immediate: true })

  const load = async () => {
    error.value = null
    await refresh()
    applyFlow(initialFlow.value, initialFlowError.value)
  }

  return {
    flow,
    config: assistantConfig,
    loading,
    error,
    currentNode,
    currentQuestion,
    currentNodeKey,
    answers,
    answerLabels,
    path: selectedPath,
    productQuery,
    unknowns,
    isComplete,
    canGoBack,
    selectOption,
    selectFrontRearAxleInterfaceStandards,
    goBack,
    jumpToPathIndex,
    reset,
    reload: load,
  }
}

export type WheelsetSelectionAssistantState = ReturnType<typeof useWheelsetSelectionAssistant>
