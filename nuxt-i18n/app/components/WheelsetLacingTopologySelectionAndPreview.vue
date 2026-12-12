<template>
<div
  ref="wheelsetLacingWorkbenchRoot"
  class="spoke-lacing-page"
  :class="{
    'spoke-lacing-page--preview': isPreviewMode,
    'spoke-lacing-page--diagram': isDiagramMode,
  }"
>
<!-- ================= 顶部工程页眉 ================= -->
  <InteractiveToolPageHeader
    v-if="!isPreviewMode"
    :title="t('wheelsetLacingTopology.title')"
  />

  <!-- ================= 核心工作台主网格 ================= -->
  <div class="blueprint-grid" :aria-label="t('wheelsetLacingTopology.workbenchLabel')">

    <!-- ========== 左侧列：参数选择器与图层控制 ========== -->
    <section class="uds-card controls-column">
      <div class="card-header">
        <h2 class="card-title">
            <span>{{ t('wheelsetLacingTopology.controls.title') }}</span>
        </h2>
          <span class="card-tag">{{ t('wheelsetLacingTopology.controls.tag') }}</span>
      </div>

      <div class="spoke-head-style-control-group">
        <div class="selector-group-label">
          <span>{{ t('wheelsetLacingTopology.controls.spokeHeadStyleLabel') }}</span>
        </div>
        <div class="spoke-head-style-tabs" role="group" :aria-label="t('wheelsetLacingTopology.controls.spokeHeadStyleLabel')">
          <button type="button" class="view-pill-btn" :class="{ active: state.spokeHeadStyle === 'j_bend' }" data-spoke-head-style="j_bend" :aria-pressed="String(state.spokeHeadStyle === 'j_bend')" :disabled="!availableSpokeHeadStyles.includes('j_bend')" @click="setSpokeHeadStyle('j_bend')">
            {{ t('wheelsetLacingTopology.controls.jBendMode') }}
          </button>
          <button type="button" class="view-pill-btn" :class="{ active: state.spokeHeadStyle === 'straight_pull' }" data-spoke-head-style="straight_pull" :aria-pressed="String(state.spokeHeadStyle === 'straight_pull')" :disabled="!availableSpokeHeadStyles.includes('straight_pull')" @click="setSpokeHeadStyle('straight_pull')">
            {{ t('wheelsetLacingTopology.controls.straightPullMode') }}
          </button>
        </div>
      </div>

      <!-- 1. 轮组总孔数选择 (Hole Count) -->
      <div class="hole-count-control-group">
        <div class="selector-group-label">
          <span>{{ t('wheelsetLacingTopology.controls.holeLabel') }}</span>
          <span id="current-hole-label" style="font-family: var(--tz-font-ui); color: var(--accent-primary);">{{ selectedTopologySelectionLabel }}</span>
        </div>
        <template v-if="availableTopologySelectionOptions.length">
          <div class="hole-pill-grid">
            <button
              v-for="topologySelectionOption in availableTopologySelectionOptions"
              :key="topologySelectionOption.selection"
              type="button"
              class="uds-pill-btn"
              :class="{ active: String(state.topologySelection) === topologySelectionOption.selection }"
              :data-selection="topologySelectionOption.selection"
              :aria-pressed="String(String(state.topologySelection) === topologySelectionOption.selection)"
              @click="setTopologySelection(topologySelectionOption.selection)"
            >
              <span>{{ topologySelectionOption.label }}</span>
              <span v-if="topologySelectionOption.subtitle" class="sub-text">{{ topologySelectionOption.subtitle }}</span>
            </button>
          </div>
          <p
            v-if="wheelsetLacingTopologyCatalogSource === 'stale'"
            class="flange-geometry-help"
            role="status"
            aria-live="polite"
          >
            {{ t('wheelsetLacingTopology.review.catalogRefreshFailed') }}
          </p>
        </template>
        <p v-else class="flange-geometry-help" role="status" aria-live="polite">
          {{ wheelsetLacingTopologyCatalogError
            ? t('wheelsetLacingTopology.review.catalogLoadFailed')
            : wheelsetLacingTopologyCatalogSource === 'empty'
              ? t('wheelsetLacingTopology.review.catalogEmpty')
              : t('wheelsetLacingTopology.review.backendPendingTitle') }}
        </p>
        <button
          v-if="wheelsetLacingTopologyCatalogError"
          type="button"
          class="uds-pill-btn"
          :disabled="wheelsetLacingTopologyCatalogLoading"
          @click="void loadWheelsetLacingTopologies()"
        >
          {{ t('common.retry') }}
        </button>
      </div>

      <!-- 2. 编法交叉数选择 (Cross Pattern) -->
      <div id="cross-selection-control-group" :hidden="isSelectedTopologyCrossCountFixed" :aria-hidden="String(isSelectedTopologyCrossCountFixed)">
        <div class="selector-group-label">
          <span>{{ t('wheelsetLacingTopology.controls.crossLabel') }}</span>
          <span id="current-cross-label" style="font-family: var(--tz-font-ui); color: var(--accent-primary);">{{ selectedTopologyCrossLabel }}</span>
        </div>
        <div class="cross-pill-grid" id="cross-btn-container">
          <button
            v-for="topologySummary in selectedTopologyCrossOptions"
            :key="topologySummary.topologyId"
            type="button"
            class="uds-pill-btn"
            :class="{ active: topologySummary.cross === state.cross }"
            :data-cross="topologySummary.cross"
            :aria-pressed="String(topologySummary.cross === state.cross)"
            @click="setCrossCount(topologySummary.cross)"
          >
            <span>{{ topologySummary.cross }}X</span>
          </button>
        </div>
      </div>

      <!-- 3. 双法兰几何参数；径向值只控制主视图，轴向值控制下方剖面图 -->
      <div class="flange-geometry-control-group">
        <div class="selector-group-label">
          <span>{{ t('wheelsetLacingTopology.controls.flangeGeometryLabel') }}</span>
          <span class="control-unit-label">{{ t('wheelsetLacingTopology.controls.displayAndMm') }}</span>
        </div>
        <div class="flange-geometry-grid">
          <label class="flange-geometry-field">
            <span id="flange-radius-a-label">{{ t('wheelsetLacingTopology.controls.driveFlangeRadius') }}</span>
            <span class="flange-geometry-input-line">
              <input id="flange-radius-a-input" type="number" :min="MINIMUM_FLANGE_DISPLAY_RADIUS" :max="MAXIMUM_FLANGE_DISPLAY_RADIUS" step="1" :value="state.flangeRadiusA" @input="updateWheelsetLacingGeometryInput('flangeRadiusA', $event)" @change="normalizeWheelsetLacingGeometryInput('flangeRadiusA', $event)">
              <span id="flange-radius-a-unit">SVG</span>
            </span>
          </label>
          <label class="flange-geometry-field">
            <span>{{ t('wheelsetLacingTopology.controls.nonDriveFlangeRadius') }}</span>
            <span class="flange-geometry-input-line">
              <input id="flange-radius-b-input" type="number" :min="MINIMUM_FLANGE_DISPLAY_RADIUS" :max="MAXIMUM_FLANGE_DISPLAY_RADIUS" step="1" :value="state.flangeRadiusB" @input="updateWheelsetLacingGeometryInput('flangeRadiusB', $event)" @change="normalizeWheelsetLacingGeometryInput('flangeRadiusB', $event)">
              <span>SVG</span>
            </span>
          </label>
          <label class="flange-geometry-field">
            <span>{{ t('wheelsetLacingTopology.controls.driveFlangeOffset') }}</span>
            <span class="flange-geometry-input-line">
              <input id="flange-offset-a-input" type="number" :min="MINIMUM_FLANGE_OFFSET_MM" :max="MAXIMUM_FLANGE_OFFSET_MM" step="0.5" :value="state.flangeOffsetAMm" @input="updateWheelsetLacingGeometryInput('flangeOffsetAMm', $event)" @change="normalizeWheelsetLacingGeometryInput('flangeOffsetAMm', $event)">
              <span>mm</span>
            </span>
          </label>
          <label class="flange-geometry-field">
            <span>{{ t('wheelsetLacingTopology.controls.nonDriveFlangeOffset') }}</span>
            <span class="flange-geometry-input-line">
              <input id="flange-offset-b-input" type="number" :min="MINIMUM_FLANGE_OFFSET_MM" :max="MAXIMUM_FLANGE_OFFSET_MM" step="0.5" :value="state.flangeOffsetBMm" @input="updateWheelsetLacingGeometryInput('flangeOffsetBMm', $event)" @change="normalizeWheelsetLacingGeometryInput('flangeOffsetBMm', $event)">
              <span>mm</span>
            </span>
          </label>
        </div>
        <p id="flange-geometry-help" class="flange-geometry-help">{{ t('wheelsetLacingTopology.controls.flangeGeometryHelp') }}</p>
      </div>

      <!-- G3 仅在 21H 选择时显示；用对应孔中心距定义平行几何 -->
      <div id="g3-geometry-control-group" class="flange-geometry-control-group g3-geometry-control-group" hidden aria-hidden="true">
        <div class="selector-group-label">
          <span>{{ t('wheelsetLacingTopology.controls.g3GroupSpacingLabel') }}</span>
          <span class="control-unit-label">mm</span>
        </div>
        <div class="flange-geometry-grid">
          <label class="flange-geometry-field">
            <span>{{ t('wheelsetLacingTopology.controls.g3ParallelHoleSpacing') }}</span>
            <span class="flange-geometry-input-line">
              <input id="g3-parallel-hole-spacing-input" type="number" :min="MINIMUM_G3_PARALLEL_HOLE_SPACING_MM" :max="MAXIMUM_G3_PARALLEL_HOLE_SPACING_MM" step="any" :value="state.g3ParallelHoleSpacingMM" @input="updateWheelsetLacingGeometryInput('g3ParallelHoleSpacingMM', $event)" @change="normalizeWheelsetLacingGeometryInput('g3ParallelHoleSpacingMM', $event)">
              <span>mm</span>
            </span>
          </label>
        </div>
        <p class="flange-geometry-help">{{ t('wheelsetLacingTopology.controls.g3GroupSpacingHelp') }}</p>
        <p id="g3-derived-flange-size" class="flange-geometry-help" aria-live="polite"></p>
        <p id="g3-spacing-validation-message" class="flange-geometry-help g3-spacing-warning" role="status" aria-live="polite" hidden></p>
      </div>

    </section>

    <!-- ========== 中央列：高精交互 CAD 矢量轮组画布 ========== -->
    <section class="uds-card canvas-card">
      <div class="canvas-toolbar">
        <div class="card-title">
          <span>{{ t('wheelsetLacingTopology.canvas.title') }}</span>
          <span class="card-tag" id="canvas-status-tag">{{ t('wheelsetLacingTopology.canvas.tag') }}</span>
        </div>
        <div class="canvas-legend-inline">
          <span style="color: var(--accent-primary);">{{ t('wheelsetLacingTopology.canvas.driveLeading') }}</span>
          <span style="color: var(--accent-amber);">{{ t('wheelsetLacingTopology.canvas.driveTrailing') }}</span>
          <span style="color: var(--accent-sky);">{{ t('wheelsetLacingTopology.canvas.nonDriveSpokes') }}</span>
        </div>
      </div>

      <!-- 矢量画布 -->
      <div class="svg-viewport" id="viewport-container">
        <svg
          id="spoke-lacing-svg"
          viewBox="-300 -300 600 600"
          preserveAspectRatio="xMidYMid meet"
          role="img"
          :aria-label="t('wheelsetLacingTopology.canvas.aria')"
        >
          <!-- 动态渲染 SVG 元素 -->
        </svg>
      </div>
      <div class="flange-profile-viewport" id="flange-profile-container">
        <div class="flange-profile-toolbar">
          <div class="card-title">
            <span>{{ t('wheelsetLacingTopology.canvas.profileTitle') }}</span>
            <span class="card-tag" id="flange-profile-status-tag">{{ t('wheelsetLacingTopology.canvas.profileTag') }}</span>
          </div>
          <span class="flange-profile-summary" id="flange-profile-summary">{{ t('wheelsetLacingTopology.canvas.profilePending') }}</span>
        </div>
        <svg
          id="flange-profile-svg"
          viewBox="-220 -90 440 180"
          preserveAspectRatio="xMidYMid meet"
          role="img"
          :aria-label="t('wheelsetLacingTopology.canvas.profileAria')"
        >
          <!-- 动态渲染双法兰轴向剖面 -->
        </svg>
      </div>
    </section>

    <!-- ========== 右侧列：拓扑生成状态 ========== -->
    <section class="topology-preview-column">
      <div class="uds-card">
        <div class="card-header">
          <h2 class="card-title">
            <span>{{ t('wheelsetLacingTopology.review.title') }}</span>
          </h2>
          <span class="card-tag">{{ t('wheelsetLacingTopology.review.tag') }}</span>
        </div>

        <div id="topology-status-box" class="topology-status-card topology-status-preview">
          <div class="status-header-line">
           <span id="status-title-text">{{ t('wheelsetLacingTopology.review.previewTitle') }}</span>
          </div>
          <p id="status-detail-text" class="status-detail-text">
            {{ t('wheelsetLacingTopology.review.previewDetail', { holes: 24, cross: 2 }) }}
          </p>
        </div>
        <button
          v-if="displayGeometryFailureKind === 'request'"
          type="button"
          class="uds-pill-btn mt-3"
          @click="retryDisplayGeometry"
        >
          {{ t('common.retry') }}
        </button>
      </div>

    </section>

  </div>

  <div class="uds-card display-controls-bottom">
    <div class="view-mode-control-group">
      <div class="selector-group-label">
        <span>{{ t('wheelsetLacingTopology.controls.viewLabel') }}</span>
      </div>
      <div class="view-mode-grid">
        <button type="button" class="view-pill-btn" id="btn-view-drive" aria-pressed="false" @click="setViewMode('drive')">
          {{ t('wheelsetLacingTopology.controls.driveView') }}
        </button>
        <button type="button" class="view-pill-btn active" id="btn-view-both" aria-pressed="true" @click="setViewMode('both')">
          {{ t('wheelsetLacingTopology.controls.bothView') }}
        </button>
        <button type="button" class="view-pill-btn" id="btn-view-nondrive" aria-pressed="false" @click="setViewMode('nondrive')">
          {{ t('wheelsetLacingTopology.controls.nonDriveView') }}
        </button>
      </div>
    </div>

    <div class="layer-toggle-group">
      <span class="selector-group-label" style="margin-bottom: 4px;">{{ t('wheelsetLacingTopology.controls.layersLabel') }}</span>

      <label class="layer-item">
        <span><span class="layer-indicator" style="background: var(--accent-primary);"></span>{{ t('wheelsetLacingTopology.controls.leading') }}</span>
        <input type="checkbox" id="toggle-leading" checked @change="updateCanvasLayers">
      </label>

      <label class="layer-item">
        <span><span class="layer-indicator" style="background: var(--accent-amber);"></span>{{ t('wheelsetLacingTopology.controls.trailing') }}</span>
        <input type="checkbox" id="toggle-trailing" checked @change="updateCanvasLayers">
      </label>

      <label class="layer-item">
        <span><span class="layer-indicator" style="background: var(--accent-sky);"></span>{{ t('wheelsetLacingTopology.controls.nonDrive') }}</span>
        <input type="checkbox" id="toggle-nondrive" checked @change="updateCanvasLayers">
      </label>
    </div>
  </div>

  <!-- ================= 核心计算与完整拓扑动态 SVG 渲染引擎 ================= -->

