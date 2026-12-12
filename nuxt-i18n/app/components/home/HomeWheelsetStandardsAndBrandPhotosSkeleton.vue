<template>
  <section class="bg-transparent py-8 tz-text-primary sm:py-12 lg:py-20" aria-hidden="true">
    <div class="page-content-shell px-0 md:px-6">
      <div class="border-b border-[#059669]/20 pb-3">
        <div class="flex items-end justify-between gap-4">
          <div class="space-y-2">
            <div class="h-3 w-28 animate-pulse rounded bg-[#059669]/15"></div>
            <div class="h-5 w-60 animate-pulse rounded tz-surface-subtle"></div>
          </div>
          <div class="flex gap-2">
            <div class="h-8 w-8 animate-pulse rounded-full tz-surface-subtle"></div>
            <div class="h-8 w-8 animate-pulse rounded-full tz-surface-subtle"></div>
          </div>
        </div>
      </div>

      <div class="mt-4 flex gap-3 overflow-hidden">
        <article
          v-for="index in 3"
          :key="index"
          class="aspect-square w-[min(82vw,20rem)] shrink-0 animate-pulse rounded-lg border tz-border-subtle tz-surface-subtle sm:w-[min(29vw,19.5rem)]"
        ></article>
      </div>

      <div class="mt-2 flex justify-center gap-2">
        <div v-for="index in 5" :key="index" class="h-12 w-12 animate-pulse rounded-full bg-white/[0.035]"></div>
      </div>

      <div class="mt-8 border-b border-[#059669]/20 pb-3 lg:mt-12">
        <div class="flex items-end justify-between gap-4">
          <div class="space-y-2">
            <div class="h-3 w-24 animate-pulse rounded bg-[#059669]/15"></div>
            <div class="h-5 w-40 animate-pulse rounded tz-surface-subtle"></div>
          </div>
          <div class="flex gap-2">
            <div class="h-8 w-8 animate-pulse rounded-full tz-surface-subtle"></div>
            <div class="h-8 w-8 animate-pulse rounded-full tz-surface-subtle"></div>
          </div>
        </div>
      </div>

      <div class="mt-4 flex gap-3 overflow-hidden">
        <div
          v-for="index in 3"
          :key="index"
          class="aspect-[4/3] w-[min(82vw,23rem)] shrink-0 animate-pulse rounded-lg border tz-border-subtle tz-surface-subtle sm:w-[min(62vw,23rem)] lg:w-[min(29vw,25rem)]"
        ></div>
      </div>

      <div class="mt-2 flex justify-center gap-2">
        <div v-for="index in 5" :key="index" class="h-12 w-12 animate-pulse rounded-full bg-white/[0.035]"></div>
      </div>
    </div>
  </section>
</template>
