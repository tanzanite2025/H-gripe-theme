<template>
  <section
    class="spoke-head-step"
    :class="$attrs.class"
    aria-labelledby="spoke-head-step-title"
  >
    <SpokeStepNavigation
      :current-step="currentStep"
      @select="emit('select-step', $event)"
      @next="emit('next')"
    />

    <div class="spoke-head-step__intro">
      <div>
        <h2 id="spoke-head-step-title" class="spoke-head-step__title">
          {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.stepOnePrompt', '先选择与你的花鼓匹配的辐条类型') }}
        </h2>
        <button
          type="button"
          class="spoke-head-step__help-trigger"
          :aria-label="t('resourcesSpokeCalculator.calculator.physicalCorrections.spokeTypeDiagramHelp', '查看辐条类型示意图')"
          aria-haspopup="dialog"
          aria-controls="spoke-head-type-help-dialog"
          :aria-expanded="isSpokeHeadTypeHelpDialogOpen"
          @click="openSpokeHeadTypeHelpDialog"
        >
          <span aria-hidden="true">?</span>
        </button>
      </div>
    </div>

    <div class="spoke-head-step__options" role="group" :aria-label="t('resourcesSpokeCalculator.calculator.physicalCorrections.spokeHeadType', '花鼓辐条头类型')">
      <button
        type="button"
        class="spoke-head-step__option"
        :class="{ 'spoke-head-step__option--selected': selectedType === 'j_bend' }"
        :aria-pressed="selectedType === 'j_bend'"
        @click="selectedType = 'j_bend'"
      >
        <span class="spoke-head-step__option-head">
          <span class="spoke-head-step__number">A</span>
          <span class="spoke-head-step__option-title">
            {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.jBend', 'J 弯头') }}
          </span>
          <span v-if="selectedType === 'j_bend'" class="spoke-head-step__selected-mark" aria-hidden="true">✓</span>
        </span>

        <span class="spoke-head-step__option-content">
          <span
            class="spoke-head-step__diagram spoke-head-step__diagram--j-bend"
            aria-hidden="true"
          >
            <img
              src="/technical/spoke-calculator/head-types/j-bend-spoke.webp"
              :alt="t('resourcesSpokeCalculator.calculator.physicalCorrections.jBendHint', 'The spoke forms a hook at the flange hole.')"
            />
          </span>
          <span class="spoke-head-step__explanation">
            {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.jBendHint', 'The spoke forms a hook at the flange hole.') }}
          </span>
        </span>
      </button>

      <button
        type="button"
        class="spoke-head-step__option"
        :class="{ 'spoke-head-step__option--selected': selectedType === 'straight_pull' }"
        :aria-pressed="selectedType === 'straight_pull'"
        @click="selectedType = 'straight_pull'"
      >
        <span class="spoke-head-step__option-head">
          <span class="spoke-head-step__number">B</span>
          <span class="spoke-head-step__option-title">
            {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.straightPull', '直拉式') }}
          </span>
          <span v-if="selectedType === 'straight_pull'" class="spoke-head-step__selected-mark" aria-hidden="true">✓</span>
        </span>

        <span class="spoke-head-step__option-content">
          <span
            class="spoke-head-step__diagram spoke-head-step__diagram--straight-pull"
            aria-hidden="true"
          >
            <img
              src="/technical/spoke-calculator/head-types/straight-pull-spoke.webp"
              :alt="t('resourcesSpokeCalculator.calculator.physicalCorrections.straightPullHint', 'The spoke exits the hub slot in a straight line with no J-shaped bend.')"
            />
          </span>
          <span class="spoke-head-step__explanation">
            {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.straightPullHint', 'The spoke exits the hub slot in a straight line with no J-shaped bend.') }}
          </span>
        </span>
      </button>
    </div>

    <SpokeHeadMeasurementGuide />

  </section>

  <Teleport v-if="isSpokeHeadTypeHelpDialogOpen" to="body">
    <dialog
      id="spoke-head-type-help-dialog"
      ref="spokeHeadTypeHelpDialog"
      class="spoke-head-step__help-dialog"
      aria-modal="true"
      aria-labelledby="spoke-head-type-help-dialog-title"
      @click.self="closeSpokeHeadTypeHelpDialog"
      @close="syncSpokeHeadTypeHelpDialogState"
    >
      <header class="spoke-head-step__help-dialog-header">
        <h3 id="spoke-head-type-help-dialog-title" class="spoke-head-step__help-dialog-title">
          {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.spokeTypeDiagramTitle', '辐条类型示意图') }}
        </h3>
        <button
          type="button"
          class="spoke-head-step__help-dialog-close"
          :aria-label="t('resourcesSpokeCalculator.calculator.physicalCorrections.closeSpokeTypeDiagram', '关闭示意图')"
          @click="closeSpokeHeadTypeHelpDialog"
        >
          <span aria-hidden="true">×</span>
        </button>
      </header>

      <div class="spoke-head-step__help-dialog-options">
        <article class="spoke-head-step__help-dialog-option">
          <h4 class="spoke-head-step__help-dialog-option-title">
            {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.jBend', 'J 弯头') }}
          </h4>
          <span class="spoke-head-step__diagram spoke-head-step__diagram--j-bend">
            <img
              src="/technical/spoke-calculator/head-types/j-bend-spoke.webp"
              :alt="t('resourcesSpokeCalculator.calculator.physicalCorrections.jBend', 'J 弯头')"
            />
          </span>
          <p class="spoke-head-step__help-dialog-description">
            {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.jBendHint', '辐条在法兰孔处形成弯头。') }}
          </p>
        </article>

        <article class="spoke-head-step__help-dialog-option">
          <h4 class="spoke-head-step__help-dialog-option-title">
            {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.straightPull', '直拉式') }}
          </h4>
          <span class="spoke-head-step__diagram spoke-head-step__diagram--straight-pull">
            <img
              src="/technical/spoke-calculator/head-types/straight-pull-spoke.webp"
              :alt="t('resourcesSpokeCalculator.calculator.physicalCorrections.straightPull', '直拉式')"
            />
          </span>
          <p class="spoke-head-step__help-dialog-description">
            {{ t('resourcesSpokeCalculator.calculator.physicalCorrections.straightPullHint', '辐条沿花鼓槽位直线引出，没有 J 形弯头。') }}
          </p>
        </article>
      </div>
    </dialog>
  </Teleport>
</template>

<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import { useI18n } from '#imports'
import SpokeHeadMeasurementGuide from '~/components/SpokeHeadMeasurementGuide.vue'
import SpokeStepNavigation from '~/components/SpokeStepNavigation.vue'

const { t } = useI18n()
defineOptions({ inheritAttrs: false })
const props = withDefaults(defineProps<{
  currentStep?: number
  modelValue?: 'j_bend' | 'straight_pull'
}>(), {
  currentStep: 1,
  modelValue: 'j_bend',
})

const emit = defineEmits<{
  'update:modelValue': [value: 'j_bend' | 'straight_pull']
  'select-step': [step: number]
  next: []
}>()

const spokeHeadTypeHelpDialog = ref<HTMLDialogElement | null>(null)
const isSpokeHeadTypeHelpDialogOpen = ref(false)

const openSpokeHeadTypeHelpDialog = () => {
  isSpokeHeadTypeHelpDialogOpen.value = true
  void nextTick(() => {
    if (!spokeHeadTypeHelpDialog.value?.open) {
      spokeHeadTypeHelpDialog.value?.showModal()
    }
  })
}

const closeSpokeHeadTypeHelpDialog = () => {
  if (spokeHeadTypeHelpDialog.value?.open) {
    spokeHeadTypeHelpDialog.value.close()
  }
  isSpokeHeadTypeHelpDialogOpen.value = false
}

const syncSpokeHeadTypeHelpDialogState = () => {
  isSpokeHeadTypeHelpDialogOpen.value = false
}

const selectedType = computed({
  get: () => props.modelValue,
  set: value => emit('update:modelValue', value),
})
</script>

<style scoped>
.spoke-head-step {
  --head-step-border: rgba(15, 23, 42, 0.12);
  --head-step-text: #0f172a;
  --head-step-muted: #475569;
  --head-step-accent: #059669;
  width: 100%;
  padding: 20px;
  border: 1px dashed rgba(15, 23, 42, 0.16);
  border-radius: 24px;
  background:
    linear-gradient(rgba(15, 23, 42, 0.035) 1px, transparent 1px),
    linear-gradient(90deg, rgba(15, 23, 42, 0.035) 1px, transparent 1px),
    #f8fafc;
  background-size: 28px 28px;
  color: var(--head-step-text);
}

.spoke-head-step__intro {
  margin-bottom: 14px;
  text-align: center;
}

.spoke-head-step__intro > div {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 7px;
}

.spoke-head-step__help-trigger {
  display: none;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  padding: 0;
  border: 1px solid rgba(15, 23, 42, 0.28);
  border-radius: 9999px;
  background: #ffffff;
  color: #475569;
  font: inherit;
  font-size: 14px;
  font-weight: 800;
  line-height: 1;
  vertical-align: middle;
  cursor: pointer;
}

.spoke-head-step__help-trigger:focus-visible,
.spoke-head-step__help-dialog-close:focus-visible {
  outline: 2px solid var(--head-step-accent);
  outline-offset: 3px;
}

.spoke-head-step__help-dialog {
  width: min(680px, calc(100vw - 32px));
  max-width: none;
  max-height: min(90dvh, 760px);
  padding: 18px;
  overflow-y: auto;
  border: 1px solid rgba(15, 23, 42, 0.14);
  border-radius: 20px;
  background: #ffffff;
  color: #0f172a;
  box-shadow: 0 24px 70px rgba(15, 23, 42, 0.24);
}

.spoke-head-step__help-dialog::backdrop {
  background: rgba(15, 23, 42, 0.55);
  backdrop-filter: blur(2px);
}

.spoke-head-step__help-dialog-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 14px;
}

.spoke-head-step__help-dialog-title {
  margin: 0;
  font-size: 17px;
  font-weight: 800;
}

.spoke-head-step__help-dialog-close {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 34px;
  height: 34px;
  flex: 0 0 auto;
  border: 1px solid rgba(15, 23, 42, 0.12);
  border-radius: 9999px;
  background: #f8fafc;
  color: #334155;
  font: inherit;
  font-size: 23px;
  line-height: 1;
  cursor: pointer;
}

.spoke-head-step__help-dialog-options {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.spoke-head-step__help-dialog-option {
  display: grid;
  gap: 9px;
  min-width: 0;
  padding: 12px;
  border: 1px solid rgba(15, 23, 42, 0.1);
  border-radius: 16px;
  background: #f8fafc;
}

.spoke-head-step__help-dialog-option-title {
  margin: 0;
  font-size: 15px;
  font-weight: 800;
}

.spoke-head-step__help-dialog .spoke-head-step__diagram {
  width: 100%;
}

.spoke-head-step__help-dialog-description {
  margin: 0;
  color: #475569;
  font-size: 14px;
  line-height: 1.5;
}

.spoke-head-step__title {
  margin: 0;
  font-size: 15px;
  font-weight: 800;
  line-height: 1.35;
}

.spoke-head-step__options {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 14px;
}

.spoke-head-step__option {
  display: grid;
  gap: 10px;
  min-width: 0;
  padding: 12px;
  border: 1px solid var(--head-step-border);
  border-radius: 20px;
  background: #ffffff;
  color: inherit;
  text-align: left;
  cursor: pointer;
  transition: border-color 0.18s ease, box-shadow 0.18s ease, transform 0.18s ease;
}

.spoke-head-step__option:hover {
  border-color: rgba(5, 150, 105, 0.48);
  box-shadow: 0 10px 22px rgba(15, 23, 42, 0.08);
  transform: translateY(-1px);
}

.spoke-head-step__option:focus-visible {
  outline: 2px solid var(--head-step-accent);
  outline-offset: 3px;
}

.spoke-head-step__option--selected {
  border-color: var(--head-step-accent);
  box-shadow: inset 0 0 0 1px var(--head-step-accent), 0 10px 22px rgba(5, 150, 105, 0.1);
}

.spoke-head-step__option-head {
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.spoke-head-step__number,
.spoke-head-step__selected-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  flex: 0 0 auto;
  border-radius: 9999px;
  font-size: 14px;
  font-weight: 900;
}

.spoke-head-step__number {
  background: rgba(15, 23, 42, 0.06);
  color: #334155;
}

.spoke-head-step__option--selected .spoke-head-step__number {
  background: var(--head-step-accent);
  color: #ffffff;
}

.spoke-head-step__option-title {
  min-width: 0;
  color: var(--head-step-text);
  font-size: 14px;
  font-weight: 800;
}

.spoke-head-step__selected-mark {
  margin-left: auto;
  background: var(--head-step-accent);
  color: #ffffff;
}

.spoke-head-step__option-content {
  display: grid;
  grid-template-columns: minmax(0, 1.55fr) minmax(120px, 0.7fr);
  gap: 12px;
  align-items: center;
  min-width: 0;
}

.spoke-head-step__diagram {
  display: block;
  overflow: hidden;
  max-width: 600px;
  margin-inline: auto;
  aspect-ratio: 2 / 1;
  border: 1px solid rgba(15, 23, 42, 0.1);
  border-radius: 16px;
  background-color: #ffffff;
}

.spoke-head-step__diagram img {
  display: block;
  width: 100%;
  height: 100%;
  aspect-ratio: 2 / 1;
  object-fit: contain;
}

.spoke-head-step__explanation {
  align-self: stretch;
  display: flex;
  align-items: center;
  padding: 12px;
  border: 1px solid rgba(15, 23, 42, 0.08);
  border-radius: 14px;
  background: #f8fafc;
  color: var(--head-step-muted);
  font-size: 14px;
  line-height: 1.55;
}

@media (max-width: 767px) {
  .spoke-head-step {
    padding: 16px;
    border-radius: 20px;
  }

  .spoke-head-step__intro {
    margin-bottom: 12px;
  }

  .spoke-head-step__help-trigger {
    display: inline-flex;
  }

  .spoke-head-step__options {
    grid-template-columns: 1fr;
  }

  .spoke-head-step__option-content {
    grid-template-columns: 1fr;
  }

  .spoke-head-step__option--selected {
    background: #f0fdf4;
    border-color: var(--head-step-accent);
    box-shadow: inset 0 0 0 1px var(--head-step-accent), 0 8px 18px rgba(5, 150, 105, 0.12);
  }

  .spoke-head-step__option--selected .spoke-head-step__explanation {
    border-color: #1e293b;
    background: #1e293b;
    color: #f8fafc;
  }

  .spoke-head-step__option .spoke-head-step__diagram {
    display: none;
  }

  .spoke-head-step__help-dialog {
    width: calc(100vw - 24px);
    max-height: min(88dvh, 760px);
    padding: 14px;
    border-radius: 18px;
  }

  .spoke-head-step__help-dialog-options {
    grid-template-columns: 1fr;
    gap: 10px;
  }

  .spoke-head-step__help-dialog-option {
    gap: 7px;
    padding: 10px;
  }

  .spoke-head-step__help-dialog .spoke-head-step__diagram {
    max-width: 420px;
    aspect-ratio: 2.15 / 1;
  }

  .spoke-head-step__help-dialog .spoke-head-step__diagram img {
    aspect-ratio: 2.15 / 1;
  }
}
</style>
