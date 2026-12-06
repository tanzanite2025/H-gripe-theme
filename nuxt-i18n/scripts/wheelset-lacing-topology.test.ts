import assert from 'node:assert/strict'
import {
  createWheelsetLacingTopologySelectOptions,
  normalizeWheelsetLacingTopologyCatalogResponse,
} from '../app/utils/wheelsetLacingTopologyCatalog.ts'
import {
  getSupportedWheelsetLacingCrossCounts,
  type WheelsetLacingTopologySelection,
} from '../app/utils/wheelsetLacingSelectionContract.ts'
import {
  resolveWheelsetLacingDisplayGeometryTopologySelection,
  validateWheelsetLacingDisplayGeometryResponse,
  WHEELSET_LACING_DISPLAY_GEOMETRY_CONTRACT_VERSION,
  WHEELSET_LACING_DISPLAY_GEOMETRY_LAYOUT,
  WHEELSET_LACING_SPOKE_HEAD_STYLE,
  type WheelsetLacingDisplayGeometryLayout,
} from '../app/utils/wheelsetLacingDisplayGeometryContract.ts'

const expectedCrossCountsByTopologySelection: ReadonlyArray<readonly [WheelsetLacingTopologySelection, readonly number[]]> = [
  [16, [0, 1]],
  [20, [0, 1, 2]],
  ['21_g3', [2]],
  [24, [0, 1, 2, 3]],
  [28, [0, 1, 2, 3]],
  [32, [0, 1, 2, 3, 4]],
  [36, [0, 1, 2, 3, 4]],
  ['18_2to1', [2]],
  ['24_2to1', [2]],
]

for (const [topologySelection, expectedCrossCounts] of expectedCrossCountsByTopologySelection) {
  assert.deepEqual(
    getSupportedWheelsetLacingCrossCounts(topologySelection),
    expectedCrossCounts,
    `supported cross counts for ${String(topologySelection)}`,
  )
}

assert.deepEqual(
  resolveWheelsetLacingDisplayGeometryTopologySelection('21_g3', 2),
  {
    topologyId: '21h-g3-2to1',
    selection: '21_g3',
    displayLayout: WHEELSET_LACING_DISPLAY_GEOMETRY_LAYOUT.g3TwentyOneHoleTriplet2To1,
    spokeHeadStyle: WHEELSET_LACING_SPOKE_HEAD_STYLE.straightPull,
  },
)
assert.deepEqual(
  resolveWheelsetLacingDisplayGeometryTopologySelection('24_2to1', 2),
  {
    topologyId: '24h-uniform-2to1',
    selection: '24_2to1',
    displayLayout: WHEELSET_LACING_DISPLAY_GEOMETRY_LAYOUT.uniform2To1,
    spokeHeadStyle: WHEELSET_LACING_SPOKE_HEAD_STYLE.jBend,
  },
)
assert.deepEqual(
  resolveWheelsetLacingDisplayGeometryTopologySelection('18_2to1', 2),
  {
    topologyId: '18h-uniform-2to1',
    selection: '18_2to1',
    displayLayout: WHEELSET_LACING_DISPLAY_GEOMETRY_LAYOUT.uniform18H2To1,
    spokeHeadStyle: WHEELSET_LACING_SPOKE_HEAD_STYLE.jBend,
  },
)
assert.deepEqual(
  resolveWheelsetLacingDisplayGeometryTopologySelection(24, 2),
  {
    topologyId: '24h-symmetric-1to1-2x',
    selection: '24',
    displayLayout: WHEELSET_LACING_DISPLAY_GEOMETRY_LAYOUT.symmetric1To1,
    spokeHeadStyle: WHEELSET_LACING_SPOKE_HEAD_STYLE.jBend,
  },
)
assert.deepEqual(
  resolveWheelsetLacingDisplayGeometryTopologySelection(24, 2, WHEELSET_LACING_SPOKE_HEAD_STYLE.straightPull),
  {
    topologyId: '24h-symmetric-1to1-2x-straight-pull',
    selection: '24',
    displayLayout: WHEELSET_LACING_DISPLAY_GEOMETRY_LAYOUT.symmetric1To1,
    spokeHeadStyle: WHEELSET_LACING_SPOKE_HEAD_STYLE.straightPull,
  },
)
assert.deepEqual(
  resolveWheelsetLacingDisplayGeometryTopologySelection('18_2to1', 2, WHEELSET_LACING_SPOKE_HEAD_STYLE.straightPull),
  {
    topologyId: '18h-uniform-2to1-straight-pull',
    selection: '18_2to1',
    displayLayout: WHEELSET_LACING_DISPLAY_GEOMETRY_LAYOUT.uniform18H2To1,
    spokeHeadStyle: WHEELSET_LACING_SPOKE_HEAD_STYLE.straightPull,
  },
)
assert.deepEqual(
  resolveWheelsetLacingDisplayGeometryTopologySelection('24_2to1', 2, WHEELSET_LACING_SPOKE_HEAD_STYLE.straightPull),
  {
    topologyId: '24h-uniform-2to1-straight-pull',
    selection: '24_2to1',
    displayLayout: WHEELSET_LACING_DISPLAY_GEOMETRY_LAYOUT.uniform2To1,
    spokeHeadStyle: WHEELSET_LACING_SPOKE_HEAD_STYLE.straightPull,
  },
)
assert.throws(
  () => resolveWheelsetLacingDisplayGeometryTopologySelection('21_g3', 2, WHEELSET_LACING_SPOKE_HEAD_STYLE.jBend),
  /available only in straight-pull mode/,
)
assert.throws(
  () => resolveWheelsetLacingDisplayGeometryTopologySelection(16, 2),
  /unsupported 16 wheelset lacing cross count 2/,
)
assert.throws(
  () => resolveWheelsetLacingDisplayGeometryTopologySelection('18_2to1', 1),
  /unsupported 18_2to1 wheelset lacing cross count 1/,
)
assert.throws(
  () => resolveWheelsetLacingDisplayGeometryTopologySelection(19 as WheelsetLacingTopologySelection, 2),
  /unregistered wheelset lacing display topology/,
)
assert.throws(
  () => resolveWheelsetLacingDisplayGeometryTopologySelection(21 as WheelsetLacingTopologySelection, 2),
  /unregistered wheelset lacing display topology/,
)
assert.throws(
  () => validateWheelsetLacingDisplayGeometryResponse(
    {
      contract_version: WHEELSET_LACING_DISPLAY_GEOMETRY_CONTRACT_VERSION,
      display_layout: WHEELSET_LACING_DISPLAY_GEOMETRY_LAYOUT.g3TwentyOneHoleTriplet2To1,
      topology: {
        topology_id: '21h-g3-2to1',
        selection: '21',
        display_layout: WHEELSET_LACING_DISPLAY_GEOMETRY_LAYOUT.g3TwentyOneHoleTriplet2To1,
      },
    },
    resolveWheelsetLacingDisplayGeometryTopologySelection('21_g3', 2),
  ),
  /does not match the selected topology selection/,
)
assert.throws(
  () => validateWheelsetLacingDisplayGeometryResponse(
    {
      contract_version: WHEELSET_LACING_DISPLAY_GEOMETRY_CONTRACT_VERSION,
      display_layout: 'future_18h_2to1',
      topology: {
        topology_id: '18h-2to1',
        selection: '18_g3',
        display_layout: 'future_18h_2to1',
      },
    },
    {
      topologyId: '18h-2to1',
      selection: '18_g3',
      displayLayout: 'future_18h_2to1' as WheelsetLacingDisplayGeometryLayout,
      spokeHeadStyle: WHEELSET_LACING_SPOKE_HEAD_STYLE.jBend,
    },
  ),
  /unsupported display geometry layout/,
)