</div>
</template>

<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue'
import { useAsyncData, useI18n } from '#imports'
import { useApiRequest } from '~/composables/useApiRequest'
import InteractiveToolPageHeader from '~/components/InteractiveToolPageHeader.vue'
import { usePageMessages } from '~/composables/usePageMessages'
import { useWheelsetLacingTopologyOptions } from '~/composables/useWheelsetLacingTopologyOptions'
import {
  validateWheelsetLacingDisplayGeometryResponse,
  WHEELSET_LACING_DISPLAY_GEOMETRY_LAYOUT,
} from '~/utils/wheelsetLacingDisplayGeometryContract'

const props = defineProps({
  mode: { type: String, default: 'full' },
  initialTopologyId: { type: String, default: '' },
  initialTopologySelection: { type: Object, default: null },
})
const isPreviewMode = computed(() => props.mode === 'preview' || props.mode === 'diagram')
const isDiagramMode = computed(() => props.mode === 'diagram')
const wheelsetLacingWorkbenchRoot = ref(null)
const findWorkbenchElement = selector => wheelsetLacingWorkbenchRoot.value?.querySelector(selector) || null
const findWorkbenchElements = selector => wheelsetLacingWorkbenchRoot.value?.querySelectorAll(selector) || []
const { locale, t } = useI18n()
const { request } = useApiRequest()
const { loadPageMessages } = usePageMessages('wheelsetLacingTopology')
const {
  topologies: wheelsetLacingTopologies,
  error: wheelsetLacingTopologyCatalogError,
  loading: wheelsetLacingTopologyCatalogLoading,
  source: wheelsetLacingTopologyCatalogSource,
  loadTopologies: loadWheelsetLacingTopologies,
} = await useWheelsetLacingTopologyOptions()
let isInteractiveBlueprintMounted = false

const loadedWheelsetLacingTopologies = wheelsetLacingTopologies.value
const serverRenderedWheelsetLacingDisplayGeometrySelection = (
  (props.initialTopologyId
    ? loadedWheelsetLacingTopologies.find(topology => topology.topologyId === props.initialTopologyId)
    : null)
  || (props.initialTopologySelection
    ? loadedWheelsetLacingTopologies.find(topology => (
      topology.holeCount === props.initialTopologySelection.holeCount
      && topology.distribution === props.initialTopologySelection.distribution
      && topology.cross === props.initialTopologySelection.cross
      && topology.spokeHeadStyle === props.initialTopologySelection.spokeHeadStyle
    ))
    : null)
  || loadedWheelsetLacingTopologies.find(topology => (
    topology.selection === '24'
    && topology.cross === 2
    && topology.spokeHeadStyle === 'j_bend'
  ))
  || null
)
const serverRenderedWheelsetLacingDisplayGeometryTopologyIdentifier = serverRenderedWheelsetLacingDisplayGeometrySelection?.topologyId || ''
const { data: serverRenderedWheelsetLacingDisplayGeometry } = await useAsyncData(
  `wheelset-lacing-display-geometry-v1-15:${serverRenderedWheelsetLacingDisplayGeometryTopologyIdentifier || 'unavailable'}`,
  async () => {
    if (!serverRenderedWheelsetLacingDisplayGeometryTopologyIdentifier) return null
    try {
      const response = await request('/wheelset-lacing/display-geometry', {
        method: 'GET',
        query: {
          topology_id: serverRenderedWheelsetLacingDisplayGeometryTopologyIdentifier,
        },
      })
      return response?.data ?? null
    } catch {
      // The page keeps its public preview shell if the optional geometry API
      // is temporarily unavailable during SSR. The client retry below will
      // request the same canonical GET contract after mount.
      return null
    }
  },
  { default: () => null },
)

const displayGeometryError = ref(null)
const displayGeometryFailureKind = ref(null)
const backendDisplayGeometry = ref(null)
const initialServerRenderedDisplayGeometry = serverRenderedWheelsetLacingDisplayGeometry.value
if (initialServerRenderedDisplayGeometry && serverRenderedWheelsetLacingDisplayGeometrySelection) {
  try {
    validateWheelsetLacingDisplayGeometryResponse(initialServerRenderedDisplayGeometry, serverRenderedWheelsetLacingDisplayGeometrySelection)
    backendDisplayGeometry.value = initialServerRenderedDisplayGeometry
  } catch (error) {
    displayGeometryError.value = error instanceof Error ? error.message : 'invalid server-rendered display geometry'
    displayGeometryFailureKind.value = 'validation'
  }
}
let displayGeometryRequestSequence = 0
let displayGeometryController = null

await loadPageMessages(locale.value)
watch(locale, async nextLocale => {
  await loadPageMessages(nextLocale)
  // Refresh translated workbench controls after the page messages load.

  if (!isInteractiveBlueprintMounted) return
  await nextTick()
  renderControls()
  renderBlueprint()
})


