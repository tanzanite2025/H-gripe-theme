import { createError, defineEventHandler } from 'h3'
import { useRuntimeConfig } from '#imports'
import { tireSelectionGuideDefaultRimRecommendationInput } from '../../../app/data/tireguides/tireSelectionGuideDefaultRimRecommendationInput'
import type { TireRimReverseSuggestion } from '../../../app/data/tireguides/tireRimWidthReferencePresentation'

// Every language starts from the same public engineering example.
const getCachedTireSelectionGuideDefaultRimRecommendation = defineCachedFunction(
  async (apiOrigin: string): Promise<TireRimReverseSuggestion> => {
    const response = await $fetch<{ data?: TireRimReverseSuggestion }>('/api/v1/engineering/tire-rim/solve', {
      baseURL: apiOrigin,
      method: 'POST',
      body: tireSelectionGuideDefaultRimRecommendationInput,
      timeout: 1500,
      retry: 0,
    })

    if (!response.data) throw new Error('Missing default rim recommendation')
    return response.data
  },
  {
    name: 'tire-selection-guide-default-rim-recommendation',
    maxAge: 600,
    swr: false,
  },
)

export default defineEventHandler(async (event) => {
  const { apiInternalOrigin } = useRuntimeConfig(event)

  try {
    return await getCachedTireSelectionGuideDefaultRimRecommendation(apiInternalOrigin)
  } catch {
    throw createError({ statusCode: 503, statusMessage: 'Default rim recommendation unavailable' })
  }
})