const createWheelsetLacingCatalogTestEntry = (topologyId: string, spokeHeadStyle: 'j_bend' | 'straight_pull') => {
  const hubHolesPerSide = spokeHeadStyle === 'straight_pull' ? 8 : 16
  return {
    topology_id: topologyId,
    selection: '32',
    hole_count: 32,
    cross: 2,
    distribution: 'symmetric_1to1',
    display_layout: 'symmetric_1to1',
    spoke_head_style: spokeHeadStyle,
    hub_holes_a: Array.from({ length: hubHolesPerSide }, (_, id) => ({ id, side: 'A' })),
    hub_holes_b: Array.from({ length: hubHolesPerSide }, (_, id) => ({ id, side: 'B' })),
  }
}

const normalizedTopologyCatalog = normalizeWheelsetLacingTopologyCatalogResponse({
  data: {
    topologies: [
      createWheelsetLacingCatalogTestEntry('32h-symmetric-1to1-2x', 'j_bend'),
      createWheelsetLacingCatalogTestEntry('32h-symmetric-1to1-2x-straight-pull', 'straight_pull'),
    ],
  },
})
assert.deepEqual(normalizedTopologyCatalog.map(topology => topology.spokeHeadStyle), ['j_bend', 'straight_pull'])
const normalizedTopologyCatalogSelectOptions = createWheelsetLacingTopologySelectOptions(normalizedTopologyCatalog)
assert.deepEqual(
  normalizedTopologyCatalogSelectOptions.map(option => option.value),
  ['32h-symmetric-1to1-2x', '32h-symmetric-1to1-2x-straight-pull'],
)
assert.deepEqual(
  normalizedTopologyCatalogSelectOptions.map(option => option.label),
  ['32H · 1:1 · 2X', '32H · 1:1 · 2X'],
)
const normalizedG3TopologyCatalog = normalizeWheelsetLacingTopologyCatalogResponse({
  data: {
    topologies: [{
      topology_id: '21h-g3-2to1',
      selection: '21_g3',
      hole_count: 21,
      cross: 2,
      distribution: 'g3_2to1',
      display_layout: 'g3_21h_triplet_2to1',
      spoke_head_style: 'straight_pull',
      hub_holes_a: Array.from({ length: 7 }, (_, id) => ({ id, side: 'A' })),
      hub_holes_b: Array.from({ length: 7 }, (_, id) => ({ id, side: 'B' })),
    }],
  },
})
assert.equal(normalizedG3TopologyCatalog[0]?.sideACount, 7)
assert.equal(normalizedG3TopologyCatalog[0]?.sideBCount, 7)

const unsupportedSpokeHeadStyleCatalog = {
  data: {
    topologies: [
      { ...createWheelsetLacingCatalogTestEntry('32h-invalid-head-style', 'j_bend'), spoke_head_style: 'unknown' },
    ],
  },
}
assert.throws(
  () => normalizeWheelsetLacingTopologyCatalogResponse(unsupportedSpokeHeadStyleCatalog),
  /spoke_head_style/,
)

console.log('wheelset lacing selection contract tests passed')