// Display-only SVG coordinates. These constants are not measured ERD/PCD
// values and must never be passed to spoke-length or mechanical calculations.
    const SVG_RIM_HOLE_RING_DISPLAY_RADIUS = 232;             // Canvas radius for rim-hole positions
    const SVG_RIM_OUTER_EDGE_DISPLAY_RADIUS = 260;            // Canvas radius for outer rim edge
    const SVG_RIM_INNER_EDGE_DISPLAY_RADIUS = 214;            // Canvas radius for inner rim edge
    const SVG_HUB_FLANGE_HOLE_RING_DISPLAY_RADIUS_A = 66;     // Canvas radius for flange A holes
    const SVG_HUB_FLANGE_HOLE_RING_DISPLAY_RADIUS_B = 54;     // Canvas radius for flange B holes
    const SVG_HUB_AXLE_HOUSING_DISPLAY_RADIUS = 20;            // Canvas radius for axle housing
    const MINIMUM_FLANGE_DISPLAY_RADIUS = 1;
    const MAXIMUM_FLANGE_DISPLAY_RADIUS = 280;
    const MINIMUM_FLANGE_OFFSET_MM = 0;
    const MAXIMUM_FLANGE_OFFSET_MM = 100;
    const G3_GROUP_COUNT = 7;
    const G3_FLANGE_GROUP_HALF_ANGLE_RADIANS = Math.PI / G3_GROUP_COUNT;
    const MINIMUM_G3_PARALLEL_HOLE_SPACING_MM = 2 * MINIMUM_FLANGE_DISPLAY_RADIUS * Math.sin(G3_FLANGE_GROUP_HALF_ANGLE_RADIANS);
    const MAXIMUM_G3_PARALLEL_HOLE_SPACING_MM = 2 * SVG_RIM_HOLE_RING_DISPLAY_RADIUS * Math.sin(G3_FLANGE_GROUP_HALF_ANGLE_RADIANS);
    const WHEELSET_LACING_DISPLAY_GEOMETRY_REFRESH_DEBOUNCE_MS = 120;

    const calculateG3ParallelHoleSpacingFromFlangeRadius = flangeRadius => (
      Number((2 * flangeRadius * Math.sin(G3_FLANGE_GROUP_HALF_ANGLE_RADIANS)).toFixed(2))
    );

    const findWheelsetLacingTopologySummary = (topologySelection, cross, spokeHeadStyle) => (
      wheelsetLacingTopologies.value.find(topology => (
        topology.selection === String(topologySelection)
        && topology.cross === cross
        && topology.spokeHeadStyle === spokeHeadStyle
      )) || null
    );

    const resolveWheelsetLacingBackendTopologySelection = (topologySelection, cross, spokeHeadStyle = state.spokeHeadStyle) => {
      const selectedTopology = findWheelsetLacingTopologySummary(topologySelection, cross, spokeHeadStyle);
      if (!selectedTopology) {
        throw new Error(`Wheelset lacing topology is unavailable: ${String(topologySelection)} · ${cross}X · ${spokeHeadStyle}`);
      }
      return selectedTopology;
    };

    const resolveWheelsetLacingBackendTopologyIdentifier = (topologySelection, cross) => (
      resolveWheelsetLacingBackendTopologySelection(topologySelection, cross).topologyId
    );

    const isG3TopologySelection = (topologySelection, cross) => (
      findWheelsetLacingTopologySummary(topologySelection, cross, state.spokeHeadStyle)?.displayLayout
        === WHEELSET_LACING_DISPLAY_GEOMETRY_LAYOUT.g3TwentyOneHoleTriplet2To1
    );

    const formatBackendDisplayGeometryMetric = (value) => (
      Number.isFinite(value) ? Number(value).toFixed(1) : '—'
    );

    const resolveDisplayGeometryRadius = (points, fallbackRadius) => {
      const radii = (points || [])
        .map(point => Math.hypot(Number(point.x), Number(point.y)))
        .filter(Number.isFinite);
      if (radii.length === 0) return fallbackRadius;
      return Math.round(Math.max(...radii) * 100) / 100;
    };

    const resolveInitialFlangeOffset = (profile, field, fallbackOffset) => {
      const offset = Number(profile?.[field]);
      return Number.isFinite(offset) && offset >= MINIMUM_FLANGE_OFFSET_MM && offset <= MAXIMUM_FLANGE_OFFSET_MM
        ? offset
        : fallbackOffset;
    };

    const resolveInitialServerRenderedG3ParallelHoleSpacing = (spacingProfile, fallbackFlangeRadius) => {
      const spacing = Number(spacingProfile?.parallel_hole_spacing_mm);
      return Number.isFinite(spacing) && spacing >= MINIMUM_G3_PARALLEL_HOLE_SPACING_MM && spacing <= MAXIMUM_G3_PARALLEL_HOLE_SPACING_MM
        ? spacing
        : calculateG3ParallelHoleSpacingFromFlangeRadius(fallbackFlangeRadius);
    };

    const initialServerRenderedFlangeProfile = initialServerRenderedDisplayGeometry?.flange_profile;
    const initialServerRenderedG3GroupSpacing = initialServerRenderedDisplayGeometry?.g3_group_spacing;

    let displayGeometryRefreshTimer = null;

    const buildWheelsetLacingDisplayGeometryRequestBody = () => {
      const selectedTopology = resolveWheelsetLacingBackendTopologySelection(state.topologySelection, state.cross);
      const requestBody = {
        topology_id: selectedTopology.topologyId,
        rim_radius: SVG_RIM_HOLE_RING_DISPLAY_RADIUS,
        flange_radius_a: state.flangeRadiusA,
        flange_radius_b: state.flangeRadiusB,
        flange_offset_a_mm: state.flangeOffsetAMm,
        flange_offset_b_mm: state.flangeOffsetBMm,
      };
      if (selectedTopology.displayLayout === WHEELSET_LACING_DISPLAY_GEOMETRY_LAYOUT.g3TwentyOneHoleTriplet2To1) {
        requestBody.g3_parallel_hole_spacing_mm = state.g3ParallelHoleSpacingMM;
      }
      return requestBody;
    };

    const isG3ParallelHoleSpacingValid = () => (
      Number.isFinite(state.g3ParallelHoleSpacingMM)
      && state.g3ParallelHoleSpacingMM >= MINIMUM_G3_PARALLEL_HOLE_SPACING_MM
      && state.g3ParallelHoleSpacingMM <= MAXIMUM_G3_PARALLEL_HOLE_SPACING_MM
    );

    const updateG3RimHoleSpacingValidationMessage = (isValid = isG3ParallelHoleSpacingValid()) => {
      const validationMessage = findWorkbenchElement('#g3-spacing-validation-message');
      if (validationMessage) {
        validationMessage.hidden = isValid;
        validationMessage.textContent = isValid ? '' : t('wheelsetLacingTopology.controls.g3ParallelSpacingInvalid');
      }
      findWorkbenchElement('#g3-parallel-hole-spacing-input')?.setAttribute('aria-invalid', String(!isValid));
      return isValid;
    };

    const invalidatePendingWheelsetLacingDisplayGeometryRequest = () => {
      displayGeometryRequestSequence += 1;
      displayGeometryController?.abort();
      displayGeometryController = null;
    };

    const refreshWheelsetLacingDisplayGeometryFromBackend = async () => {
      const selectedTopology = findWheelsetLacingTopologySummary(
        state.topologySelection,
        state.cross,
        state.spokeHeadStyle,
      );
      if (!selectedTopology) {
        displayGeometryError.value = wheelsetLacingTopologyCatalogError.value
          || 'The selected wheelset lacing topology is unavailable in the backend catalog';
        displayGeometryFailureKind.value = 'catalog';
        renderBlueprint();
        return;
      }
      const requestBody = buildWheelsetLacingDisplayGeometryRequestBody();
      const selectedTopologyId = requestBody.topology_id;
      if (selectedTopology.displayLayout === WHEELSET_LACING_DISPLAY_GEOMETRY_LAYOUT.g3TwentyOneHoleTriplet2To1
        && !updateG3RimHoleSpacingValidationMessage()) {
        cancelScheduledWheelsetLacingDisplayGeometryRefresh();
        invalidatePendingWheelsetLacingDisplayGeometryRequest();
        if (backendDisplayGeometry.value?.topology?.topology_id !== selectedTopologyId) {
          backendDisplayGeometry.value = null;
          displayGeometryError.value = null;
          displayGeometryFailureKind.value = null;
        }
        renderBlueprint();
        return;
      }
      const requestId = ++displayGeometryRequestSequence;
      displayGeometryController?.abort();
      displayGeometryController = new AbortController();
      if (backendDisplayGeometry.value?.topology?.topology_id !== selectedTopologyId) {
        backendDisplayGeometry.value = null;
      }
      displayGeometryError.value = null;
      displayGeometryFailureKind.value = null;
      renderBlueprint();
      let receivedGeometryResponse = false;
      try {
        const response = isPreviewMode.value
          ? await request('/wheelset-lacing/display-geometry', {
            method: 'GET',
            signal: displayGeometryController.signal,
            query: { topology_id: selectedTopologyId },
          })
          : await request('/wheelset-lacing/display-geometry', {
            method: 'POST',
            signal: displayGeometryController.signal,
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify(requestBody),
          });
        if (requestId !== displayGeometryRequestSequence || selectedTopologyId !== resolveWheelsetLacingBackendTopologyIdentifier(state.topologySelection, state.cross)) return;
        receivedGeometryResponse = true;
        validateWheelsetLacingDisplayGeometryResponse(response?.data, selectedTopology);
        backendDisplayGeometry.value = response.data;
        displayGeometryFailureKind.value = null;
        const resolvedG3Spacing = response?.data?.g3_group_spacing;
        if (selectedTopology.displayLayout === WHEELSET_LACING_DISPLAY_GEOMETRY_LAYOUT.g3TwentyOneHoleTriplet2To1
          && resolvedG3Spacing?.enabled === true) {
          state.g3ParallelHoleSpacingMM = Number(resolvedG3Spacing.parallel_hole_spacing_mm);
          state.flangeRadiusA = Number(resolvedG3Spacing.side_a_flange_hole_circle_radius_mm);
          renderControls();
        }
        renderBlueprint();
      } catch (error) {
        if (requestId !== displayGeometryRequestSequence || (error instanceof DOMException && error.name === 'AbortError')) return;
        backendDisplayGeometry.value = null;
        displayGeometryError.value = error instanceof Error ? error.message : 'wheelset lacing display geometry request failed';
        displayGeometryFailureKind.value = receivedGeometryResponse ? 'validation' : 'request';
        renderBlueprint();
      }
    };

    const retryDisplayGeometry = () => {
      void refreshWheelsetLacingDisplayGeometryFromBackend();
    };

    const scheduleWheelsetLacingDisplayGeometryRefresh = () => {
      if (displayGeometryRefreshTimer !== null) {
        window.clearTimeout(displayGeometryRefreshTimer);
      }
      displayGeometryRefreshTimer = window.setTimeout(() => {
        displayGeometryRefreshTimer = null;
        void refreshWheelsetLacingDisplayGeometryFromBackend();
      }, WHEELSET_LACING_DISPLAY_GEOMETRY_REFRESH_DEBOUNCE_MS);
    };

    const cancelScheduledWheelsetLacingDisplayGeometryRefresh = () => {
      if (displayGeometryRefreshTimer === null) return;
      window.clearTimeout(displayGeometryRefreshTimer);
      displayGeometryRefreshTimer = null;
    };

    const initialFlangeRadiusA = resolveDisplayGeometryRadius(initialServerRenderedDisplayGeometry?.hub_holes_a, SVG_HUB_FLANGE_HOLE_RING_DISPLAY_RADIUS_A);
    const defaultWheelsetLacingTopology = serverRenderedWheelsetLacingDisplayGeometrySelection
    const defaultStraightPullTopology = loadedWheelsetLacingTopologies.find(topology => (
      topology.selection === defaultWheelsetLacingTopology?.selection
      && topology.cross === defaultWheelsetLacingTopology?.cross
      && topology.spokeHeadStyle === 'straight_pull'
    ))
    let state = reactive({
      topologySelection: defaultWheelsetLacingTopology?.selection || '24',
      cross: defaultWheelsetLacingTopology?.cross ?? 2,
      spokeHeadStyle: defaultWheelsetLacingTopology?.spokeHeadStyle || 'j_bend',
      lastJbendTopologySelection: defaultWheelsetLacingTopology?.selection || '24',
      lastJbendCross: defaultWheelsetLacingTopology?.cross ?? 2,
      lastStraightPullTopologySelection: defaultStraightPullTopology?.selection || defaultWheelsetLacingTopology?.selection || '24',
      lastStraightPullCross: defaultStraightPullTopology?.cross ?? defaultWheelsetLacingTopology?.cross ?? 2,
      hasLastStraightPullSelection: Boolean(defaultStraightPullTopology),
      viewMode: 'both',     // 默认全景双侧透视，确保所有孔位100%全满严整
      flangeRadiusA: initialFlangeRadiusA,
      flangeRadiusB: resolveDisplayGeometryRadius(initialServerRenderedDisplayGeometry?.hub_holes_b, SVG_HUB_FLANGE_HOLE_RING_DISPLAY_RADIUS_B),
      flangeOffsetAMm: resolveInitialFlangeOffset(initialServerRenderedFlangeProfile, 'flange_offset_a_mm', 20),
      flangeOffsetBMm: resolveInitialFlangeOffset(initialServerRenderedFlangeProfile, 'flange_offset_b_mm', 35),
      g3ParallelHoleSpacingMM: resolveInitialServerRenderedG3ParallelHoleSpacing(initialServerRenderedG3GroupSpacing, initialFlangeRadiusA),
      showLeading: true,
      showTrailing: true,
      showNonDrive: true,
    });

    // These values choose a useful initial preview. The backend catalog decides
    // which selection and cross-count combinations are actually available.
    const DEFAULT_PREVIEW_CROSS_COUNT_BY_SELECTION = {
      16: 0,
      20: 1,
      '21_g3': 2,
      24: 2,
      '18_2to1': 2,
      '24_2to1': 2,
      28: 2,
      32: 3,
      36: 3,
    };

    const getTopologySelectionRule = (topologySelection) => {
      const selectionKey = String(topologySelection);
      const matchingTopologies = wheelsetLacingTopologies.value.filter(topology => (
        topology.selection === selectionKey
        && topology.spokeHeadStyle === state.spokeHeadStyle
      ));
      const selectedTopology = matchingTopologies[0];
      const translatedLabel = selectionKey === '21_g3'
        ? `${t('wheelsetLacingTopology.holes.21')} (${t('wheelsetLacingTopology.holes.21Sub')})`
        : selectionKey === '18_2to1'
          ? t('wheelsetLacingTopology.holes.18_2to1')
          : selectionKey === '24_2to1'
            ? t('wheelsetLacingTopology.holes.24_2to1')
            : `${t(`wheelsetLacingTopology.holes.${selectionKey}`, `${selectedTopology?.holeCount ?? selectionKey}H`)} (1:1)`;
      const allowedCross = matchingTopologies.map(topology => topology.cross);
      const preferredCross = DEFAULT_PREVIEW_CROSS_COUNT_BY_SELECTION[selectionKey];

      return {
        label: translatedLabel,
        subtitle: selectionKey === '21_g3'
          ? t('wheelsetLacingTopology.holes.21Sub')
          : selectionKey === '18_2to1'
            ? t('wheelsetLacingTopology.holes.18_2to1Sub')
            : selectionKey === '24_2to1'
              ? t('wheelsetLacingTopology.holes.24_2to1Sub')
              : '',
        holeCount: selectedTopology?.holeCount ?? (Number(selectionKey) || 0),
        allowedCross,
        recommended: allowedCross.includes(preferredCross) ? preferredCross : allowedCross[0],
      };
    };

    const availableSpokeHeadStyles = computed(() => [...new Set(
      wheelsetLacingTopologies.value.map(topology => topology.spokeHeadStyle),
    )]);
    const availableTopologySelectionOptions = computed(() => {
      const seenSelections = new Set();
      return wheelsetLacingTopologies.value
        .filter(topology => topology.spokeHeadStyle === state.spokeHeadStyle)
        .filter((topology) => {
          if (seenSelections.has(topology.selection)) return false;
          seenSelections.add(topology.selection);
          return true;
        })
        .map(topology => ({
          selection: topology.selection,
          ...getTopologySelectionRule(topology.selection),
        }));
    });
    const selectedTopologySummary = computed(() => (
      findWheelsetLacingTopologySummary(state.topologySelection, state.cross, state.spokeHeadStyle)
    ));
    const selectedTopologyCrossOptions = computed(() => wheelsetLacingTopologies.value.filter(topology => (
      topology.selection === String(state.topologySelection)
      && topology.spokeHeadStyle === state.spokeHeadStyle
    )));
    const selectedTopologySelectionLabel = computed(() => getTopologySelectionRule(state.topologySelection).label);
    const getWheelsetLacingCrossCountLabel = crossCount => (
      t(`wheelsetLacingTopology.cross.${crossCount}`, t('wheelsetLacingTopology.cross.label', { count: crossCount }))
    );
    const selectedTopologyCrossLabel = computed(() => getWheelsetLacingCrossCountLabel(state.cross));
    const isSelectedTopologyCrossCountFixed = computed(() => (
      selectedTopologyCrossOptions.value.length <= 1
    ));

    const findPreferredWheelsetLacingTopology = (spokeHeadStyle, topologySelection, cross) => {
      const sameStyleTopologies = wheelsetLacingTopologies.value.filter(topology => (
        topology.spokeHeadStyle === spokeHeadStyle
      ));
      return findWheelsetLacingTopologySummary(topologySelection, cross, spokeHeadStyle)
        || sameStyleTopologies.find(topology => topology.selection === String(topologySelection))
        || sameStyleTopologies[0]
        || null;
    };

    function setTopologySelection(topologySelection) {
      const selectionOptions = wheelsetLacingTopologies.value.filter(topology => (
        topology.selection === String(topologySelection)
        && topology.spokeHeadStyle === state.spokeHeadStyle
      ));
      if (selectionOptions.length === 0) return;

      const selectionRule = getTopologySelectionRule(topologySelection);
      const preferredTopology = selectionOptions.find(topology => topology.cross === state.cross)
        || selectionOptions.find(topology => topology.cross === selectionRule.recommended)
        || selectionOptions[0];
      state.topologySelection = preferredTopology.selection;
      state.cross = preferredTopology.cross;
      if (state.spokeHeadStyle === 'j_bend') {
        state.lastJbendTopologySelection = preferredTopology.selection;
        state.lastJbendCross = preferredTopology.cross;
      } else {
        state.lastStraightPullTopologySelection = preferredTopology.selection;
        state.lastStraightPullCross = preferredTopology.cross;
        state.hasLastStraightPullSelection = true;
      }
      renderControls();
      cancelScheduledWheelsetLacingDisplayGeometryRefresh();
      void refreshWheelsetLacingDisplayGeometryFromBackend();
    }

    function setSpokeHeadStyle(spokeHeadStyle) {
      if (spokeHeadStyle !== 'j_bend' && spokeHeadStyle !== 'straight_pull') return;
      if (spokeHeadStyle === state.spokeHeadStyle) return;

      let nextTopology = null;
      if (spokeHeadStyle === 'straight_pull') {
        state.lastJbendTopologySelection = state.topologySelection;
        state.lastJbendCross = state.cross;
        const straightPullSelection = state.hasLastStraightPullSelection
          ? state.lastStraightPullTopologySelection
          : state.topologySelection;
        const straightPullCross = state.hasLastStraightPullSelection
          ? state.lastStraightPullCross
          : state.cross;
        nextTopology = findPreferredWheelsetLacingTopology('straight_pull', straightPullSelection, straightPullCross);
      } else {
        state.lastStraightPullTopologySelection = state.topologySelection;
        state.lastStraightPullCross = state.cross;
        state.hasLastStraightPullSelection = true;
        nextTopology = findPreferredWheelsetLacingTopology(
          'j_bend',
          state.lastJbendTopologySelection,
          state.lastJbendCross,
        );
      }
      if (!nextTopology) return;

      state.spokeHeadStyle = spokeHeadStyle;
      state.topologySelection = nextTopology.selection;
      state.cross = nextTopology.cross;
      if (spokeHeadStyle === 'straight_pull') {
        state.lastStraightPullTopologySelection = nextTopology.selection;
        state.lastStraightPullCross = nextTopology.cross;
        state.hasLastStraightPullSelection = true;
      } else {
        state.lastJbendTopologySelection = nextTopology.selection;
        state.lastJbendCross = nextTopology.cross;
      }

      renderControls();
      cancelScheduledWheelsetLacingDisplayGeometryRefresh();
      void refreshWheelsetLacingDisplayGeometryFromBackend();
    }

    function setCrossCount(cross) {
      const selectedTopology = findWheelsetLacingTopologySummary(
        state.topologySelection,
        cross,
        state.spokeHeadStyle,
      );
      if (!selectedTopology) return;

      state.cross = selectedTopology.cross;
      if (state.spokeHeadStyle === 'straight_pull') {
        state.lastStraightPullCross = selectedTopology.cross;
        state.hasLastStraightPullSelection = true;
      } else {
        state.lastJbendCross = selectedTopology.cross;
      }
      renderControls();
      cancelScheduledWheelsetLacingDisplayGeometryRefresh();
      void refreshWheelsetLacingDisplayGeometryFromBackend();
    }

    const getWheelsetLacingGeometryInputLimits = field => {
      if (field.startsWith('flangeRadius')) {
        return { min: MINIMUM_FLANGE_DISPLAY_RADIUS, max: MAXIMUM_FLANGE_DISPLAY_RADIUS };
      }
      if (field === 'g3ParallelHoleSpacingMM') {
        return { min: MINIMUM_G3_PARALLEL_HOLE_SPACING_MM, max: MAXIMUM_G3_PARALLEL_HOLE_SPACING_MM };
      }
      return { min: MINIMUM_FLANGE_OFFSET_MM, max: MAXIMUM_FLANGE_OFFSET_MM };
    };

    function updateWheelsetLacingGeometryInput(field, event) {
      const isG3SpacingField = field === 'g3ParallelHoleSpacingMM';
      const isG3Selection = isG3TopologySelection(state.topologySelection, state.cross);
      const rawValue = String(event?.target?.value ?? '').trim();
      const limits = getWheelsetLacingGeometryInputLimits(field);
      const inputValue = Number(rawValue);
      if (!rawValue || !Number.isFinite(inputValue) || inputValue < limits.min || inputValue > limits.max) {
        cancelScheduledWheelsetLacingDisplayGeometryRefresh();
        if (isG3SpacingField && isG3Selection) {
          updateG3RimHoleSpacingValidationMessage(false);
          invalidatePendingWheelsetLacingDisplayGeometryRequest();
          renderBlueprint();
        }
        return;
      }
      state[field] = inputValue;
      if (field === 'flangeRadiusA' && !isG3Selection) {
        state.g3ParallelHoleSpacingMM = calculateG3ParallelHoleSpacingFromFlangeRadius(inputValue);
      }
      if (isG3SpacingField && isG3Selection
        && !updateG3RimHoleSpacingValidationMessage()) {
        cancelScheduledWheelsetLacingDisplayGeometryRefresh();
        invalidatePendingWheelsetLacingDisplayGeometryRequest();
        renderBlueprint();
        return;
      }
      scheduleWheelsetLacingDisplayGeometryRefresh();
    }

    function normalizeWheelsetLacingGeometryInput(field, event) {
      const isG3SpacingField = field === 'g3ParallelHoleSpacingMM';
      const isG3Selection = isG3TopologySelection(state.topologySelection, state.cross);
      const target = event?.target;
      const rawValue = String(target?.value ?? '').trim();
      const limits = getWheelsetLacingGeometryInputLimits(field);
      const previousValue = state[field];
      const inputValue = Number(rawValue);
      const normalizedValue = rawValue && Number.isFinite(inputValue)
        ? Math.min(limits.max, Math.max(limits.min, inputValue))
        : previousValue;
      state[field] = normalizedValue;
      if (field === 'flangeRadiusA' && !isG3Selection) {
        state.g3ParallelHoleSpacingMM = calculateG3ParallelHoleSpacingFromFlangeRadius(normalizedValue);
      }
      if (target) target.value = String(normalizedValue);
      if (isG3SpacingField && isG3Selection) {
        updateG3RimHoleSpacingValidationMessage();
        if (!isG3ParallelHoleSpacingValid()) {
          cancelScheduledWheelsetLacingDisplayGeometryRefresh();
          invalidatePendingWheelsetLacingDisplayGeometryRequest();
          renderBlueprint();
          return;
        }
        scheduleWheelsetLacingDisplayGeometryRefresh();
        return;
      }
      if (normalizedValue !== previousValue) {
        scheduleWheelsetLacingDisplayGeometryRefresh();
      }
    }

    function setViewMode(mode) {
      state.viewMode = mode;
      findWorkbenchElements('.view-mode-grid .view-pill-btn').forEach(btn => {
        btn.classList.remove('active');
        btn.setAttribute('aria-pressed', 'false');
      });
      const activeBtn = findWorkbenchElement(`#btn-view-${mode}`);
      if (activeBtn) {
        activeBtn.classList.add('active');
        activeBtn.setAttribute('aria-pressed', 'true');
      }
      renderBlueprint();
    }

    function updateCanvasLayers() {
      state.showLeading = findWorkbenchElement('#toggle-leading').checked;
      state.showTrailing = findWorkbenchElement('#toggle-trailing').checked;
      state.showNonDrive = findWorkbenchElement('#toggle-nondrive').checked;
      renderBlueprint();
    }

    function renderControls() {
      const rule = getTopologySelectionRule(state.topologySelection);
      const isStraightPullMode = state.spokeHeadStyle === 'straight_pull';

      findWorkbenchElements('.spoke-head-style-tabs [data-spoke-head-style]').forEach(btn => {
        const isSelected = btn.getAttribute('data-spoke-head-style') === state.spokeHeadStyle;
        btn.classList.toggle('active', isSelected);
        btn.setAttribute('aria-pressed', String(isSelected));
      });
      findWorkbenchElements('.hole-pill-grid .uds-pill-btn').forEach(btn => {
        const selection = btn.getAttribute('data-selection');
        const isG3SelectionButton = selection === '21_g3';
        btn.hidden = isG3SelectionButton && !isStraightPullMode;
        btn.setAttribute('aria-hidden', String(btn.hidden));
        if (selection === String(state.topologySelection)) {
          btn.classList.add('active');
          btn.setAttribute('aria-pressed', 'true');
        } else {
          btn.classList.remove('active');
          btn.setAttribute('aria-pressed', 'false');
        }
      });
      findWorkbenchElement('#current-hole-label').innerText = rule.label;

      const crossSelectionControlGroup = findWorkbenchElement('#cross-selection-control-group');
      const isFixedG3Pattern = state.topologySelection === '21_g3';
      crossSelectionControlGroup.hidden = isStraightPullMode && isFixedG3Pattern;
      crossSelectionControlGroup.setAttribute('aria-hidden', String(isStraightPullMode && isFixedG3Pattern));

      findWorkbenchElements('.cross-pill-grid .uds-pill-btn').forEach(btn => {
        const c = parseInt(btn.getAttribute('data-cross'), 10);
        const isAllowed = rule.allowedCross.includes(c);
        btn.disabled = !isAllowed;
        if (c === state.cross && isAllowed) {
          btn.classList.add('active');
          btn.setAttribute('aria-pressed', 'true');
        } else {
          btn.classList.remove('active');
          btn.setAttribute('aria-pressed', 'false');
        }
      });

      const crossNames = [
        t('wheelsetLacingTopology.cross.0'),
        t('wheelsetLacingTopology.cross.1'),
        t('wheelsetLacingTopology.cross.2'),
        t('wheelsetLacingTopology.cross.3'),
        t('wheelsetLacingTopology.cross.4'),
      ];
      findWorkbenchElement('#current-cross-label').innerText = crossNames[state.cross] || t('wheelsetLacingTopology.cross.label', { count: state.cross });
      findWorkbenchElements('.view-mode-grid .view-pill-btn').forEach(btn => {
        btn.setAttribute('aria-pressed', String(btn.id === `btn-view-${state.viewMode}`));
      });
      const g3GeometryControlGroup = findWorkbenchElement('#g3-geometry-control-group');
      const isG3Selection = isG3TopologySelection(state.topologySelection, state.cross);
      if (g3GeometryControlGroup) {
        g3GeometryControlGroup.hidden = !isG3Selection;
        g3GeometryControlGroup.setAttribute('aria-hidden', String(!isG3Selection));
      }
      const flangeRadiusAInput = findWorkbenchElement('#flange-radius-a-input');
      flangeRadiusAInput.value = String(state.flangeRadiusA);
      flangeRadiusAInput.readOnly = isG3Selection;
      flangeRadiusAInput.step = isG3Selection ? 'any' : '1';
      findWorkbenchElement('#flange-radius-a-unit').innerText = isG3Selection ? 'mm' : 'SVG';
      findWorkbenchElement('#flange-radius-a-label').innerText = isG3Selection
        ? t('wheelsetLacingTopology.controls.g3DerivedFlangeRadius')
        : t('wheelsetLacingTopology.controls.driveFlangeRadius');
      findWorkbenchElement('#flange-geometry-help').innerText = isG3Selection
        ? t('wheelsetLacingTopology.controls.g3FlangeGeometryHelp')
        : t('wheelsetLacingTopology.controls.flangeGeometryHelp');
      findWorkbenchElement('#flange-radius-b-input').value = String(state.flangeRadiusB);
      findWorkbenchElement('#flange-offset-a-input').value = String(state.flangeOffsetAMm);
      findWorkbenchElement('#flange-offset-b-input').value = String(state.flangeOffsetBMm);
      findWorkbenchElement('#g3-parallel-hole-spacing-input').value = String(state.g3ParallelHoleSpacingMM);
      const g3DerivedFlangeSize = findWorkbenchElement('#g3-derived-flange-size');
      const resolvedG3Spacing = backendDisplayGeometry.value?.g3_group_spacing;
      g3DerivedFlangeSize.textContent = isG3Selection && resolvedG3Spacing?.enabled === true
        ? t('wheelsetLacingTopology.controls.g3DerivedFlangeSize', {
          radius: Number(resolvedG3Spacing.side_a_flange_hole_circle_radius_mm).toFixed(2),
          pcd: Number(resolvedG3Spacing.side_a_flange_pcd_mm).toFixed(2),
        })
        : '';
      updateG3RimHoleSpacingValidationMessage();
    }

    const SVG_NS = 'http://www.w3.org/2000/svg';

    function appendSvgElement(parent, tagName, attributes, textContent) {
      const element = document.createElementNS(SVG_NS, tagName);
      Object.entries(attributes).forEach(([name, value]) => {
        element.setAttribute(name, String(value));
      });
      if (textContent !== undefined) element.textContent = textContent;
      parent.appendChild(element);
      return element;
    }

    // 核心渲染：完整的轮组双法兰全拓扑构建
    function renderBlueprint() {
      const svg = findWorkbenchElement('#spoke-lacing-svg');
      svg.replaceChildren();

      const topologySelection = state.topologySelection;
      const cross = state.cross;
      const viewMode = state.viewMode;
      const selectionLabel = getTopologySelectionRule(topologySelection).label;
      const crossLabel = topologySelection === '21_g3'
        ? t('wheelsetLacingTopology.holes.21Sub')
        : state.spokeHeadStyle === 'straight_pull'
          ? `${t(`wheelsetLacingTopology.cross.${cross}`)} · ${t('wheelsetLacingTopology.controls.straightPullMode')}`
          : t(`wheelsetLacingTopology.cross.${cross}`);
      const svgDescription = t('wheelsetLacingTopology.canvas.ariaRuntime', {
        selection: selectionLabel,
        cross: crossLabel,
      });
      svg.setAttribute('aria-label', svgDescription);
      svg.setAttribute('data-spoke-head-style', state.spokeHeadStyle);
      appendSvgElement(svg, 'desc', { id: 'spoke-lacing-svg-description' }, svgDescription);

      // 1. 底层几何同心圆
      const bgGroup = document.createElementNS('http://www.w3.org/2000/svg', 'g');
      appendSvgElement(bgGroup, 'circle', { cx: 0, cy: 0, r: SVG_RIM_OUTER_EDGE_DISPLAY_RADIUS, fill: 'none', stroke: '#cbd5e1', 'stroke-width': 2.5 });
      appendSvgElement(bgGroup, 'circle', { cx: 0, cy: 0, r: SVG_RIM_OUTER_EDGE_DISPLAY_RADIUS - 12, fill: 'none', stroke: '#e2e8f0', 'stroke-width': 1.2, 'stroke-dasharray': '6 4' });
      appendSvgElement(bgGroup, 'circle', { cx: 0, cy: 0, r: SVG_RIM_HOLE_RING_DISPLAY_RADIUS, fill: 'rgba(5, 150, 105, 0.015)', stroke: '#059669', 'stroke-width': 1.6, 'stroke-dasharray': '4 4' });
      appendSvgElement(bgGroup, 'circle', { cx: 0, cy: 0, r: SVG_RIM_INNER_EDGE_DISPLAY_RADIUS, fill: 'none', stroke: '#e2e8f0', 'stroke-width': 1.8 });
      appendSvgElement(bgGroup, 'line', { x1: -280, y1: 0, x2: 280, y2: 0, stroke: 'rgba(15, 23, 42, 0.08)', 'stroke-width': 1, 'stroke-dasharray': '4 4' });
      appendSvgElement(bgGroup, 'line', { x1: 0, y1: -280, x2: 0, y2: 280, stroke: 'rgba(15, 23, 42, 0.08)', 'stroke-width': 1, 'stroke-dasharray': '4 4' });
      svg.appendChild(bgGroup);

      // The backend supplies the canonical topology and projected endpoints.
      // The browser filters the returned lines and creates the SVG nodes.
      const geometry = backendDisplayGeometry.value;
      if (!geometry) {
        appendSvgElement(
          svg,
          'text',
          { x: 0, y: 0, 'text-anchor': 'middle', fill: displayGeometryError.value ? '#b91c1c' : '#64748b', 'font-size': 12 },
          displayGeometryError.value
            ? displayGeometryFailureKind.value === 'validation'
              ? t('wheelsetLacingTopology.review.backendRejectedTitle')
              : displayGeometryFailureKind.value === 'catalog'
                ? t('wheelsetLacingTopology.review.catalogLoadFailed')
                : t('wheelsetLacingTopology.review.requestFailedTitle')
            : t('wheelsetLacingTopology.review.backendPendingTitle'),
        );
        renderFlangeProfile(null);
        updateWheelsetLacingTopologyPreviewStatus(null);
        return;
      }
      const topology = geometry.topology;
      svg.setAttribute('data-spoke-head-style', topology.spoke_head_style);
      const rimHoles = geometry.rim_holes;
      const hubHolesA = geometry.hub_holes_a;
      const hubHolesB = geometry.hub_holes_b;
      const spokes = geometry.spokes;
      const flangeRadiusA = resolveDisplayGeometryRadius(geometry.hub_holes_a, state.flangeRadiusA);
      const flangeRadiusB = resolveDisplayGeometryRadius(geometry.hub_holes_b, state.flangeRadiusB);
      const hubOuterRadius = Math.min(280, Math.max(flangeRadiusA, flangeRadiusB) + 12);

      // 3. Select the visible spoke line segments for the blueprint.
      const visibleSpokes = spokes.filter(s => {
        if (viewMode === 'drive' && s.side !== 'A') return false;
        if (viewMode === 'nondrive' && s.side !== 'B') return false;
        if (s.side === 'A' && s.type === 'leading' && !state.showLeading) return false;
        if (s.side === 'A' && s.type === 'trailing' && !state.showTrailing) return false;
        if (s.side === 'B' && !state.showNonDrive) return false;
        return true;
      });
      const resolveWheelsetLacingSpokeDisplayStyle = spoke => {
        if (spoke.side === 'B') {
          return {
            color: '#0284c7',
            width: viewMode === 'both' ? 1.8 : 2.4,
            opacity: viewMode === 'both' ? 0.65 : 1,
          };
        }
        return {
          color: spoke.type === 'leading' ? '#059669' : '#d97706',
          width: 2.4,
          opacity: 1,
        };
      };

      // 4. 先绘制花鼓底层金属底盘与 PCD 节圆 (置于辐条下方，避免遮挡辐条穿入孔心)
      const hubBaseGroup = document.createElementNS('http://www.w3.org/2000/svg', 'g');
      hubBaseGroup.setAttribute('id', 'layer-hub-base');
      appendSvgElement(hubBaseGroup, 'circle', { cx: 0, cy: 0, r: hubOuterRadius, fill: '#f1f5f9', stroke: '#475569', 'stroke-width': 2 });
      appendSvgElement(hubBaseGroup, 'circle', { cx: 0, cy: 0, r: flangeRadiusA, fill: 'none', stroke: '#d97706', 'stroke-width': 1.4, 'stroke-dasharray': '3 3' });
      appendSvgElement(hubBaseGroup, 'circle', { cx: 0, cy: 0, r: flangeRadiusB, fill: 'none', stroke: '#0284c7', 'stroke-width': 1.2, 'stroke-dasharray': '2 2' });
      appendSvgElement(hubBaseGroup, 'circle', { cx: 0, cy: 0, r: SVG_HUB_AXLE_HOUSING_DISPLAY_RADIUS, fill: '#0f172a', stroke: '#cbd5e1', 'stroke-width': 1.8 });
      appendSvgElement(hubBaseGroup, 'circle', { cx: 0, cy: 0, r: 5, fill: '#38bdf8' });
      svg.appendChild(hubBaseGroup);

      // 5. 绘制辐条图层 (从 PCD 均分孔心到车圈孔心，完整暴露无遮挡)
      const spokeGroup = document.createElementNS('http://www.w3.org/2000/svg', 'g');
      spokeGroup.setAttribute('id', 'layer-spokes');
      visibleSpokes.forEach(spk => {
        const spokeStyle = resolveWheelsetLacingSpokeDisplayStyle(spk);

        const line = document.createElementNS('http://www.w3.org/2000/svg', 'line');
        line.setAttribute('x1', spk.hub.x);
        line.setAttribute('y1', spk.hub.y);
        line.setAttribute('x2', spk.rim.x);
        line.setAttribute('y2', spk.rim.y);
        line.setAttribute('stroke', spokeStyle.color);
        line.setAttribute('stroke-width', spokeStyle.width);
        line.setAttribute('opacity', spokeStyle.opacity);
        line.setAttribute('stroke-linecap', 'round');
        line.setAttribute('class', 'spoke-line');
        line.setAttribute('data-spoke-id', String(spk.id));

        const title = document.createElementNS('http://www.w3.org/2000/svg', 'title');
        title.textContent = t('wheelsetLacingTopology.svg.spokeTitle', {
          index: spk.id + 1,
          side: spk.side === 'A'
            ? t('wheelsetLacingTopology.svg.driveSide')
            : t('wheelsetLacingTopology.svg.nonDriveSide'),
          hubX: spk.hub.x.toFixed(1),
          hubY: spk.hub.y.toFixed(1),
          rimX: spk.rim.x.toFixed(1),
          rimY: spk.rim.y.toFixed(1),
        });
        line.appendChild(title);

        spokeGroup.appendChild(line);
      });
      svg.appendChild(spokeGroup);

      // 6. Draw the top hub holes and rim holes above the spoke lines.
      const hubHolesTopGroup = document.createElementNS('http://www.w3.org/2000/svg', 'g');
      hubHolesTopGroup.setAttribute('id', 'layer-hub-holes-top');

      // 绘制右法兰 PCD 均分孔 (橙心)
      if (viewMode === 'drive' || viewMode === 'both') {
        hubHolesA.forEach(h => {
          appendSvgElement(hubHolesTopGroup, 'circle', { cx: h.x, cy: h.y, r: 3.4, fill: '#ffffff', stroke: '#0f172a', 'stroke-width': 1.6 });
          appendSvgElement(hubHolesTopGroup, 'circle', { cx: h.x, cy: h.y, r: 1.6, fill: '#d97706' });
        });
      }

      // 绘制左法兰 PCD 均分孔 (蓝心)
      if (viewMode === 'nondrive' || viewMode === 'both') {
        hubHolesB.forEach(h => {
          appendSvgElement(hubHolesTopGroup, 'circle', { cx: h.x, cy: h.y, r: 3.0, fill: '#ffffff', stroke: '#0284c7', 'stroke-width': 1.4 });
          appendSvgElement(hubHolesTopGroup, 'circle', { cx: h.x, cy: h.y, r: 1.3, fill: '#0284c7' });
        });
      }
      svg.appendChild(hubHolesTopGroup);

      // 8. 绘制车圈穿条孔 (全量着色，覆盖辐条外端)
      const rimHoleGroup = document.createElementNS('http://www.w3.org/2000/svg', 'g');
      rimHoleGroup.setAttribute('id', 'layer-rim-holes');
      rimHoles.forEach(r => {
        let holeFill = (r.side === 'A') ? '#059669' : '#0284c7';
        appendSvgElement(rimHoleGroup, 'circle', { cx: r.x, cy: r.y, r: 4.2, fill: '#ffffff', stroke: holeFill, 'stroke-width': 2 });
        appendSvgElement(rimHoleGroup, 'circle', { cx: r.x, cy: r.y, r: 1.8, fill: '#0f172a' });
      });

      svg.appendChild(rimHoleGroup);

      // 7. Update the public preview status after the geometry is rendered.
      renderFlangeProfile(geometry.flange_profile);
      updateWheelsetLacingTopologyPreviewStatus(topology);
    }

    function renderFlangeProfile(profile) {
      const svg = findWorkbenchElement('#flange-profile-svg');
      const summary = findWorkbenchElement('#flange-profile-summary');
      const statusTag = findWorkbenchElement('#flange-profile-status-tag');
      svg.replaceChildren();
      const profileCoordinateKeys = ['centerline_x', 'flange_a_x', 'flange_b_x', 'axle_left_x', 'axle_right_x', 'flange_offset_a_mm', 'flange_offset_b_mm', 'total_flange_span_mm'];
      const hasValidProfile = profile && profileCoordinateKeys.every(key => Number.isFinite(Number(profile[key])));
      if (!hasValidProfile) {
        appendSvgElement(svg, 'text', { x: 0, y: 8, 'text-anchor': 'middle', fill: '#64748b', 'font-size': 10 }, t('wheelsetLacingTopology.canvas.profilePending'));
        summary.innerText = t('wheelsetLacingTopology.canvas.profilePending');
        statusTag.innerText = t('wheelsetLacingTopology.canvas.profileTag');
        return;
      }

      const profileDescription = t('wheelsetLacingTopology.canvas.profileRuntime', {
        driveOffset: formatBackendDisplayGeometryMetric(profile.flange_offset_a_mm),
        nonDriveOffset: formatBackendDisplayGeometryMetric(profile.flange_offset_b_mm),
        total: formatBackendDisplayGeometryMetric(profile.total_flange_span_mm),
      });
      svg.setAttribute('aria-label', profileDescription);
      appendSvgElement(svg, 'desc', { id: 'flange-profile-svg-description' }, profileDescription);
      const defs = document.createElementNS(SVG_NS, 'defs');
      const createProfileArrowMarker = (id, color) => {
        const marker = appendSvgElement(defs, 'marker', { id, viewBox: '0 0 10 10', refX: 5, refY: 5, markerWidth: 5, markerHeight: 5, orient: 'auto-start-reverse' });
        appendSvgElement(marker, 'path', { d: 'M 0 1 L 8 5 L 0 9 z', fill: color });
      };
      createProfileArrowMarker('flange-profile-arrow-sky', '#0284c7');
      createProfileArrowMarker('flange-profile-arrow-amber', '#d97706');
      svg.appendChild(defs);
      appendSvgElement(svg, 'line', { x1: profile.axle_left_x, y1: 0, x2: profile.axle_right_x, y2: 0, stroke: '#475569', 'stroke-width': 8, 'stroke-linecap': 'round' });
      appendSvgElement(svg, 'line', { x1: profile.centerline_x, y1: -62, x2: profile.centerline_x, y2: 62, stroke: '#059669', 'stroke-width': 1.5, 'stroke-dasharray': '5 4' });
      appendSvgElement(svg, 'text', { x: profile.centerline_x + 5, y: -66, fill: '#059669', 'font-size': 8, 'font-weight': 800 }, t('wheelsetLacingTopology.canvas.profileCenterline'));

      appendSvgElement(svg, 'line', { x1: profile.flange_b_x, y1: -34, x2: profile.flange_b_x, y2: 34, stroke: '#0284c7', 'stroke-width': 6, 'stroke-linecap': 'round' });
      appendSvgElement(svg, 'line', { x1: profile.flange_a_x, y1: -34, x2: profile.flange_a_x, y2: 34, stroke: '#d97706', 'stroke-width': 6, 'stroke-linecap': 'round' });
      appendSvgElement(svg, 'text', { x: profile.flange_b_x, y: 52, fill: '#0284c7', 'font-size': 8, 'font-weight': 800, 'text-anchor': 'middle' }, `${t('wheelsetLacingTopology.canvas.profileNonDrive')} ${profile.flange_offset_b_mm} mm`);
      appendSvgElement(svg, 'text', { x: profile.flange_a_x, y: -48, fill: '#b45309', 'font-size': 8, 'font-weight': 800, 'text-anchor': 'middle' }, `${t('wheelsetLacingTopology.canvas.profileDrive')} ${profile.flange_offset_a_mm} mm`);

      appendSvgElement(svg, 'line', { x1: profile.flange_b_x, y1: 70, x2: profile.centerline_x, y2: 70, stroke: '#0284c7', 'stroke-width': 1.2, 'marker-start': 'url(#flange-profile-arrow-sky)', 'marker-end': 'url(#flange-profile-arrow-sky)' });
      appendSvgElement(svg, 'line', { x1: profile.centerline_x, y1: -70, x2: profile.flange_a_x, y2: -70, stroke: '#d97706', 'stroke-width': 1.2, 'marker-start': 'url(#flange-profile-arrow-amber)', 'marker-end': 'url(#flange-profile-arrow-amber)' });
      summary.innerText = profileDescription;
      statusTag.innerText = t('wheelsetLacingTopology.canvas.profileTag');
    }

    function updateWheelsetLacingTopologyPreviewStatus(topology) {
      const numHoles = Number(topology?.hole_count ?? getTopologySelectionRule(state.topologySelection).holeCount);

      if (!topology) {
        const statusBox = findWorkbenchElement('#topology-status-box');
        const statusTitle = findWorkbenchElement('#status-title-text');
        const statusDetail = findWorkbenchElement('#status-detail-text');
        const statusTag = findWorkbenchElement('#canvas-status-tag');
        const hasDisplayGeometryError = Boolean(displayGeometryError.value);
        const displayGeometryFailureMessage = displayGeometryFailureKind.value === 'validation'
          ? 'backendRejected'
          : displayGeometryFailureKind.value === 'catalog'
            ? 'catalogLoadFailed'
            : 'requestFailed';
        statusBox.className = hasDisplayGeometryError
          ? 'topology-status-card topology-status-error'
          : 'topology-status-card topology-status-preview';
        statusTitle.innerText = hasDisplayGeometryError
          ? displayGeometryFailureKind.value === 'validation'
            ? t('wheelsetLacingTopology.review.backendRejectedTitle')
            : displayGeometryFailureKind.value === 'catalog'
              ? t('wheelsetLacingTopology.review.catalogLoadFailed')
              : t('wheelsetLacingTopology.review.requestFailedTitle')
          : t('wheelsetLacingTopology.review.backendPendingTitle');
        statusDetail.innerText = hasDisplayGeometryError
          ? t(`wheelsetLacingTopology.review.${displayGeometryFailureMessage}Detail`)
          : t('wheelsetLacingTopology.review.backendPendingDetail');
        statusTag.innerText = hasDisplayGeometryError
          ? t('wheelsetLacingTopology.review.tagUnavailable')
          : t('wheelsetLacingTopology.review.tagPreview');
        statusTag.style.background = hasDisplayGeometryError ? 'rgba(185, 28, 28, 0.1)' : 'rgba(5, 150, 105, 0.1)';
        statusTag.style.color = hasDisplayGeometryError ? '#b91c1c' : '#059669';
        return;
      }

      // This status confirms only that the supported topology was generated.
      // It does not infer flange clearance, assembly safety, or mechanics.
      const statusBox = findWorkbenchElement('#topology-status-box');
      const statusTitle = findWorkbenchElement('#status-title-text');
      const statusDetail = findWorkbenchElement('#status-detail-text');
      const statusTag = findWorkbenchElement('#canvas-status-tag');

      statusBox.className = 'topology-status-card topology-status-preview';
      statusTitle.innerText = t('wheelsetLacingTopology.review.previewTitle');
      statusDetail.innerText = topology.spoke_head_style === 'straight_pull'
        ? topology.selection === '21_g3'
          ? t('wheelsetLacingTopology.review.previewDetailG3StraightPull', { holes: numHoles })
          : t('wheelsetLacingTopology.review.previewDetailStraightPull', {
            holes: numHoles,
            cross: topology.cross,
          })
        : t('wheelsetLacingTopology.review.previewDetail', {
          holes: numHoles,
          cross: topology.cross,
        });
      statusTag.innerText = t('wheelsetLacingTopology.review.tagPreview');
      statusTag.style.background = 'rgba(5, 150, 105, 0.1)';
      statusTag.style.color = '#059669';
    }

