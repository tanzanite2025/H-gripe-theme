import type {
  SpokeCalculatorSelectOption,
  SpokeCalculatorTopologyDistribution,
  SpokeCalculatorTopologySummary,
  SpokeHeadType,
} from '../types/spokeCalculator'

interface UnknownRecord {
  [key: string]: unknown
}

const isRecord = (value: unknown): value is UnknownRecord => (
  typeof value === 'object' && value !== null && !Array.isArray(value)
)

const requireFiniteInteger = (value: unknown, field: string): number => {
  if (typeof value !== 'number' || !Number.isInteger(value) || value < 0) {
    throw new Error(`Invalid wheelset lacing topology ${field}`)
  }
  return value
}

const requireString = (value: unknown, field: string): string => {
  if (typeof value !== 'string' || value.trim() === '') {
    throw new Error(`Invalid wheelset lacing topology ${field}`)
  }
  return value
}

const requireDistribution = (value: unknown): SpokeCalculatorTopologyDistribution => {
  if (value === 'symmetric_1to1' || value === 'uniform_2to1' || value === 'g3_2to1') {
    return value
  }
  throw new Error('Invalid wheelset lacing topology distribution')
}

const requireSpokeHeadStyle = (value: unknown, topologyId: string): SpokeHeadType => {
  if (value === 'j_bend' || value === 'straight_pull') {
    return value
  }
  throw new Error(`Invalid wheelset lacing topology ${topologyId}.spoke_head_style`)
}

const requireArrayLength = (value: unknown, field: string): number => {
  if (!Array.isArray(value)) {
    throw new Error(`Invalid wheelset lacing topology ${field}`)
  }
  return value.length
}

/**
 * Validates and normalizes the canonical wheelset-lacing catalog response.
 * The API owns supported topology facts; this projection retains every field
 * needed to label and select a topology without reconstructing its identity.
 */
export const normalizeWheelsetLacingTopologyCatalogResponse = (
  payload: unknown,
): SpokeCalculatorTopologySummary[] => {
  if (!isRecord(payload) || !isRecord(payload.data) || !Array.isArray(payload.data.topologies)) {
    throw new Error('Wheelset lacing topology response is malformed')
  }

  const topologyIds = new Set<string>()
  return payload.data.topologies.map((value, index) => {
    if (!isRecord(value)) {
      throw new Error(`Wheelset lacing topology ${index} is malformed`)
    }

    const topologyId = requireString(value.topology_id, `${index}.topology_id`)
    if (topologyIds.has(topologyId)) {
      throw new Error(`Wheelset lacing topology catalog contains duplicate ID ${topologyId}`)
    }
    topologyIds.add(topologyId)

    const holeCount = requireFiniteInteger(value.hole_count, `${topologyId}.hole_count`)
    const cross = requireFiniteInteger(value.cross, `${topologyId}.cross`)
    const selection = requireString(value.selection, `${topologyId}.selection`)
    const distribution = requireDistribution(value.distribution)
    const spokeHeadStyle = requireSpokeHeadStyle(value.spoke_head_style, topologyId)
    const sideACount = requireArrayLength(value.hub_holes_a, `${topologyId}.hub_holes_a`)
    const sideBCount = requireArrayLength(value.hub_holes_b, `${topologyId}.hub_holes_b`)
    const straightPullUsesPairedHoles = spokeHeadStyle === 'straight_pull' && cross !== 0
    const expectedSideCounts = distribution === 'symmetric_1to1'
      ? {
        sideA: holeCount / (straightPullUsesPairedHoles ? 4 : 2),
        sideB: holeCount / (straightPullUsesPairedHoles ? 4 : 2),
      }
      : distribution === 'uniform_2to1'
        ? {
          sideA: Math.round(holeCount * (spokeHeadStyle === 'straight_pull' ? 1 / 3 : 2 / 3)),
          sideB: Math.round(holeCount * (spokeHeadStyle === 'straight_pull' ? 1 / 6 : 1 / 3)),
        }
        : {
          sideA: holeCount / 3,
          sideB: holeCount / 3,
        }
    if (!Number.isInteger(expectedSideCounts.sideA)
      || !Number.isInteger(expectedSideCounts.sideB)
      || sideACount !== expectedSideCounts.sideA
      || sideBCount !== expectedSideCounts.sideB) {
      throw new Error(`Wheelset lacing topology ${topologyId} has inconsistent side counts`)
    }

    return {
      topologyId,
      selection,
      holeCount,
      cross,
      distribution,
      spokeHeadStyle,
      displayLayout: requireString(value.display_layout, `${topologyId}.display_layout`),
      sideACount,
      sideBCount,
    }
  })
}

const topologyRatioLabel = (distribution: SpokeCalculatorTopologyDistribution) => {
  if (distribution === 'g3_2to1') return 'G3 · 2:1'
  if (distribution === 'uniform_2to1') return '2:1'
  return '1:1'
}


export const createWheelsetLacingTopologySelectOptions = (
  summaries: SpokeCalculatorTopologySummary[],
): SpokeCalculatorSelectOption[] => summaries.map(summary => ({
  value: summary.topologyId,
  label: `${summary.holeCount}H · ${topologyRatioLabel(summary.distribution)} · ${summary.cross}X`,
}))
