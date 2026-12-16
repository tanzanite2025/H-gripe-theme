<template>
  <div class="space-y-4">
    <AdminPageHeader
      :title="t('googleOAuthLoginGuide.title')"
      :description="t('googleOAuthLoginGuide.description')"
    >
      <template #actions>
        <a
          href="https://console.cloud.google.com/auth/clients"
          target="_blank"
          rel="noreferrer"
          class="inline-flex min-h-9 items-center gap-2 rounded-lg border bg-background px-3 text-sm font-semibold transition-colors hover:bg-muted"
        >
          <ExternalLink class="size-4" aria-hidden="true" />
          {{ t('googleOAuthLoginGuide.consoleLink') }}
        </a>
      </template>
    </AdminPageHeader>

    <div class="grid gap-4 xl:grid-cols-2">
      <section class="rounded-2xl border bg-muted/20 p-4 md:p-5">
        <div class="flex items-start gap-3">
          <span class="mt-0.5 grid size-9 shrink-0 place-items-center rounded-xl bg-primary/10 text-primary">
            <Globe2 class="size-5" aria-hidden="true" />
          </span>
          <div>
            <p class="text-xs font-black uppercase tracking-widest text-muted-foreground/70">
              {{ t('googleOAuthLoginGuide.overviewEyebrow') }}
            </p>
            <h2 class="mt-1 text-base font-black">{{ t('googleOAuthLoginGuide.overviewTitle') }}</h2>
            <p class="mt-2 text-sm leading-6 text-muted-foreground">
              {{ t('googleOAuthLoginGuide.overviewBody') }}
            </p>
          </div>
        </div>
      </section>

      <section class="rounded-2xl border border-sky-500/20 bg-sky-500/5 p-4 md:p-5">
        <div class="flex items-start gap-3">
          <span class="mt-0.5 grid size-9 shrink-0 place-items-center rounded-xl bg-sky-500/10 text-sky-700 dark:text-sky-300">
            <ShieldCheck class="size-5" aria-hidden="true" />
          </span>
          <div>
            <h2 class="text-base font-black">{{ t('googleOAuthLoginGuide.merchantTitle') }}</h2>
            <p class="mt-2 text-sm leading-6 text-muted-foreground">
              {{ t('googleOAuthLoginGuide.merchantBody') }}
            </p>
          </div>
        </div>
      </section>
    </div>

    <section class="rounded-2xl border bg-background p-4 md:p-5">
      <div class="mb-4 flex items-center gap-2">
        <KeyRound class="size-5 text-primary" aria-hidden="true" />
        <h2 class="text-base font-black">{{ t('googleOAuthLoginGuide.fieldsTitle') }}</h2>
      </div>

      <div class="divide-y">
        <article class="grid gap-2 py-4 first:pt-0 md:grid-cols-[15rem_minmax(0,1fr)] md:gap-5">
          <h3 class="text-sm font-bold">{{ t('googleOAuthLoginGuide.clientNameTitle') }}</h3>
          <p class="text-sm leading-6 text-muted-foreground">{{ t('googleOAuthLoginGuide.clientNameBody') }}</p>
        </article>

        <article class="grid gap-2 py-4 md:grid-cols-[15rem_minmax(0,1fr)] md:gap-5">
          <h3 class="text-sm font-bold">{{ t('googleOAuthLoginGuide.javascriptOriginsTitle') }}</h3>
          <div class="space-y-3 text-sm leading-6 text-muted-foreground">
            <p>{{ t('googleOAuthLoginGuide.javascriptOriginsBody') }}</p>
            <div>
              <p class="mb-2 font-semibold text-foreground">{{ t('googleOAuthLoginGuide.productionOriginsLabel') }}</p>
              <ul class="flex flex-wrap gap-2">
                <li><code class="rounded-md border bg-muted px-2 py-1">https://learn.gripe</code></li>
                <li><code class="rounded-md border bg-muted px-2 py-1">https://www.learn.gripe</code></li>
                <li><code class="rounded-md border bg-muted px-2 py-1">https://admin.learn.gripe</code></li>
              </ul>
            </div>
            <div>
              <p class="mb-2 font-semibold text-foreground">{{ t('googleOAuthLoginGuide.localOriginsLabel') }}</p>
              <ul class="flex flex-wrap gap-2">
                <li><code class="rounded-md border bg-muted px-2 py-1">http://localhost:20240</code></li>
                <li><code class="rounded-md border bg-muted px-2 py-1">http://localhost:20242</code></li>
              </ul>
              <p class="mt-2">{{ t('googleOAuthLoginGuide.localOriginsBody') }}</p>
            </div>
            <p class="rounded-lg border border-amber-500/25 bg-amber-500/5 p-3 text-amber-900 dark:text-amber-100">
              {{ t('googleOAuthLoginGuide.windowsPortsNote') }}
            </p>
          </div>
        </article>

        <article class="grid gap-2 py-4 md:grid-cols-[15rem_minmax(0,1fr)] md:gap-5">
          <h3 class="text-sm font-bold">{{ t('googleOAuthLoginGuide.redirectUrisTitle') }}</h3>
          <p class="text-sm leading-6 text-muted-foreground">{{ t('googleOAuthLoginGuide.redirectUrisBody') }}</p>
        </article>

        <article class="grid gap-2 py-4 md:grid-cols-[15rem_minmax(0,1fr)] md:gap-5">
          <h3 class="text-sm font-bold">{{ t('googleOAuthLoginGuide.clientIdTitle') }}</h3>
          <p class="text-sm leading-6 text-muted-foreground">{{ t('googleOAuthLoginGuide.clientIdBody') }}</p>
        </article>

        <article class="grid gap-2 py-4 last:pb-0 md:grid-cols-[15rem_minmax(0,1fr)] md:gap-5">
          <h3 class="text-sm font-bold">{{ t('googleOAuthLoginGuide.clientSecretTitle') }}</h3>
          <p class="text-sm leading-6 text-muted-foreground">{{ t('googleOAuthLoginGuide.clientSecretBody') }}</p>
        </article>
      </div>
    </section>

    <section class="rounded-2xl border bg-muted/20 p-4 md:p-5">
      <h2 class="text-base font-black">{{ t('googleOAuthLoginGuide.setupTitle') }}</h2>
      <p class="mt-2 text-sm leading-6 text-muted-foreground">{{ t('googleOAuthLoginGuide.setupBody') }}</p>
      <div class="mt-4 rounded-lg border bg-background px-3 py-2 font-mono text-sm">
        GOOGLE_CLIENT_ID
      </div>
      <div class="mt-4 border-t pt-4">
        <h3 class="text-sm font-bold">{{ t('googleOAuthLoginGuide.googleMerchantCallbackTitle') }}</h3>
        <p class="mt-1 text-sm leading-6 text-muted-foreground">
          {{ t('googleOAuthLoginGuide.googleMerchantCallbackBody') }}
        </p>
        <code class="mt-2 block break-all rounded-lg border bg-background px-3 py-2 text-sm">
          https://learn.gripe/api/admin/google-merchant/oauth/callback
        </code>
      </div>
    </section>
  </div>
</template>

<script setup lang="ts">
import { ExternalLink, Globe2, KeyRound, ShieldCheck } from '@lucide/vue'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()
</script>