watch(wheelsetLacingTopologies, async (loadedTopologies) => {
  if (!isInteractiveBlueprintMounted || loadedTopologies.length === 0) return
  if (!findWheelsetLacingTopologySummary(state.topologySelection, state.cross, state.spokeHeadStyle)) {
    const fallbackTopology = findPreferredWheelsetLacingTopology(
      state.spokeHeadStyle,
      state.topologySelection,
      state.cross,
    ) || loadedTopologies[0];
    state.topologySelection = fallbackTopology.selection;
    state.cross = fallbackTopology.cross;
  }
  await nextTick()
  renderControls()
  void refreshWheelsetLacingDisplayGeometryFromBackend()
}, { flush: 'post' })

onMounted(() => {
  isInteractiveBlueprintMounted = true
  renderControls()
  if (backendDisplayGeometry.value) {
    renderBlueprint()
    return
  }
  if (!selectedTopologySummary.value) {
    renderBlueprint()
    return
  }
  void refreshWheelsetLacingDisplayGeometryFromBackend()
})

onBeforeUnmount(() => {
  isInteractiveBlueprintMounted = false
  if (displayGeometryRefreshTimer !== null) {
    window.clearTimeout(displayGeometryRefreshTimer)
  }
  displayGeometryController?.abort()
})



