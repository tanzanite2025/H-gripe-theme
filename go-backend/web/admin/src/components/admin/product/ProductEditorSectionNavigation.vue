<script setup lang="ts">
const props = defineProps<{
  sections: readonly { id: string; label: string }[]
  scrollContainer: HTMLElement | null
}>()

const scrollToProductEditorSection = (sectionId: string): void => {
  const scrollContainer = props.scrollContainer
  if (!scrollContainer) return

  const section = scrollContainer.querySelector<HTMLElement>(`#${CSS.escape(sectionId)}`)
  if (!section) return

  section.focus({ preventScroll: true })
  const scrollPadding = Number.parseFloat(getComputedStyle(scrollContainer).paddingBlockStart) || 0
  scrollContainer.scrollTo({
    top: scrollContainer.scrollTop + section.getBoundingClientRect().top - scrollContainer.getBoundingClientRect().top - scrollPadding,
  })
}
</script>

<template>
  <nav aria-label="商品编辑分区" class="min-w-0 shrink-0 overflow-x-auto overscroll-x-contain border-b border-dashed px-3 [scrollbar-width:thin] sm:px-5">
    <ul class="flex w-max min-w-full items-center gap-1.5">
      <li v-for="section in sections" :key="section.id" class="shrink-0">
        <a
          :href="`#${section.id}`"
          class="inline-flex min-h-11 items-center whitespace-nowrap rounded-lg px-2.5 text-sm font-semibold text-foreground hover:bg-muted focus-visible:bg-muted focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-ring"
          @click.prevent="scrollToProductEditorSection(section.id)"
        >{{ section.label }}</a>
      </li>
    </ul>
  </nav>
</template>