</script>

<style scoped>
/* ==========================================================================
       ERP UDS 工业设计系统规范 (v1.0) - 浅色工业工程图纸标准 (Light Blueprint)
       ========================================================================== */
    .spoke-lacing-page {
      --bg-base: #f8fafc;            /* Slate-50 */
      --bg-surface: #ffffff;         /* 纯白 */
      --bg-card: #ffffff;
      --bg-card-hover: #f1f5f9;
      --bg-inset: #f1f5f9;           /* Slate-100 */
      --border-line: rgba(15, 23, 42, 0.08);
      --border-dashed: 1px dashed rgba(15, 23, 42, 0.16);
      --border-focus: #0f172a;

      /* 语义色 */
      --accent-primary: #059669;     /* Tanzanite 翡翠绿 (驱动侧牵引条) */
      --accent-amber: #d97706;       /* 琥珀金 (驱动侧推力条) */
      --accent-sky: #0284c7;         /* 天蓝 (非驱动侧直拉/交叉) */
      --accent-steel: #475569;       /* 机械冷钢 (基准尺寸) */

      /* 文字色阶 */
      --text-main: #0f172a;
      --text-secondary: #334155;
      --text-muted: #64748b;
      --text-dim: #94a3b8;
    }

    .spoke-lacing-page *:where(:not(.interactive-tool-page-header)) {
      box-sizing: border-box;
      margin: 0;
      padding: 0;
      font-style: normal;
    }

    .spoke-lacing-page {
      background-color: var(--bg-base);
      background-image:
        linear-gradient(rgba(15, 23, 42, 0.035) 1px, transparent 1px),
        linear-gradient(90deg, rgba(15, 23, 42, 0.035) 1px, transparent 1px);
      background-size: 28px 28px;
      color: var(--text-main);
      font-family: var(--tz-font-ui);
      min-height: 100vh;
      padding: 24px;
      display: flex;
      flex-direction: column;
      gap: 20px;
      width: 100%;
      max-width: none;
      margin: 0 auto;
    }

    @media (max-width: 640px) {
      .spoke-lacing-page {
        padding: 16px 0 24px;
      }

    }

    /* 顶层主网格排版 */
    .blueprint-grid {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      grid-template-areas:
        "controls canvas"
        "status canvas";
      gap: 20px;
      align-items: start;
    }

    .controls-column {
      grid-area: controls;
    }

    .canvas-card {
      grid-area: canvas;
    }

    .topology-preview-column {
      grid-area: status;
    }

    .uds-card.display-controls-bottom {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 20px;
    }

    @media (max-width: 960px) {
      .blueprint-grid {
        grid-template-columns: 1fr;
        grid-template-areas:
          "controls"
          "canvas"
          "status";
      }
    }

    @media (max-width: 760px) {
      .uds-card.display-controls-bottom {
        grid-template-columns: minmax(0, 1fr);
      }

      .display-controls-bottom > * {
        min-width: 0;
      }

      .view-mode-grid {
        width: 100%;
        grid-template-columns: repeat(3, minmax(0, 1fr));
      }

      .view-mode-grid > .view-pill-btn {
        min-width: 0;
        height: auto;
        min-height: 40px;
        padding: 6px 4px;
        line-height: 1.35;
        white-space: normal;
        overflow-wrap: anywhere;
      }

      .layer-item {
        gap: 8px;
      }

      .layer-item > span {
        min-width: 0;
        overflow-wrap: anywhere;
      }

      .layer-item input[type="checkbox"] {
        flex: 0 0 auto;
      }
    }

    /* 统一卡片样式 */
    .uds-card {
      background: var(--bg-surface);
      border: var(--border-dashed);
      border-radius: 24px;
      padding: 20px;
      box-shadow: 0 4px 12px rgba(15, 23, 42, 0.02);
      display: flex;
      flex-direction: column;
      gap: 16px;
      position: relative;
    }

    .card-header {
      display: flex;
      justify-content: space-between;
      align-items: center;
      border-bottom: 1px solid var(--border-line);
      padding-bottom: 12px;
    }

    .card-title {
      font-size: 14px;
      font-weight: 900;
      letter-spacing: -0.03em;
      text-transform: uppercase;
      color: var(--text-main);
      display: flex;
      align-items: center;
      gap: 8px;
    }

    .card-tag {
      font-family: var(--tz-font-ui);
      font-size: 14px;
      font-weight: 800;
      padding: 2px 6px;
      border-radius: 9999px;
      background: var(--bg-inset);
      color: var(--text-muted);
    }

    /* 控制面板按钮网格 */
    .selector-group-label {
      font-size: 14px;
      font-weight: 900;
      text-transform: uppercase;
      letter-spacing: 0.1em;
      color: var(--text-muted);
      margin-bottom: 8px;
      display: flex;
      justify-content: space-between;
    }

    .hole-count-control-group > .selector-group-label {
      display: grid;
      grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
      align-items: start;
      gap: 4px 12px;
    }

    .hole-count-control-group > .selector-group-label > span,
    .hole-count-control-group #current-hole-label {
      min-width: 0;
      max-width: 100%;
      overflow-wrap: anywhere;
    }

    .hole-count-control-group #current-hole-label {
      text-align: right;
    }

    .hole-pill-grid {
      display: grid;
      grid-template-columns: repeat(5, minmax(0, 1fr));
      gap: 6px;
    }

    .spoke-head-style-tabs {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 6px;
      background: var(--bg-inset);
      padding: 4px;
      border-radius: 14px;
    }

    [hidden] {
      display: none !important;
    }

    .cross-pill-grid {
      display: grid;
      grid-template-columns: repeat(5, minmax(0, 1fr));
      gap: 6px;
    }

    .view-mode-grid {
      display: grid;
      grid-template-columns: repeat(3, minmax(0, 1fr));
      gap: 6px;
      background: var(--bg-inset);
      padding: 4px;
      border-radius: 14px;
    }

    @media (max-width: 640px) {
      .hole-pill-grid {
        grid-template-columns: repeat(2, minmax(0, 1fr));
      }

      .cross-pill-grid {
        grid-template-columns: repeat(2, minmax(0, 1fr));
      }

      .cross-pill-grid > .uds-pill-btn {
        width: 100%;
        min-width: 0;
        height: auto;
        min-height: 58px;
        padding: 8px 6px;
        line-height: 1.35;
        white-space: normal;
        overflow-wrap: anywhere;
      }

      .cross-pill-grid > .uds-pill-btn > span {
        min-width: 0;
        max-width: 100%;
        text-align: center;
        overflow-wrap: anywhere;
      }
    }

    .uds-pill-btn {
      height: 42px;
      border-radius: 12px;
      border: 1px solid var(--border-line);
      background: var(--bg-inset);
      color: var(--text-secondary);
      font-family: var(--tz-font-ui);
      font-size: 14px;
      font-weight: 800;
      cursor: pointer;
      display: flex;
      flex-direction: column;
      align-items: center;
      justify-content: center;
      gap: 2px;
      transition: all 0.18s ease;
    }

    .hole-pill-grid > .uds-pill-btn {
      width: 100%;
      min-width: 0;
      height: auto;
      min-height: 58px;
      padding: 8px 6px;
      line-height: 1.35;
      white-space: normal;
      overflow-wrap: anywhere;
    }

    .hole-pill-grid > .uds-pill-btn > span {
      min-width: 0;
      max-width: 100%;
      text-align: center;
      overflow-wrap: anywhere;
    }

    .uds-pill-btn:hover:not(:disabled) {
      background: #ffffff;
      border-color: rgba(5, 150, 105, 0.4);
      color: var(--accent-primary);
      transform: translateY(-1px);
    }

    .uds-pill-btn.active {
      background: #ffffff;
      border: 1.5px solid var(--accent-primary);
      color: var(--accent-primary);
      box-shadow: 0 4px 12px rgba(5, 150, 105, 0.12);
    }

    .uds-pill-btn:disabled {
      opacity: 0.35;
      cursor: not-allowed;
      border-color: transparent;
      background: rgba(15, 23, 42, 0.04);
      color: var(--text-dim);
    }

    .uds-pill-btn .sub-text {
      font-size: 14px;
      font-weight: 700;
      text-transform: uppercase;
      letter-spacing: 0.05em;
      opacity: 0.75;
    }

    .view-pill-btn {
      height: 32px;
      border-radius: 10px;
      border: 1px solid transparent;
      background: transparent;
      color: var(--text-muted);
      font-size: 14px;
      font-weight: 800;
      cursor: pointer;
      transition: all 0.15s ease;
    }

    .view-pill-btn.active {
      background: #ffffff;
      color: var(--text-main);
      border-color: rgba(15, 23, 42, 0.1);
      box-shadow: 0 2px 6px rgba(15, 23, 42, 0.04);
    }

    /* 图层控制项 */
    .layer-toggle-group {
      display: flex;
      flex-direction: column;
      gap: 8px;
      background: var(--bg-inset);
      border-radius: 16px;
      padding: 12px;
    }

    .layer-item {
      display: flex;
      justify-content: space-between;
      align-items: center;
      font-size: 14px;
      font-weight: 800;
      color: var(--text-secondary);
      cursor: pointer;
      user-select: none;
    }

    .layer-item input[type="checkbox"] {
      accent-color: var(--accent-primary);
      width: 15px;
      height: 15px;
      cursor: pointer;
    }

    .flange-geometry-control-group {
      display: flex;
      flex-direction: column;
      gap: 8px;
      padding: 12px;
      border: 1px solid var(--border-line);
      border-radius: 16px;
      background: rgba(241, 245, 249, 0.68);
    }

    .g3-geometry-control-group[hidden] {
      display: none !important;
    }

    .control-unit-label {
      color: var(--text-dim);
      font-size: 14px;
      font-weight: 800;
      letter-spacing: 0.04em;
      text-transform: uppercase;
    }

    .flange-geometry-grid {
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 8px;
    }

    .flange-geometry-field {
      display: flex;
      min-width: 0;
      flex-direction: column;
      gap: 4px;
      color: var(--text-secondary);
      font-size: 14px;
      font-weight: 800;
      line-height: 1.2;
    }

    .flange-geometry-input-line {
      display: flex;
      align-items: center;
      gap: 4px;
      color: var(--text-muted);
      font-family: var(--tz-font-ui);
      font-size: 14px;
    }

    .flange-geometry-input-line input {
      width: 100%;
      min-width: 0;
      height: 28px;
      padding: 0 6px;
      border: 1px solid var(--border-line);
      border-radius: 8px;
      background: #ffffff;
      color: var(--text-main);
      font-family: var(--tz-font-ui);
      font-size: 14px;
      font-weight: 800;
    }

    .flange-geometry-input-line input:focus-visible {
      outline: 2px solid rgba(5, 150, 105, 0.35);
      outline-offset: 1px;
      border-color: var(--accent-primary);
    }

    .flange-geometry-input-line input[readonly] {
      background: #f1f5f9;
      color: var(--text-muted);
      cursor: not-allowed;
    }

    .flange-geometry-help {
      color: var(--text-muted);
      font-size: 14px;
      line-height: 1.4;
    }

    .g3-spacing-warning {
      color: #b91c1c;
      font-weight: 700;
    }

    .layer-indicator {
      display: inline-block;
      width: 8px;
      height: 8px;
      border-radius: 50%;
      margin-right: 6px;
    }

    /* 中央图纸画布 */
    .canvas-card {
      padding: 0;
      overflow: hidden;
      display: flex;
      flex-direction: column;
      align-items: center;
    }

    .canvas-toolbar {
      width: 100%;
      padding: 12px 20px;
      border-bottom: 1px solid var(--border-line);
      display: flex;
      justify-content: space-between;
      align-items: center;
      background: var(--bg-surface);
      z-index: 2;
    }

    .canvas-legend-inline {
      display: flex;
      gap: 14px;
      align-items: center;
      font-size: 14px;
      font-weight: 800;
      font-family: var(--tz-font-ui);
      flex-wrap: wrap;
    }

    @media (max-width: 640px) {
      .canvas-toolbar {
        flex-direction: column;
        align-items: stretch;
        gap: 10px;
        padding: 12px 16px;
      }

      .canvas-toolbar > .card-title {
        width: 100%;
        min-width: 0;
        flex-wrap: wrap;
        align-items: flex-start;
        line-height: 1.35;
      }

      .canvas-toolbar > .card-title > span:first-child {
        min-width: 0;
        flex: 1 1 100%;
        overflow-wrap: anywhere;
      }

      .canvas-toolbar > .card-title > .card-tag {
        max-width: 100%;
        white-space: normal;
        overflow-wrap: anywhere;
      }

      .canvas-legend-inline {
        display: grid;
        width: 100%;
        grid-template-columns: repeat(3, minmax(0, 1fr));
        align-items: start;
        gap: 8px;
        font-size: 12px;
      }

      .canvas-legend-inline > span {
        min-width: 0;
        overflow-wrap: anywhere;
      }
    }

    .svg-viewport {
      width: 100%;
      height: 620px;
      position: relative;
      background: radial-gradient(circle at center, rgba(15, 23, 42, 0.015) 0%, rgba(15, 23, 42, 0.04) 100%);
      display: flex;
      align-items: center;
      justify-content: center;
    }

    .svg-viewport svg {
      width: 100%;
      height: 100%;
      max-width: 600px;
      max-height: 600px;
      filter: drop-shadow(0 12px 24px rgba(15, 23, 42, 0.04));
    }

    .flange-profile-viewport {
      width: 100%;
      padding: 12px 20px 16px;
      border-top: 1px solid var(--border-line);
      background: rgba(248, 250, 252, 0.72);
    }

    .flange-profile-toolbar {
      display: flex;
      align-items: center;
      justify-content: space-between;
      gap: 12px;
      margin-bottom: 4px;
    }

    .flange-profile-summary {
      max-width: 60%;
      color: var(--text-muted);
      font-size: 14px;
      line-height: 1.35;
      text-align: right;
    }

    .flange-profile-viewport svg {
      display: block;
      width: 100%;
      height: 142px;
      max-width: 600px;
      margin: 0 auto;
    }

    /* 辐条线交互 */
    .spoke-lacing-page :deep(.spoke-line) {
      transition: stroke 0.15s ease, stroke-width 0.15s ease, opacity 0.2s ease;
      cursor: pointer;
    }

    .spoke-lacing-page :deep(.spoke-line:hover) {
      stroke-width: 4px !important;
      filter: drop-shadow(0 0 6px rgba(5, 150, 105, 0.8));
    }

    .topology-preview-column {
      display: flex;
      flex-direction: column;
      gap: 20px;
    }

    /* 拓扑生成状态卡片 */
    .topology-status-card {
      border-radius: 18px;
      padding: 14px 16px;
      border: 1px solid transparent;
      display: flex;
      flex-direction: column;
      gap: 6px;
    }

    .topology-status-preview {
      background: rgba(5, 150, 105, 0.06);
      border-color: rgba(5, 150, 105, 0.25);
      color: #047857;
    }

    .topology-status-error {
      background: rgba(185, 28, 28, 0.06);
      border-color: rgba(185, 28, 28, 0.25);
      color: #b91c1c;
    }

    .status-header-line {
      display: flex;
      align-items: center;
      gap: 8px;
      font-size: 14px;
      font-weight: 900;
      text-transform: uppercase;
      letter-spacing: 0.05em;
    }

    .status-detail-text {
      font-size: 14px;
      line-height: 1.45;
      color: var(--text-secondary);
    }

/* Spoke lines are inserted into the SVG by the blueprint renderer after mount. */
.spoke-lacing-page :deep(.spoke-line) {
  vector-effect: non-scaling-stroke;
}

.spoke-lacing-page--preview {
  width: 100%;
  min-height: 0;
  max-width: none;
  padding: 0;
  margin: 0;
  gap: 0;
  background: transparent;
}

.spoke-lacing-page--preview .blueprint-grid {
  grid-template-columns: minmax(14rem, 0.72fr) minmax(0, 1.28fr);
  gap: 0.75rem;
  width: 100%;
}

.spoke-lacing-page--preview .controls-column .card-header,
.spoke-lacing-page--preview .flange-geometry-control-group,
.spoke-lacing-page--preview .g3-geometry-control-group,
.spoke-lacing-page--preview .display-controls-bottom,
.spoke-lacing-page--preview .view-mode-control-group,
.spoke-lacing-page--preview .layer-toggle-group,
.spoke-lacing-page--preview .flange-profile-viewport,
.spoke-lacing-page--preview .topology-preview-column {
  display: none !important;
}

.spoke-lacing-page--preview .controls-column,
.spoke-lacing-page--preview .canvas-card {
  min-width: 0;
  padding: 0.9rem;
}

.spoke-lacing-page--preview .svg-viewport {
  min-height: min(64vh, 34rem);
}

@media (max-width: 760px) {
  .spoke-lacing-page--preview .blueprint-grid {
    grid-template-columns: minmax(0, 1fr);
  }

  .spoke-lacing-page--preview .svg-viewport {
    min-height: 20rem;
  }
}

.spoke-lacing-page--diagram {
  width: 100%;
  min-height: 0;
  max-width: none;
  margin: 0;
  padding: 0;
  gap: 0;
  background: transparent;
}

.spoke-lacing-page--diagram .blueprint-grid {
  grid-template-columns: minmax(0, 1fr);
  grid-template-areas: "canvas";
  width: 100%;
  gap: 0;
}

.spoke-lacing-page--diagram .controls-column,
.spoke-lacing-page--diagram .display-controls-bottom,
.spoke-lacing-page--diagram .topology-preview-column,
.spoke-lacing-page--diagram .canvas-toolbar,
.spoke-lacing-page--diagram .flange-profile-viewport {
  display: none !important;
}

.spoke-lacing-page--diagram .canvas-card {
  grid-area: canvas;
  width: 100%;
  min-width: 0;
  padding: 0;
  border: 0;
  border-radius: 0;
  background: transparent;
  box-shadow: none;
  gap: 0;
}

.spoke-lacing-page--diagram .svg-viewport {
  height: 164px;
  min-height: 164px;
  background: transparent;
}

.spoke-lacing-page--diagram .svg-viewport svg {
  max-width: 164px;
  max-height: 164px;
  filter: none;
}
</style>
