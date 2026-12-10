<template>
	<div
		:ref="setHeaderRootElementAndInitializeClientNavigation"
		class="fixed top-0 left-0 w-full z-[900] site-header-root"
	>
		<div
			class="site-header-surface relative w-full rounded-none px-4 py-2 md:px-0 md:py-0"
		>
			<!-- 桌面端：全宽单层横向导航（1280px+） -->
			<div v-if="!isMobileViewport" class="flex flex-col items-stretch">
				<div class="site-header-mainbar desktop-header-grid w-full grid items-center gap-4 px-4 lg:px-8 py-0 min-h-[64px]">

					<!-- Logo -->
					<div class="flex items-center justify-start">
						<NuxtLink v-if="hasSiteLogo" :to="localePath('/')" class="site-header-brand site-header-brand--desktop site-header-brand--image" :aria-label="brandHomeLabel">
							<!-- Original asset dimensions are metadata; the header uses a fixed display box. -->
							<StorefrontImage
								v-if="hasSiteLogo"
								:src="siteLogo"
								alt=""
								class="site-header-brand__image"
								preset="logo"
								loading="eager"
								decoding="async"
								@error="handleSiteLogoError"
							/>
						</NuxtLink>
					</div>

					<!-- Nav (Centered) -->
					<nav class="flex items-center justify-center gap-5 lg:gap-8 xl:gap-10 relative" data-header-mega-nav>
						<!-- Vertical Divider Left -->
						<div class="hidden"></div>

						<button
							v-for="section in primaryMegaNavSections"
							:key="section.id"
							type="button"
							class="site-header-menu-laser"
							:class="{ 'site-header-menu-laser--active': currentMegaNavId === section.id }"
							:aria-controls="megaPanelId"
							:aria-expanded="activeMegaNavId === section.id"
							aria-haspopup="dialog"
							@pointerenter="warmPrimaryNavigationSectionOnIntent(section.id)"
							@focus="warmPrimaryNavigationSectionOnIntent(section.id)"
							@click.stop="toggleMegaNav(section.id)"
							@keydown.enter.prevent="toggleMegaNav(section.id)"
							@keydown.space.prevent="toggleMegaNav(section.id)"
							@keydown.down.prevent="openMegaNav(section.id)"
						>
							<span class="site-header-menu-laser__text">{{ t(section.labelKey, section.labelFallback) }}</span>
							<Icon
								name="lucide:chevron-down"
								class="site-header-menu-laser__icon"
								:class="{ 'rotate-180 text-[#059669]': activeMegaNavId === section.id }"
							/>
						</button>

						<!-- Vertical Divider Right -->
						<div class="hidden"></div>
					</nav>

					<!-- Right Actions -->
					<div class="site-header-actions flex items-center justify-end">
						<!-- Search -->
						<div class="site-header-action-cell site-header-action-cell--search">
							<button
								ref="desktopContentNavigationTriggerRef"
								type="button"
								class="site-header-action-button site-header-search-trigger"
								@click.stop="toggleContentNavigationTransition"
								:aria-label="contentNavigationTriggerLabel"
								:aria-expanded="contentNavigationTransitionOpen"
							>
								<Icon name="lucide:search" class="site-header-search-trigger__icon" />
							</button>
							<div
								v-if="!contentNavigationTransitionOpen"
								class="site-header-search-hint"
								role="tooltip"
							>
								<span class="site-header-search-hint__title">{{ contentNavigationTriggerLabel }}</span>
								<span class="site-header-search-hint__body">{{ contentNavigationTriggerBody }}</span>
							</div>
						</div>

						<!-- Language -->
						<div class="site-header-action-cell site-header-language-wrapper relative" data-lang-wrapper>
							<button
								ref="desktopLanguageTriggerRef"
								class="site-header-action-button site-header-language-trigger tz-text-secondary transition-colors"
								@click.stop="toggleDropdown"
								@keydown="onButtonKeydown"
								:id="buttonId"
								:aria-controls="dropdownId"
								aria-haspopup="dialog"
								:aria-expanded="isOpen"
								:aria-label="languagePickerTriggerLabel"
							>
								<span v-if="currentLocaleFlagSrc" class="inline-flex h-5 w-5 items-center justify-center" aria-hidden="true">
										<img :src="currentLocaleFlagSrc" alt="" width="20" height="20" class="block h-5 w-5" />
								</span>
								<Icon v-else name="lucide:languages" class="h-5 w-5" aria-hidden="true" />
								<span class="text-[14px] font-bold uppercase leading-none">{{ currentLocaleLabel }}</span>
							</button>

						</div>

					</div>

				</div>

				<!-- 面包屑：点击当前层级箭头弹出该层级的同级路由 -->
				<nav
					v-if="breadcrumbs.length && !isStorefrontProductDetailBreadcrumbRoute"
					aria-label="Breadcrumb"
					class="site-header-breadcrumb-row"
				>
					<ol class="site-header-breadcrumb-list flex items-center gap-1.5 text-sm tz-text-secondary leading-tight transition-colors">
						<li
							v-for="(crumb, index) in breadcrumbs"
							:key="crumb.id"
							class="site-header-breadcrumb-item relative flex items-center gap-1"
							:data-breadcrumb-subnav="crumb.subNavigation ? crumb.id : undefined"
						>
							<template v-if="crumb.subNavigation">
								<button
									type="button"
									class="breadcrumb-subnav-trigger"
									:class="{ 'breadcrumb-subnav-trigger--open': activeBreadcrumbSubNavId === crumb.id }"
									:aria-expanded="activeBreadcrumbSubNavId === crumb.id"
									:aria-label="crumb.subNavigation.ariaLabel"
									@click.stop="toggleBreadcrumbSubNav(crumb.id, $event)"
								>
									<span>{{ crumb.label }}</span>
									<Icon name="lucide:chevron-down" class="breadcrumb-subnav-trigger__icon" />
									<span
										v-if="crumb.id === lastExpandableBreadcrumbId"
										class="breadcrumb-subnav-pulse-dot"
										aria-hidden="true"
									></span>
								</button>

								<div
									v-if="activeBreadcrumbSubNavId === crumb.id"
									class="breadcrumb-subnav-menu"
									:style="breadcrumbSubNavMenuStyle"
									role="menu"
									:aria-label="crumb.subNavigation.ariaLabel"
									@click.stop
								>
									<a
										v-for="tab in crumb.subNavigation.tabs"
										:key="tab.id"
										class="breadcrumb-subnav-link"
										:class="{ 'breadcrumb-subnav-link--active': tab.active }"
										:href="tab.to"
										role="menuitem"
										:aria-current="tab.active ? 'page' : undefined"
										@click.prevent="navigateBreadcrumbSubNav(tab.to)"
									>
										{{ tab.label }}
									</a>
								</div>
							</template>
							<NuxtLink
								v-else-if="crumb.id === 'home'"
								:to="crumb.to || localePath('/')"
								class="tz-text-secondary transition-colors inline-flex items-center justify-center"
								:aria-label="crumb.label"
								:title="crumb.label"
							>
								<Icon name="lucide:house" class="h-4 w-4 text-[var(--tz-site-accent)]" aria-hidden="true" />
							</NuxtLink>
							<span v-else class="tz-text-secondary font-medium">
								{{ crumb.label }}
							</span>
							<span v-if="index < breadcrumbs.length - 1" class="site-header-breadcrumb-separator tz-text-muted">/</span>
						</li>
					</ol>
				</nav>
			</div>

				<!-- 移动端和平板：品牌工具栏、主导航、面包屑三行独立布局 -->
			<div v-else class="flex flex-col gap-0">
				<div class="site-header-mobile-surface -mx-4 -mt-2 flex flex-col px-4 pt-2 pb-0">

				<!-- 第一行：左侧用户中心，居中 Logo，右侧搜索与语言；Tools 由移动端底栏提供。 -->
				<div ref="mobileTopbarRef" class="site-header-mobile-topbar grid grid-cols-3 items-center px-1">
					<div class="site-header-mobile-account-slot flex items-center justify-start">
						<button
							type="button"
							class="site-header-action-button site-header-mobile-account-trigger tz-text-secondary transition-colors"
							:aria-label="mobileUserCenterLabel"
							:title="mobileUserCenterLabel"
							@click.prevent.stop="openAccountSidebarFromMobileHeader"
						>
							<Icon name="lucide:user-round-check" class="site-header-mobile-account-trigger__icon" aria-hidden="true" />
						</button>
					</div>

					<div class="site-header-mobile-brand-slot flex min-w-0 items-center justify-center">
						<NuxtLink v-if="hasSiteLogo" :to="localePath('/')" class="site-header-brand site-header-brand--mobile site-header-brand--image" :aria-label="brandHomeLabel">
							<StorefrontImage
								v-if="hasSiteLogo"
								:src="siteLogo"
								alt=""
								width="48"
								height="48"
								class="site-header-brand__image"
								preset="logo"
								sizes="48px"
								densities="1x 2x"
								loading="eager"
								decoding="async"
								@error="handleSiteLogoError"
							/>
						</NuxtLink>
					</div>

					<!-- 工具图标固定在右侧三分之一区域内右对齐。 -->
					<div class="site-header-actions site-header-actions--mobile">
						<!-- Search (Icon) -->
						<div class="site-header-action-cell site-header-action-cell--search">
							<button
								ref="mobileContentNavigationTriggerRef"
								type="button"
								class="site-header-action-button site-header-search-trigger site-header-search-trigger--mobile"
								@click.stop="toggleContentNavigationTransition"
								:aria-label="contentNavigationTriggerLabel"
								:aria-expanded="contentNavigationTransitionOpen"
							>
								<Icon name="lucide:search" class="site-header-search-trigger__icon" />
							</button>
						</div>

						<!-- Language Switcher (Text + Icon) -->
						<div class="site-header-action-cell site-header-language-wrapper relative" data-lang-wrapper>
							<button
								ref="mobileLanguageTriggerRef"
								class="site-header-action-button site-header-language-trigger tz-text-secondary transition-colors"
								@click.stop="toggleDropdown"
								@keydown="onButtonKeydown"
								:id="buttonId"
								:aria-controls="dropdownId"
								aria-haspopup="dialog"
								:aria-expanded="isOpen"
								:aria-label="languagePickerTriggerLabel"
							>
								<span v-if="currentLocaleFlagSrc" class="inline-flex h-5 w-5 items-center justify-center" aria-hidden="true">
										<img :src="currentLocaleFlagSrc" alt="" width="20" height="20" class="block h-5 w-5" />
								</span>
								<Icon v-else name="lucide:languages" class="h-5 w-5" aria-hidden="true" />
								<span class="site-header-language-label--mobile text-[14px] font-bold uppercase leading-none">{{ currentLocaleLabel }}</span>
							</button>
						</div>

					</div>
				</div>

				</div>

				<!-- 第二行：分类胶囊随本地化文案加宽，支持横向滚动。 -->
				<div class="site-header-mobile-nav-row -mx-4 px-0">
					<nav class="site-header-mobile-nav" :aria-label="t('header.mobilePrimaryNavigation.ariaLabel')">
						<button
							type="button"
							class="site-header-mobile-nav__arrow site-header-mobile-nav__arrow--previous"
							:disabled="!mobilePrimaryNavigationCanScrollPrevious"
							:aria-label="t('header.mobilePrimaryNavigation.previousCategories')"
							@click.stop="scrollMobilePrimaryNavigation('previous')"
						>
							<Icon name="lucide:chevron-left" aria-hidden="true" />
						</button>

						<div
							ref="mobileSecondaryNavScrollRef"
							class="site-header-mobile-nav__scroll"
							@scroll.passive="updateMobilePrimaryNavigationScrollState"
						>
							<div ref="mobileSecondaryNavListRef" class="site-header-mobile-nav__list">
								<button
								v-for="section in mobileNavigationSections"
									:key="section.id"
									type="button"
									class="site-header-mobile-nav__button"
									:class="{ 'site-header-mobile-nav__button--active': currentMegaNavId === section.id }"
									:aria-controls="megaPanelId"
									:aria-expanded="activeMegaNavId === section.id"
									aria-haspopup="dialog"
									@pointerenter="warmPrimaryNavigationSectionOnIntent(section.id)"
									@focus="warmPrimaryNavigationSectionOnIntent(section.id)"
									@click.stop="toggleMegaNav(section.id)"
								>
									<span>{{ t(`header.mobilePrimaryNavigation.sections.${section.id}`) }}</span>
									<Icon
										name="lucide:chevron-down"
										aria-hidden="true"
										:class="{ 'rotate-180 text-[#6ee7b7]': activeMegaNavId === section.id }"
									/>
								</button>
							</div>
						</div>

						<button
							type="button"
							class="site-header-mobile-nav__arrow site-header-mobile-nav__arrow--next"
							:disabled="!mobilePrimaryNavigationCanScrollNext"
							:aria-label="t('header.mobilePrimaryNavigation.nextCategories')"
							@click.stop="scrollMobilePrimaryNavigation('next')"
						>
							<Icon name="lucide:chevron-right" aria-hidden="true" />
						</button>
					</nav>
				</div>

				<!-- 第三行：面包屑 -->
				<nav
					v-if="breadcrumbs.length && !isStorefrontProductDetailBreadcrumbRoute"
					aria-label="Breadcrumb"
					class="site-header-breadcrumb-row site-header-breadcrumb-row--mobile"
				>
					<ol class="site-header-breadcrumb-list flex items-center gap-1.5 text-sm tz-text-secondary leading-tight">
						<li
							v-for="(crumb, index) in breadcrumbs"
							:key="crumb.id"
							class="site-header-breadcrumb-item relative flex items-center gap-1"
							:data-breadcrumb-subnav="crumb.subNavigation ? crumb.id : undefined"
						>
							<template v-if="crumb.subNavigation">
								<button
									type="button"
									class="breadcrumb-subnav-trigger breadcrumb-subnav-trigger--mobile"
									:class="{ 'breadcrumb-subnav-trigger--open': activeBreadcrumbSubNavId === crumb.id }"
									:aria-expanded="activeBreadcrumbSubNavId === crumb.id"
									:aria-label="crumb.subNavigation.ariaLabel"
									@click.stop="toggleBreadcrumbSubNav(crumb.id, $event)"
								>
									<span>{{ crumb.label }}</span>
									<Icon name="lucide:chevron-down" class="breadcrumb-subnav-trigger__icon" />
									<span
										v-if="crumb.id === lastExpandableBreadcrumbId"
										class="breadcrumb-subnav-pulse-dot"
										aria-hidden="true"
									></span>
								</button>

								<div
									v-if="activeBreadcrumbSubNavId === crumb.id"
									class="breadcrumb-subnav-menu breadcrumb-subnav-menu--mobile"
									:style="breadcrumbSubNavMenuStyle"
									role="menu"
									:aria-label="crumb.subNavigation.ariaLabel"
									@click.stop
								>
									<a
										v-for="tab in crumb.subNavigation.tabs"
										:key="tab.id"
										class="breadcrumb-subnav-link"
										:class="{ 'breadcrumb-subnav-link--active': tab.active }"
										:href="tab.to"
										role="menuitem"
										:aria-current="tab.active ? 'page' : undefined"
										@click.prevent="navigateBreadcrumbSubNav(tab.to)"
									>
										{{ tab.label }}
									</a>
								</div>
							</template>
							<NuxtLink
								v-else-if="crumb.id === 'home'"
								:to="crumb.to || localePath('/')"
								class="tz-text-secondary transition-colors inline-flex items-center justify-center"
								:aria-label="crumb.label"
								:title="crumb.label"
							>
								<Icon name="lucide:house" class="h-4 w-4 text-[var(--tz-site-accent)]" aria-hidden="true" />
							</NuxtLink>
							<span v-else class="tz-text-secondary font-medium truncate max-w-[120px]">
								{{ crumb.label }}
							</span>
							<span v-if="index < breadcrumbs.length - 1" class="site-header-breadcrumb-separator tz-text-muted">/</span>
						</li>
					</ol>
				</nav>

			</div>
		</div>

		<teleport to="body" :disabled="!isMobileViewport">
			<HeaderMegaMenu
				v-if="activeMegaNavSection"
				:section="activeMegaNavSection"
				:panel-id="megaPanelId"
				@close="closeMegaNav"
				@navigate="handleMegaNavNavigate"
			/>
		</teleport>

		<!-- One shared language picker serves both header layouts. -->
		<teleport to="body">
			<div
				v-if="isOpen"
				class="language-dropdown-layer"
				:style="isDesktopLanguageLayout ? languageDropdownStyle : undefined"
			>
					<section
						ref="languageDropdownSurfaceRef"
						class="language-dropdown-surface tz-mobile-dialog-surface"
						role="dialog"
						:aria-modal="isDesktopLanguageLayout ? undefined : 'true'"
						:id="dropdownId"
						:aria-label="languagePickerTitle"
						:aria-labelledby="languagePickerTitleId"
						@click.stop
					>
						<header class="language-dropdown-header">
							<h2
								:id="languagePickerTitleId"
								class="language-dropdown-header__title"
							>
								{{ languagePickerTitle }}
							</h2>
							<button
								type="button"
								class="language-dropdown-header__close tz-global-close-btn"
								:aria-label="languagePickerCloseLabel"
								@click.stop="closeLanguage('user')"
							>
								<Icon name="lucide:x" aria-hidden="true" />
							</button>
						</header>

						<div
							class="language-dropdown-options"
							role="listbox"
							:id="languagePickerOptionsId"
							:aria-labelledby="languagePickerTitleId"
							:aria-label="languagePickerOptionsLabel"
							tabindex="0"
							@keydown="onListKeydown"
						>
							<button
								v-for="(locale, index) in availableLocales"
								:key="locale.code"
								class="w-full py-2.5 px-3 bg-transparent border-none tz-text-primary text-sm text-center cursor-pointer transition-all duration-200 inline-flex items-center justify-center gap-2 hover:tz-surface-subtle"
								:class="{ 'tz-surface-subtle font-medium': locale.code === currentLocale.code }"
								role="option"
								:aria-selected="locale.code === currentLocale.code"
								:tabindex="-1"
								:ref="setOptionRefAt(index)"
								@click="switchLanguage(locale.code)"
							>
								<span class="w-[1.2em] inline-block" aria-hidden="true">
									<img :src="flagSrc(locale)" alt="" width="20" height="20" class="w-[1.2em] h-[1.2em] block" />
								</span>
								<span :lang="locale.iso || locale.code.replace('_', '-')">{{ locale.name }}</span>
							</button>
						</div>
					</section>
				</div>
		</teleport>

		<GlobalContentNavigationTransitionOverlay
			:open="contentNavigationTransitionOpen"
			:desktop-anchor="desktopContentNavigationTriggerRef"
			:mobile-anchor="mobileContentNavigationTriggerRef"
			@close="closeContentNavigationTransition"
			@select="handleContentNavigationOption"
		/>
		<LazyHeaderProductQuickSearchDialog
			v-if="globalProductQuickSearchMounted"
			:open="globalProductQuickSearchOpen"
			@close="closeHeaderProductQuickSearchDialog"
			@submit="handleHeaderProductQuickSearchSubmit"
		/>
		<LazyFaqGlobalAllFaqsSearchOverlay
			v-if="globalFaqSearchMounted"
			:open="globalFaqSearchOpen"
			@close="closeGlobalFaqSearch"
		/>

		<!-- LeverAndPoint 弹窗 -->
		<teleport to="body">
			<transition
				enter-active-class="transition-opacity duration-300 ease-out"
				leave-active-class="transition-opacity duration-200 ease-in"
				enter-from-class="opacity-0"
				leave-to-class="opacity-0"
			>
				<div
					v-if="shareOpen"
					class="fixed inset-0 z-[9999] flex items-center justify-center p-0 md:p-4 pointer-events-none tz-mobile-safe-modal-mask tz-mobile-dialog-mask"
				>
					<!-- 不透明背景遮罩 -->
					<div
						class="absolute inset-0 bg-slate-900/20 backdrop-blur-sm pointer-events-auto"
						@click="closeShare"
					></div>
					<!-- 弹窗内容：自下而上的 slide-up 动画，与其它弹窗保持一致 -->
					<Transition name="slide-up" appear>
						<div
							class="relative w-full max-w-[1400px] h-[90vh] md:h-[700px] max-h-[85vh] flex pointer-events-auto leverandpoint-modal-shell tz-mobile-dialog-surface"
							aria-modal="true"
							role="dialog"
							aria-label="Membership"
						>
							<LazyLeverAndPoint
								v-if="shareOpen"
								@close="closeShare"
							/>
						</div>
					</Transition>
				</div>
			</transition>
		</teleport>
	</div>
</template>

<script setup lang="ts">
import { ref, computed, onBeforeUnmount, onServerPrefetch, nextTick, unref, watch, type ComponentPublicInstance } from 'vue'
import { useThrottleFn } from '@vueuse/core'
import { useI18n, useLocalePath, useRequestHeaders, useRoute, useRouter, useState } from '#imports'
import { useSiteSettings } from '~/composables/usePublicSettings'
import { useOverlayBackStack, type OverlayCloseReason } from '~/composables/useOverlayBackStack'
import { useSidePanelState } from '~/composables/useSidePanelState'
import { usePagesSearchOverlayState } from '~/composables/usePagesSearchOverlayState'
import { useShopSearchNavigation } from '~/composables/useShopSearchNavigation'
import { usePrimaryMegaNavState } from '~/composables/usePrimaryMegaNavState'
import GlobalContentNavigationTransitionOverlay from '~/components/GlobalContentNavigationTransitionOverlay.vue'
import HeaderMegaMenu from '~/components/HeaderMegaMenu.vue'
import { preloadHeaderPrimaryNavigationShopComponents } from '~/utils/headerPrimaryNavigationShopComponentPreloading'
import { scheduleStorefrontPrimaryNavigationResourceWarmup } from '~/utils/scheduleStorefrontPrimaryNavigationResourceWarmup'
import { warmStorefrontPrimaryNavigationMessagesWithBoundedNamespaceWait } from '~/utils/warmStorefrontPrimaryNavigationMessagesWithBoundedNamespaceWait'
import {
  findPrimaryMegaNavSectionByPath,
  normalizePrimaryMegaNavPath,
  primaryMegaNavSections,
  type PrimaryMegaNavCard,
  type PrimaryMegaNavId,
  type PrimaryMegaNavSection,
} from '~/utils/primaryMegaNav'
import {
  groupBreadcrumbRoutePathsAtLevel,
  normalizeBreadcrumbRouteSegments,
  resolveBreadcrumbSubNavigationOwner,
  resolveBreadcrumbSiblingTarget,
} from '~/utils/breadcrumbRouteNavigation'
import {
  getPageSubNavigationBreadcrumbMatch,
  getPageSubNavigationForPath,
  pageSubNavigationChildPath,
  pageSubNavigationEntries,
  type PageSubNavigationEntry,
  type PageSubNavigationTab,
} from '~/utils/pageSubNavigation'
import { pageMessageNamespaces, usePageMessages } from '~/composables/usePageMessages'
import { isStorefrontMobileUserAgent } from '~/utils/storefrontLoadingPolicy'
import localeManifest from '~/i18n/locales.manifest'
import {
  SITE_HEADER_TOGGLE_MEGA_NAV_EVENT,
  SITE_HEADER_WARM_MEGA_NAV_EVENT,
  isPrimaryMegaNavSectionId,
  type SiteHeaderMegaNavigationEventDetail,
} from '~/utils/siteHeaderMegaNavigationEvents'

// Header brand logo is controlled only by the public site settings API.
const { siteSettings } = useSiteSettings()
const siteLogo = computed(() => (siteSettings.value.siteLogo || '').toString().trim())
const siteLogoFailed = ref(false)
const hasSiteLogo = computed(() => Boolean(siteLogo.value && !siteLogoFailed.value))
const brandHomeLabel = computed(() => 'Home')

const handleSiteLogoError = () => {
	siteLogoFailed.value = true
}

watch(siteLogo, () => {
	siteLogoFailed.value = false
})

const headerRootRef = ref<HTMLElement | null>(null)
const mobileTopbarRef = ref<HTMLElement | null>(null)
const mobileSecondaryNavScrollRef = ref<HTMLElement | null>(null)
const mobileSecondaryNavListRef = ref<HTMLElement | null>(null)
const desktopContentNavigationTriggerRef = ref<HTMLElement | null>(null)
const mobileContentNavigationTriggerRef = ref<HTMLElement | null>(null)
const desktopLanguageTriggerRef = ref<HTMLElement | null>(null)
const mobileLanguageTriggerRef = ref<HTMLElement | null>(null)
const languageDropdownSurfaceRef = ref<HTMLElement | null>(null)
// Keep the SSR layout branch stable after hydration so the header DOM does not
// swap once the client knows the real viewport width.
const isMobileViewport = useState(
  'site-header-is-mobile-viewport',
  () => isStorefrontMobileUserAgent(useRequestHeaders(['user-agent'])['user-agent']),
)
// Preserve a mobile device layout while keeping desktop browser windows
// responsive when they are resized below the header breakpoint.
const isMobileDevice = isMobileViewport.value
const isDesktopLanguageLayout = computed(() => !isMobileViewport.value)
const isCompactViewport = ref(isMobileViewport.value)
let headerResizeObserver: ResizeObserver | null = null
let headerMetricsFrame: number | null = null
const appliedHeaderMetrics = new Map<string, string>()
let cancelPrimaryNavigationResourceWarmup: (() => void) | null = null
let primaryNavigationBackgroundWarmupStarted = false
let primaryNavigationBackgroundWarmupGeneration = 0
let primaryNavigationResourcesDisposed = false
let headerClientNavigationInitialized = false

const megaPanelId = 'header-primary-mega-menu'
const { activePrimaryMegaNavSectionId: activeMegaNavId } = usePrimaryMegaNavState()
const { submit: submitProductSearchToResultsPage } = useShopSearchNavigation()
const { openLeft: openAccountSidebar } = useSidePanelState()
const mobileNavigationSections = primaryMegaNavSections.filter(section => section.id !== 'tools')
const mobilePrimaryNavigationCanScrollPrevious = ref(false)
const mobilePrimaryNavigationCanScrollNext = ref(true)
const mobilePrimaryNavigationScrollTolerance = 1
const activeBreadcrumbSubNavId = ref<string | null>(null)
const breadcrumbSubNavMobileTop = ref('8.5rem')
const contentNavigationTransitionOpen = ref(false)
const globalProductQuickSearchMounted = ref(false)
const globalProductQuickSearchOpen = ref(false)
const globalFaqSearchMounted = ref(false)
const globalFaqSearchOpen = ref(false)
const { openPagesSearch } = usePagesSearchOverlayState()
const overlayBackStack = useOverlayBackStack()
const breadcrumbSubNavMenuStyle = computed(() => ({
  '--breadcrumb-subnav-mobile-top': breadcrumbSubNavMobileTop.value,
}))

const closeMegaNavState = () => {
  activeMegaNavId.value = null
}

const closeMegaNav = () => {
  void overlayBackStack.close('header-mega-nav')
  closeMegaNavState()
}

const handleMegaNavNavigate = () => {
  // Clear the menu history state without navigating back before NuxtLink pushes its target.
  void overlayBackStack.close('header-mega-nav', 'navigate')
}

const activeMegaNavSection = computed<PrimaryMegaNavSection | null>(() => {
  if (!activeMegaNavId.value) return null
  return primaryMegaNavSections.find(section => section.id === activeMegaNavId.value) || null
})

const mobileUserCenterLabel = computed(() => t('dockMenu.userCenter', 'User center') as string)

const openAccountSidebarFromMobileHeader = () => {
  openAccountSidebar()
}

const openMegaNav = (id: PrimaryMegaNavId) => {
  scheduleHeaderOffsetUpdate()
  activeMegaNavId.value = id
  warmPrimaryNavigationSectionOnIntent(id)
  isOpen.value = false
  nextTick(scheduleHeaderOffsetUpdate)
  overlayBackStack.open('header-mega-nav', closeMegaNavState)
}

const toggleMegaNav = (id: PrimaryMegaNavId) => {
  if (activeMegaNavId.value === id) {
    closeMegaNav()
    return
  }

  openMegaNav(id)
}

const updateMobilePrimaryNavigationScrollState = () => {
  const scrollElement = mobileSecondaryNavScrollRef.value
  const navigationList = mobileSecondaryNavListRef.value
  if (!scrollElement || !navigationList) return

  const viewportBounds = scrollElement.getBoundingClientRect()
  const listBounds = navigationList.getBoundingClientRect()
  const canScrollLeft = listBounds.left < viewportBounds.left - mobilePrimaryNavigationScrollTolerance
  const canScrollRight = listBounds.right > viewportBounds.right + mobilePrimaryNavigationScrollTolerance
  const isRightToLeft = mobilePrimaryNavigationInlineDirection.value < 0
  mobilePrimaryNavigationCanScrollPrevious.value = isRightToLeft ? canScrollRight : canScrollLeft
  mobilePrimaryNavigationCanScrollNext.value = isRightToLeft ? canScrollLeft : canScrollRight
}

const scrollMobilePrimaryNavigation = (direction: 'previous' | 'next') => {
  const scrollElement = mobileSecondaryNavScrollRef.value
  const navigationList = mobileSecondaryNavListRef.value
  if (!scrollElement || !navigationList) return

  const scrollDirection = (direction === 'next' ? 1 : -1) * mobilePrimaryNavigationInlineDirection.value
  const scrollsRight = scrollDirection > 0
  const viewportBounds = scrollElement.getBoundingClientRect()
  const categoryButtons = Array.from(navigationList.children)
  if (direction === 'previous') categoryButtons.reverse()

  const clippedCategoryBounds = categoryButtons
    .map(button => button.getBoundingClientRect())
    .find(bounds => scrollsRight
      ? bounds.right > viewportBounds.right + mobilePrimaryNavigationScrollTolerance
      : bounds.left < viewportBounds.left - mobilePrimaryNavigationScrollTolerance)
  if (!clippedCategoryBounds) return

  // Align the first clipped category so the scroll step never skips over it.
  const categoryAlignmentOffset = scrollsRight
    ? clippedCategoryBounds.left - viewportBounds.left
    : clippedCategoryBounds.right - viewportBounds.right
  const scrollOffset = categoryAlignmentOffset * scrollDirection > mobilePrimaryNavigationScrollTolerance
    ? categoryAlignmentOffset
    : scrollDirection * viewportBounds.width * 0.75

  scrollElement.scrollBy({
    left: scrollOffset,
    behavior: 'smooth',
  })
}

const getSiteHeaderMegaNavigationSectionIdFromEvent = (event: Event): PrimaryMegaNavId | null => {
  const detail = (event as CustomEvent<SiteHeaderMegaNavigationEventDetail>).detail
  return isPrimaryMegaNavSectionId(detail?.sectionId) ? detail.sectionId : null
}

const handleExternalSiteHeaderMegaNavigationWarmEvent = (event: Event) => {
  const sectionId = getSiteHeaderMegaNavigationSectionIdFromEvent(event)
  if (sectionId) warmPrimaryNavigationSectionOnIntent(sectionId)
}

const handleExternalSiteHeaderMegaNavigationToggleEvent = (event: Event) => {
  const sectionId = getSiteHeaderMegaNavigationSectionIdFromEvent(event)
  if (sectionId) toggleMegaNav(sectionId)
}

const updateHeaderOffset = () => {
  if (typeof window === 'undefined') return

  const el = headerRootRef.value
  if (!el) return

  // Read all geometry before changing root styles, keeping this work to one frame.
  const rect = el.getBoundingClientRect()
  const offset = Math.max(0, Math.ceil(rect.bottom))
  const mobileTopbarElement = mobileTopbarRef.value || el.querySelector<HTMLElement>('.site-header-mobile-topbar')
  const mobileTopbarRect = mobileTopbarElement?.getBoundingClientRect()
  const mobileLanguageTop = Math.max(0, Math.ceil(mobileTopbarRect?.bottom ?? rect.bottom))

  isCompactViewport.value = window.innerWidth < 1280

  const metrics = [
    // Overlay geometry may be measured after mount; document-flow spacers must not use it.
    ['--site-header-overlay-offset', `${offset}px`],
    ['--site-header-mobile-topbar-bottom', `${mobileLanguageTop}px`],
  ] as const

  for (const [name, value] of metrics) {
    if (appliedHeaderMetrics.get(name) === value) continue
    document.documentElement.style.setProperty(name, value)
    appliedHeaderMetrics.set(name, value)
  }
}

const scheduleHeaderOffsetUpdate = () => {
  if (typeof window === 'undefined' || headerMetricsFrame !== null) return

  headerMetricsFrame = window.requestAnimationFrame(() => {
    headerMetricsFrame = null
    updateHeaderOffset()
  })
}

const throttledUpdateHeaderOffset = useThrottleFn(scheduleHeaderOffsetUpdate, 150)

// Share button (Membership panel)
const shareOpen = ref(false)

const closeShareState = () => {
  shareOpen.value = false
}

const closeShare = () => {
  void overlayBackStack.close('header-share')
  closeShareState()
}

const toggleShare = () => {
	isOpen.value = false
  if (shareOpen.value) {
    closeShare()
    return
  }

  shareOpen.value = true
  overlayBackStack.open('header-share', closeShareState)
}

type ContentNavigationOptionId = 'products' | 'faq' | 'pages' | 'blog'

const closeContentNavigationTransitionState = () => {
	contentNavigationTransitionOpen.value = false
}

const closeContentNavigationTransition = (
	reason: 'user' | 'navigate' | 'replace' = 'user',
) => {
	void overlayBackStack.close('global-content-navigation-transition', reason)
	closeContentNavigationTransitionState()
}

const openContentNavigationTransition = () => {
	isOpen.value = false
	contentNavigationTransitionOpen.value = true
	overlayBackStack.open(
		'global-content-navigation-transition',
		closeContentNavigationTransitionState,
	)
}

const toggleContentNavigationTransition = () => {
	if (contentNavigationTransitionOpen.value) {
		closeContentNavigationTransition()
		return
	}

	openContentNavigationTransition()
}

const closeGlobalFaqSearchState = () => {
	globalFaqSearchOpen.value = false
}

const closeGlobalFaqSearch = (
	reason: 'user' | 'navigate' | 'replace' = 'user',
) => {
	void overlayBackStack.close('global-all-faqs-search', reason)
	closeGlobalFaqSearchState()
}

const openGlobalFaqSearch = () => {
	globalFaqSearchMounted.value = true
	globalFaqSearchOpen.value = true
	overlayBackStack.open(
		'global-all-faqs-search',
		closeGlobalFaqSearchState,
	)
}

const closeHeaderProductQuickSearchState = () => {
	globalProductQuickSearchOpen.value = false
}

const closeHeaderProductQuickSearchDialog = (
	reason: 'user' | 'navigate' | 'replace' = 'user',
) => {
	void overlayBackStack.close('header-product-quick-search', reason)
	closeHeaderProductQuickSearchState()
}

const openHeaderProductQuickSearchDialog = () => {
	globalProductQuickSearchMounted.value = true
	globalProductQuickSearchOpen.value = true
	overlayBackStack.open(
		'header-product-quick-search',
		closeHeaderProductQuickSearchState,
	)
}

const handleHeaderProductQuickSearchSubmit = async (query: string) => {
	closeHeaderProductQuickSearchDialog('navigate')
	await submitProductSearchToResultsPage({
		query,
		filters: {},
	})
}

// Language Switcher
const { locale, locales, setLocale, t, te } = useI18n() as any
const mobilePrimaryNavigationInlineDirection = computed(() => (
  localeManifest.find(entry => entry.code === locale.value)?.dir === 'rtl' ? -1 : 1
))
const localePath = useLocalePath()
const router = useRouter()
const route = useRoute()

const pageNavigationLabelKeys = Array.from(new Set(
  [
    ...pageSubNavigationEntries.flatMap(entry => entry.tabs).map(tab => tab.labelKey),
    ...primaryMegaNavSections.flatMap(section => section.cards).map(card => card.labelKey),
  ]
    .filter((labelKey): labelKey is string => Boolean(labelKey))
    .filter(labelKey => pageMessageNamespaces.includes(labelKey.split('.')[0] || '')),
))
const pageNavigationMessageNamespaces = Array.from(new Set(
  pageNavigationLabelKeys.map(labelKey => labelKey.split('.')[0] || ''),
))
const pageNavigationMessageHandles = new Map(
  pageNavigationMessageNamespaces.map(namespace => [namespace, usePageMessages(namespace)]),
)
const pageNavigationMessagesVersion = ref(0)
// Serialize only navigation labels here. Header hydration does not wait for
// async page dictionaries or duplicate them in its payload snapshot.
const serverRenderedPageNavigationLabels = useState<{ locale: string; labels: Record<string, string> }>(
  'site-header-server-rendered-page-navigation-labels', () => ({ locale: '', labels: {} }),
)

const contentNavigationTriggerLabel = computed(() => (
	t(
		'header.globalNavigationTransition.trigger',
		'Open content navigation',
	)
))
const contentNavigationTriggerBody = computed(() => (
	t(
		'header.globalNavigationTransition.triggerBody',
		'Choose Products, FAQ, Pages, or Blog.',
	)
))

const handleContentNavigationOption = (option: ContentNavigationOptionId) => {
	if (option === 'blog') {
		closeContentNavigationTransition('navigate')
		void router.push(localePath('/resources/blog'))
		return
	}

	if (option === 'faq') {
		closeContentNavigationTransition('navigate')
		openGlobalFaqSearch()
		return
	}

	if (option === 'pages') {
		closeContentNavigationTransition('navigate')
		openPagesSearch()
		return
	}

  if (option !== 'products') return

  closeContentNavigationTransition('navigate')
  openHeaderProductQuickSearchDialog()
}

const getLocaleCodes = () => {
  return (unref(locales) || [])
    .map((item: any) => (typeof item === 'string' ? item : item?.code))
    .filter(Boolean)
}

const allLocaleCodesForHeaderNavigation = computed(() => {
  return Array.from(new Set([
    ...localeManifest.map(entry => entry.code),
    ...getLocaleCodes(),
  ]))
})

const getAllLocaleCodes = () => allLocaleCodesForHeaderNavigation.value

const getPageNavigationMessageNamespacesForEntry = (
  entry: PageSubNavigationEntry | null,
) => {
  if (!entry) return []

  return Array.from(new Set(
    entry.tabs
      .map(tab => tab.labelKey?.split('.')[0] || '')
      .filter(namespace => pageNavigationMessageHandles.has(namespace)),
  ))
}

const normalizeNavPath = (path: string) => normalizePrimaryMegaNavPath(path, getAllLocaleCodes())

const getPageNavigationMessageNamespacesForSection = (
  sectionId: PrimaryMegaNavId,
) => {
  const section = primaryMegaNavSections.find(item => item.id === sectionId)
  if (!section) return []

  return Array.from(new Set(
    [
      ...section.cards.map(card => card.labelKey.split('.')[0] || '')
        .filter(namespace => pageNavigationMessageHandles.has(namespace)),
      ...pageSubNavigationEntries
        .filter(entry => section.routePrefixes.some(prefix => (
          normalizeNavPath(entry.path) === normalizeNavPath(prefix) ||
          normalizeNavPath(entry.path).startsWith(`${normalizeNavPath(prefix)}/`)
        )))
        .flatMap(entry => getPageNavigationMessageNamespacesForEntry(entry)),
    ],
  ))
}

const loadPageNavigationMessages = async (namespaces: string[]) => {
  const requestedLocale = String(unref(locale) || 'en')
  await Promise.all(
    namespaces.map(namespace => (
      pageNavigationMessageHandles.get(namespace)?.loadPageMessages(requestedLocale)
    )),
  )
  pageNavigationMessagesVersion.value += 1
}

function warmPrimaryNavigationSectionOnIntent(sectionId: PrimaryMegaNavId): void {
  // A failed translation must never prevent the synchronous menu shell/links.
  void loadPageNavigationMessages(getPageNavigationMessageNamespacesForSection(sectionId)).catch(() => {})
  if (sectionId === 'products') void preloadHeaderPrimaryNavigationShopComponents().catch(() => {})
}

async function warmPrimaryNavigationResourcesInBackground(): Promise<void> {
  primaryNavigationBackgroundWarmupStarted = true
  const warmupGeneration = ++primaryNavigationBackgroundWarmupGeneration
  // A stalled download must not hold every later menu's translations hostage.
  // A superseded locale generation cannot resume, even after A -> B -> A.
  void preloadHeaderPrimaryNavigationShopComponents().catch(() => {})
  await warmStorefrontPrimaryNavigationMessagesWithBoundedNamespaceWait(
    pageNavigationMessageNamespaces,
    namespace => loadPageNavigationMessages([namespace]),
    () => !primaryNavigationResourcesDisposed && warmupGeneration === primaryNavigationBackgroundWarmupGeneration,
  )
}

const loadCurrentPageNavigationMessages = async () => {
  const entry = getPageSubNavigationForPath(route.path || '/', getAllLocaleCodes())
  const section = findPrimaryMegaNavSectionByPath(route.path || '/', primaryMegaNavSections, getAllLocaleCodes())
  const cardMessageNamespaces = (section?.cards || [])
    .map(card => card.labelKey.split('.')[0] || '')
    .filter(namespace => pageNavigationMessageHandles.has(namespace))
  await loadPageNavigationMessages(Array.from(new Set([
    ...getPageNavigationMessageNamespacesForEntry(entry),
    ...cardMessageNamespaces,
  ])))
}

onServerPrefetch(async () => {
  await loadCurrentPageNavigationMessages().catch(() => {})
  serverRenderedPageNavigationLabels.value = {
    locale: String(unref(locale) || 'en'),
    labels: Object.fromEntries(pageNavigationLabelKeys.filter(labelKey => te(labelKey))
      .map(labelKey => [labelKey, t(labelKey) as string])),
  }
})

watch(
  [() => route.path, locale],
  () => {
    void loadCurrentPageNavigationMessages().catch(() => {})
  },
)

watch(locale, () => {
  nextTick(updateMobilePrimaryNavigationScrollState)
  if (primaryNavigationBackgroundWarmupStarted) void warmPrimaryNavigationResourcesInBackground()
})

const currentMegaNavId = computed<PrimaryMegaNavId | null>(() => {
  const section = findPrimaryMegaNavSectionByPath(route.path || '/', primaryMegaNavSections, getAllLocaleCodes())

  return section?.id || null
})

const alternateLinksOverride = useState<{ code: string; path: string }[] | null>(
  'alternateLinksOverride',
  () => null
)

interface BreadcrumbItem {
  id: string
  label: string
  to?: string
  subNavigation?: BreadcrumbSubNavigation
}

interface BreadcrumbSubNavigationItem {
  id: string
  label: string
  to: string
  active: boolean
}

interface BreadcrumbSubNavigation {
  ariaLabel: string
  tabs: BreadcrumbSubNavigationItem[]
}

const routePathFromTo = (to: string) => {
  return to.split('?')[0] || '/'
}

const translateNavigationLabelWhenAvailable = (key: string | undefined, fallback: string) => {
  if (!key) return fallback
  if (te(key)) return t(key) as string
  const snapshot = serverRenderedPageNavigationLabels.value
  return snapshot.locale === String(unref(locale) || 'en')
    ? snapshot.labels[key] || fallback
    : fallback
}

const cardDisplayLabel = (card: PrimaryMegaNavCard) => {
  return translateNavigationLabelWhenAvailable(card.labelKey, card.labelFallback)
}

const localizedNavTarget = (to: string) => {
  if (/^https?:\/\//i.test(to)) return to

  const queryIndex = to.indexOf('?')
  const path = queryIndex >= 0 ? to.slice(0, queryIndex) : to
  const query = queryIndex >= 0 ? to.slice(queryIndex) : ''

  return `${localePath(path || '/')}${query}`
}

const createBreadcrumbSubNavigation = (
  ariaLabel: string,
  tabs: Array<{ id: string; label: string; to: string; active?: boolean }>
): BreadcrumbSubNavigation | undefined => {
  if (tabs.length < 2) return undefined

  return {
    ariaLabel,
    tabs: tabs.map(tab => ({
      id: tab.id,
      label: tab.label,
      to: localizedNavTarget(tab.to),
      active: Boolean(tab.active),
    })),
  }
}

type BreadcrumbRouteRecord = ReturnType<typeof router.getRoutes>[number]
type BreadcrumbLabelDefinition = { labelKey?: string; fallback: string }

interface BreadcrumbRouteCandidate {
  path: string
  segments: string[]
  depth: number
  dynamicSegmentCount: number
  order: number
  routeRecord?: BreadcrumbRouteRecord
}

interface BreadcrumbRouteFamily {
  id: string
  label: string
  to: string
  rootPath: string
  depth: number
  order: number
}

interface BreadcrumbRouteLevelGroup {
  id: string
  segment: string
  path: string
  target: string
  depth: number
  order: number
}

const breadcrumbLabelDefinitions: Record<string, BreadcrumbLabelDefinition> = {
  '/resources': { labelKey: 'footer.menus.resources', fallback: 'Resources' },
  '/resources/blog': { labelKey: 'breadcrumbs.blog', fallback: 'Blog' },
  '/company': { labelKey: 'footer.menus.company', fallback: 'Company' },
  '/guides': { labelKey: 'breadcrumbs.guides', fallback: 'Guides' },
  '/tools': { labelKey: 'toolsNavigation.label', fallback: 'Tools' },
  '/resources/membershipandpoints': { labelKey: 'company.nav.membershipPoints', fallback: 'Membership & Points' },
  '/resources/picture-warehouse': { labelKey: 'company.nav.pictureWarehouse', fallback: 'Picture Warehouse' },
  '/policies': { labelKey: 'footer.menus.policies', fallback: 'Policies' },
  '/policies/cookie': { fallback: 'Cookie Policy' },
  '/policies/privacy': { fallback: 'Privacy Policy' },
  '/policies/refund-cancellation': { fallback: 'Refund & Cancellation Policy' },
  '/policies/terms': { fallback: 'Terms of Service' },
  '/shop': { labelKey: 'products.nav.shop', fallback: 'Shop' },
  '/tools/spoke-length-calculator': { labelKey: 'toolsNavigation.spokeLengthCalculatorLabel', fallback: 'Spoke length calculator' },
  '/tools/dynamic-tire-pressure-calculator': { labelKey: 'toolsNavigation.dynamicTirePressureCalculatorLabel', fallback: 'Dynamic tire pressure calculator' },
  '/support': { labelKey: 'footer.menus.support', fallback: 'Support' },
  '/technology': { labelKey: 'footer.menus.technology', fallback: 'Technology' },
}

const excludedBreadcrumbRootSegments = new Set(['checkout', 'faq'])
const excludedBreadcrumbExactPaths = new Set([
  '/policies',
  '/sitemap.xml',
])
const technicalBreadcrumbRootSegments = new Set([
  '__nuxt_error',
  '__sitemap__',
  '__site-config__',
  '_internal',
  '_nuxt',
])

const normalizedLocaleCodesForBreadcrumbNavigation = computed(() => (
  new Set(getAllLocaleCodes().map(code => String(code).toLowerCase()))
))

const isBreadcrumbLocaleSegment = (segment: string) => {
  return normalizedLocaleCodesForBreadcrumbNavigation.value.has(segment.toLowerCase())
}

const normalizeBreadcrumbPath = (path: string) => {
  const normalized = normalizeNavPath(path)
  const segments = normalized.split('/').filter(Boolean)

  while (segments[0] && isBreadcrumbLocaleSegment(segments[0])) {
    segments.shift()
  }

  return segments.length ? `/${segments.join('/')}` : '/'
}

const getBreadcrumbPathSegments = (path: string) => {
  return normalizeBreadcrumbPath(path).split('/').filter(Boolean)
}

const isDynamicBreadcrumbSegment = (segment: string) => {
  return (
    segment.startsWith(':') ||
    segment.startsWith('*') ||
    segment.includes('[') ||
    /^:.+\(.+\)$/.test(segment)
  )
}

const isLocaleBreadcrumbRoute = (path: string) => {
  const firstSegment = path.split('/').filter(Boolean)[0] || ''
  return firstSegment ? isBreadcrumbLocaleSegment(firstSegment) : false
}

const isBreadcrumbExcludedPath = (path: string) => {
  const normalizedPath = normalizeBreadcrumbPath(path)
  const segments = normalizedPath.split('/').filter(Boolean)
  const rootSegment = segments[0] || ''

  return (
    !rootSegment ||
    excludedBreadcrumbExactPaths.has(normalizedPath) ||
    excludedBreadcrumbRootSegments.has(rootSegment) ||
    technicalBreadcrumbRootSegments.has(rootSegment) ||
    rootSegment.startsWith('_') ||
    rootSegment.endsWith('.xml')
  )
}

const fallbackBreadcrumbRouteFamilyLabel = (segment: string) => {
  let decodedSegment = segment
  try {
    decodedSegment = decodeURIComponent(segment)
  } catch {}

  return decodedSegment
    .replace(/[_-]+/g, ' ')
    .split(' ')
    .filter(Boolean)
    .map(part => part.charAt(0).toUpperCase() + part.slice(1))
    .join(' ')
}

const resolveBreadcrumbLabelDefinition = (definition: BreadcrumbLabelDefinition) => {
  return translateNavigationLabelWhenAvailable(definition.labelKey, definition.fallback)
}

const getBreadcrumbMetaLabel = (meta: Record<string, unknown> | undefined) => {
  if (!meta) return ''

  const labelKey =
    meta.breadcrumbLabelKey ||
    meta.navLabelKey ||
    meta.footerLabelKey
  const labelFallback =
    meta.breadcrumbLabelFallback ||
    meta.navLabelFallback ||
    meta.footerLabelFallback

  if (typeof labelKey === 'string') {
    return translateNavigationLabelWhenAvailable(
      labelKey,
      typeof labelFallback === 'string' ? labelFallback.trim() : '',
    )
  }

  const rawLabel =
    meta.breadcrumb ||
    meta.breadcrumbLabel ||
    meta.navLabel ||
    meta.label ||
    meta.title

  if (typeof rawLabel === 'string') return rawLabel.trim()
  if (rawLabel && typeof rawLabel === 'object') {
    const labels = rawLabel as Record<string, unknown>
    const english = labels.en || labels['en-US'] || labels.default
    if (typeof english === 'string') return english.trim()
  }

  return ''
}

const allBreadcrumbRouteCandidatesForCurrentNavigation = computed<BreadcrumbRouteCandidate[]>(() => {
  // Reuse the normalized catalog throughout a breadcrumb render. Refresh on
  // navigation so routes added before a transition are included as well.
  route.path
  const candidates: BreadcrumbRouteCandidate[] = []
  const seen = new Set<string>()
  const routeRecords = router.getRoutes()

  routeRecords.forEach((routeRecord, order) => {
    const rawPath = routeRecord.path || '/'
    const path = normalizeBreadcrumbPath(rawPath)
    const segments = path.split('/').filter(Boolean)
    const dynamic = segments.some(segment => isDynamicBreadcrumbSegment(segment))

    if (
      isLocaleBreadcrumbRoute(rawPath) ||
      !routeRecord.name ||
      routeRecord.redirect ||
      isBreadcrumbExcludedPath(path)
    ) {
      return
    }

    const key = `${path}:${dynamic ? 'dynamic' : 'static'}`
    if (seen.has(key)) return
    seen.add(key)

    candidates.push({
      path,
      segments,
      depth: segments.length,
      dynamicSegmentCount: segments.filter(segment => isDynamicBreadcrumbSegment(segment)).length,
      order,
      routeRecord,
    })
  })

  // Nuxt registers virtual page tabs through constrained dynamic routes.
  // Add their concrete destinations to the same path tree so every breadcrumb
  // depth can discover real siblings instead of depending on a special menu.
  pageSubNavigationEntries.forEach((entry, entryIndex) => {
    entry.tabs.forEach((tab, tabIndex) => {
      const rawPath = tab.to || pageSubNavigationChildPath(entry.path, tab.id)
      const path = normalizeBreadcrumbPath(rawPath)
      const segments = normalizeBreadcrumbRouteSegments(path, getAllLocaleCodes())
      const key = `${path}:static`

      if (seen.has(key) || isBreadcrumbExcludedPath(path)) return
      seen.add(key)
      candidates.push({
        path,
        segments,
        depth: segments.length,
        dynamicSegmentCount: 0,
        order: routeRecords.length + entryIndex * 1000 + tabIndex,
      })
    })
  })

  return candidates
})

const staticBreadcrumbRouteCandidatesForCurrentNavigation = computed(() => (
  allBreadcrumbRouteCandidatesForCurrentNavigation.value.filter(candidate => candidate.dynamicSegmentCount === 0)
))

const getBreadcrumbRouteCandidates = (includeDynamic = false): BreadcrumbRouteCandidate[] => (
  includeDynamic
    ? allBreadcrumbRouteCandidatesForCurrentNavigation.value
    : staticBreadcrumbRouteCandidatesForCurrentNavigation.value
)

const staticBreadcrumbRouteCandidates = () => getBreadcrumbRouteCandidates(false)

const getPrimaryMegaNavCardPath = (card: PrimaryMegaNavCard) => {
  return normalizeBreadcrumbPath(routePathFromTo(card.to))
}

const primaryMegaNavCardsInDisplayOrder = () => {
  return primaryMegaNavSections.flatMap(section => section.cards)
}

const primaryRootSortOrder = () => {
  const order = new Map<string, number>()
  let index = 0

  for (const card of primaryMegaNavCardsInDisplayOrder()) {
    const rootSegment = getBreadcrumbPathSegments(card.to)[0] || ''
    if (rootSegment && !order.has(rootSegment)) order.set(rootSegment, index++)
  }

  for (const section of primaryMegaNavSections) {
    for (const prefix of section.routePrefixes) {
      const rootSegment = getBreadcrumbPathSegments(prefix)[0] || ''
      if (rootSegment && !order.has(rootSegment)) order.set(rootSegment, index++)
    }
  }

  return order
}

const getPrimaryCardOrderForPath = (path: string) => {
  const normalizedPath = normalizeBreadcrumbPath(path)
  const index = primaryMegaNavCardsInDisplayOrder()
    .findIndex(card => getPrimaryMegaNavCardPath(card) === normalizedPath)

  return index >= 0 ? index : Number.MAX_SAFE_INTEGER
}

const getPrimaryMegaNavCardForPath = (path: string) => {
  const normalizedPath = normalizeBreadcrumbPath(path)

  return primaryMegaNavCardsInDisplayOrder()
    .find(card => getPrimaryMegaNavCardPath(card) === normalizedPath) || null
}

const routePatternMatchesBreadcrumbPath = (patternPath: string, targetPath: string) => {
  const patternSegments = getBreadcrumbPathSegments(patternPath)
  const targetSegments = getBreadcrumbPathSegments(targetPath)

  if (patternSegments.length !== targetSegments.length) return false

  return patternSegments.every((segment, index) => (
    isDynamicBreadcrumbSegment(segment) || segment === targetSegments[index]
  ))
}

const findBreadcrumbRouteCandidateForPath = (
  path: string,
  includeDynamic = true
) => {
  const normalizedPath = normalizeBreadcrumbPath(path)

  return getBreadcrumbRouteCandidates(includeDynamic)
    .filter(candidate => routePatternMatchesBreadcrumbPath(candidate.path, normalizedPath))
    .sort((left, right) => {
      if (left.path === normalizedPath && right.path !== normalizedPath) return -1
      if (right.path === normalizedPath && left.path !== normalizedPath) return 1
      if (left.dynamicSegmentCount !== right.dynamicSegmentCount) {
        return left.dynamicSegmentCount - right.dynamicSegmentCount
      }
      if (left.depth !== right.depth) return right.depth - left.depth
      return left.order - right.order
    })[0] || null
}

const getStaticBreadcrumbRouteCandidateForPath = (path: string) => {
  const normalizedPath = normalizeBreadcrumbPath(path)
  return staticBreadcrumbRouteCandidates().find(candidate => candidate.path === normalizedPath) || null
}

const getBreadcrumbKnownLabel = (path: string) => {
  const definition = breadcrumbLabelDefinitions[normalizeBreadcrumbPath(path)]
  return definition ? resolveBreadcrumbLabelDefinition(definition) : ''
}

const getBreadcrumbRouteFamilyLabel = (segment: string) => {
  const path = `/${segment}`
  const routeCandidate = getStaticBreadcrumbRouteCandidateForPath(path)
  const routeMetaLabel = getBreadcrumbMetaLabel(
    routeCandidate?.routeRecord?.meta as Record<string, unknown> | undefined
  )

  return (
    getBreadcrumbKnownLabel(path) ||
    routeMetaLabel ||
    fallbackBreadcrumbRouteFamilyLabel(segment)
  )
}

const getBreadcrumbRouteLabel = (path: string, segment: string) => {
  const normalizedPath = normalizeBreadcrumbPath(path)
  const matchingPageTab = getBreadcrumbPageSubNavigationTab(normalizedPath)
  if (matchingPageTab) return pageSubNavigationTabLabel(matchingPageTab.tab)

  const matchingCard = getPrimaryMegaNavCardForPath(normalizedPath)
  if (matchingCard) return cardDisplayLabel(matchingCard)

  const routeCandidate = findBreadcrumbRouteCandidateForPath(normalizedPath)
  const routeMetaLabel = getBreadcrumbMetaLabel(routeCandidate?.routeRecord?.meta as Record<string, unknown> | undefined)
  if (routeMetaLabel) return routeMetaLabel

  if (normalizeBreadcrumbPath(route.path || '/') === normalizedPath) {
    const currentRouteMetaLabel = getBreadcrumbMetaLabel(route.meta as Record<string, unknown> | undefined)
    if (currentRouteMetaLabel) return currentRouteMetaLabel
  }

  return getBreadcrumbKnownLabel(normalizedPath) || fallbackBreadcrumbRouteFamilyLabel(segment)
}

const sortBreadcrumbRouteCandidates = (
  left: BreadcrumbRouteCandidate,
  right: BreadcrumbRouteCandidate
) => {
  const leftCardOrder = getPrimaryCardOrderForPath(left.path)
  const rightCardOrder = getPrimaryCardOrderForPath(right.path)

  if (leftCardOrder !== rightCardOrder) return leftCardOrder - rightCardOrder
  if (left.depth !== right.depth) return left.depth - right.depth
  if (left.order !== right.order) return left.order - right.order
  return left.path.localeCompare(right.path)
}

const getPreferredBreadcrumbLevelCandidate = (
  groupPath: string,
  candidates: BreadcrumbRouteCandidate[]
) => {
  const exactCandidate = candidates.find(candidate => candidate.path === groupPath)
  if (exactCandidate && !excludedBreadcrumbExactPaths.has(groupPath)) return exactCandidate

  const primaryCardCandidate = primaryMegaNavCardsInDisplayOrder()
    .map(card => getPrimaryMegaNavCardPath(card))
    .map(cardPath => candidates.find(candidate => candidate.path === cardPath))
    .find((candidate): candidate is BreadcrumbRouteCandidate => Boolean(candidate))

  if (primaryCardCandidate) return primaryCardCandidate

  return [...candidates].sort(sortBreadcrumbRouteCandidates)[0] || null
}

const getBreadcrumbRouteLevelGroups = (
  parentSegments: string[],
  depth: number
): BreadcrumbRouteLevelGroup[] => {
  const candidates = staticBreadcrumbRouteCandidates()

  return groupBreadcrumbRoutePathsAtLevel(
    parentSegments,
    depth,
    candidates.map(candidate => candidate.path),
    getAllLocaleCodes(),
  )
    .map((group) => {
      const candidatePaths = new Set(group.candidatePaths)
      const groupCandidates = candidates.filter(candidate => candidatePaths.has(candidate.path))
      const preferred = getPreferredBreadcrumbLevelCandidate(group.path, groupCandidates)
      if (!preferred) return null

      return {
        id: group.path,
        segment: group.segment,
        path: group.path,
        target: preferred.path,
        depth,
        order: preferred.order,
      }
    })
    .filter((group): group is BreadcrumbRouteLevelGroup => Boolean(group))
    .sort((left, right) => {
      const leftCardOrder = getPrimaryCardOrderForPath(left.target)
      const rightCardOrder = getPrimaryCardOrderForPath(right.target)

      if (leftCardOrder !== rightCardOrder) return leftCardOrder - rightCardOrder
      if (left.order !== right.order) return left.order - right.order
      return left.path.localeCompare(right.path)
    })
}

const getBreadcrumbRouteFamilies = (): BreadcrumbRouteFamily[] => {
  const rootOrder = primaryRootSortOrder()

  return getBreadcrumbRouteLevelGroups([], 1)
    .map(group => ({
      id: group.segment,
      label: getBreadcrumbRouteFamilyLabel(group.segment),
      to: group.target,
      rootPath: group.path,
      depth: group.depth,
      order: rootOrder.get(group.segment) ?? Number.MAX_SAFE_INTEGER,
    }))
    .sort((left, right) => {
      if (left.order !== right.order) return left.order - right.order
      if (left.depth !== right.depth) return left.depth - right.depth
      return left.label.localeCompare(right.label)
    })
}

const isSameOrNestedBreadcrumbPath = (currentPath: string, targetPath: string) => {
  const current = normalizeBreadcrumbPath(currentPath)
  const target = normalizeBreadcrumbPath(targetPath)

  return current === target || (current.startsWith(target) && current[target.length] === '/')
}

const getBreadcrumbSiblingTarget = (
  breadcrumbPath: string,
  siblingPath: string,
  fallbackPath: string,
) => {
  const routeTarget = resolveBreadcrumbSiblingTarget({
    currentPath: route.path || '/',
    breadcrumbPath,
    siblingPath,
    fallbackPath,
    routePatterns: getBreadcrumbRouteCandidates(true).map(candidate => candidate.path),
    localeCodes: getAllLocaleCodes(),
  })

  return localizedNavTarget(routeTarget)
}

const getRouteFamilyBreadcrumbSubNavigation = (
  currentRootPath: string
): BreadcrumbSubNavigation | undefined => {
  const normalizedRootPath = normalizeBreadcrumbPath(currentRootPath)
  const families = getBreadcrumbRouteFamilies()

  return createBreadcrumbSubNavigation(
    'Site sections',
    families.map(family => ({
      id: family.id,
      label: family.label,
      to: getBreadcrumbSiblingTarget(normalizedRootPath, family.rootPath, family.to),
      active: isSameOrNestedBreadcrumbPath(normalizedRootPath, family.rootPath),
    }))
  )
}

const pageSubNavigationTabLabel = (tab: PageSubNavigationTab) => {
  if (tab.labelKey) {
    const fallback = tab.fallback || tab.label || fallbackBreadcrumbRouteFamilyLabel(tab.id)
    return translateNavigationLabelWhenAvailable(tab.labelKey, fallback)
  }
  return tab.label || tab.fallback || fallbackBreadcrumbRouteFamilyLabel(tab.id)
}

const getBreadcrumbPageSubNavigationTab = (
  targetPath: string
): { entry: PageSubNavigationEntry; tab: PageSubNavigationTab } | null => {
  const match = getPageSubNavigationBreadcrumbMatch(targetPath, getAllLocaleCodes())
  return match?.kind === 'tab' ? match : null
}

const getBreadcrumbPageSubNavigationMenuForExactCurrentRoute = (
  targetPath: string,
  match: NonNullable<ReturnType<typeof getPageSubNavigationBreadcrumbMatch>>,
): BreadcrumbSubNavigation | undefined => {
  const normalizedTargetPath = normalizeBreadcrumbPath(targetPath)
  const currentPath = normalizeBreadcrumbPath(route.path || '/')

  const { entry } = match
  const tabs = entry.tabs.map(tab => {
    const tabPath = tab.to || pageSubNavigationChildPath(entry.path, tab.id)

    return {
      id: `${entry.path}:${tab.id}`,
      label: pageSubNavigationTabLabel(tab),
      to: getBreadcrumbSiblingTarget(normalizedTargetPath, tabPath, tabPath),
      active: match.kind === 'tab' && isSameOrNestedBreadcrumbPath(currentPath, tabPath),
    }
  })

  return createBreadcrumbSubNavigation(
    `${getBreadcrumbRouteLabel(entry.path, entry.path.split('/').filter(Boolean).at(-1) || '')} pages`,
    tabs
  )
}

const getBreadcrumbSiblingSubNavigation = (
  targetPath: string
): BreadcrumbSubNavigation | undefined => {
  const normalizedTargetPath = normalizeBreadcrumbPath(targetPath)
  const targetSegments = getBreadcrumbPathSegments(normalizedTargetPath)
  const targetDepth = targetSegments.length
  const currentPath = normalizeBreadcrumbPath(route.path || '/')

  if (targetDepth === 0) return undefined
  const pageMatch = getPageSubNavigationBreadcrumbMatch(normalizedTargetPath, getAllLocaleCodes())
  if (targetDepth === 1) return getRouteFamilyBreadcrumbSubNavigation(normalizedTargetPath)

  const parentSegments = targetSegments.slice(0, -1)
  const siblingGroups = getBreadcrumbRouteLevelGroups(parentSegments, targetDepth)
  const navigationOwner = resolveBreadcrumbSubNavigationOwner({
    breadcrumbPath: normalizedTargetPath,
    currentRoutePath: currentPath,
    siblingPaths: siblingGroups.map(group => group.path),
    hasPageSubNavigation: Boolean(pageMatch),
    localeCodes: getAllLocaleCodes(),
  })

  // Same-depth route peers always own this crumb's dropdown. Page tabs are
  // included in the route tree above, so they follow the same rule as every
  // other level and work for both direct English and prefixed locales.
  if (navigationOwner === 'same-level-route-siblings') {
    const tabs = siblingGroups.map(group => ({
      id: group.id,
      label: getBreadcrumbRouteLabel(group.path, group.segment),
      to: getBreadcrumbSiblingTarget(normalizedTargetPath, group.path, group.target),
      active: isSameOrNestedBreadcrumbPath(currentPath, group.path),
    }))

    return createBreadcrumbSubNavigation(
      `${getBreadcrumbRouteLabel(`/${parentSegments.join('/')}`, parentSegments[parentSegments.length - 1] || '')} pages`,
      tabs
    )
  }

  // Retain child-page navigation only when the route tree has no same-level
  // peers. This keeps standalone tabbed pages navigable without displacing
  // sibling routes such as Tire Guides and Wheelset Guide.
  if (navigationOwner === 'page-sub-navigation' && pageMatch) {
    return getBreadcrumbPageSubNavigationMenuForExactCurrentRoute(normalizedTargetPath, pageMatch)
  }

  return undefined
}

const breadcrumbs = computed<BreadcrumbItem[]>(() => {
  pageNavigationMessagesVersion.value

  const items: BreadcrumbItem[] = [{
    id: 'home',
    label: 'Home',
    to: localePath('/'),
  }]

  const currentPath = normalizeBreadcrumbPath(route.path || '/')
  const segments = getBreadcrumbPathSegments(currentPath)
  if (!segments.length) return items

  segments.forEach((segment, index) => {
    const path = `/${segments.slice(0, index + 1).join('/')}`
    const subNavigation = getBreadcrumbSiblingSubNavigation(path)

    items.push({
      id: `route:${path}`,
      label: index === 0
        ? getBreadcrumbRouteFamilyLabel(segment)
        : getBreadcrumbRouteLabel(path, segment),
      subNavigation,
    })
  })

  return items
})

const isStorefrontProductDetailBreadcrumbRoute = computed(() => {
  const segments = getBreadcrumbPathSegments(route.path || '/')
  if (segments[0] === 'products') {
    return segments.length === 2
  }
  return false
})

const lastExpandableBreadcrumbId = computed(() => {
  for (let index = breadcrumbs.value.length - 1; index >= 0; index--) {
    const crumb = breadcrumbs.value[index]
    if (crumb?.subNavigation?.tabs.length) return crumb.id
  }

  return ''
})

const closeBreadcrumbSubNavState = () => {
  activeBreadcrumbSubNavId.value = null
}

const closeBreadcrumbSubNav = async () => {
  const closePromise = overlayBackStack.close('breadcrumb-subnav')
  closeBreadcrumbSubNavState()
  await closePromise
}

const closeBreadcrumbSubNavForNavigation = async () => {
  const closePromise = overlayBackStack.close('breadcrumb-subnav', 'navigate')
  closeBreadcrumbSubNavState()
  await closePromise
}

const navigateBreadcrumbSubNav = async (to: string) => {
  const targetPath = to || localePath('/')
  const currentFullPath = router.currentRoute.value?.fullPath || route.fullPath || '/'

  try {
    await closeBreadcrumbSubNavForNavigation()
    if (targetPath !== currentFullPath) {
      await router.push(targetPath)
    }
  } catch {
    if (typeof window !== 'undefined') {
      window.location.assign(targetPath)
    }
  }
}

const updateBreadcrumbSubNavPosition = (target: EventTarget | null | undefined) => {
  if (typeof window === 'undefined' || !(target instanceof HTMLElement)) return
  const rect = target.getBoundingClientRect()
  const safeGap = 8
  const nextTop = Math.max(safeGap, Math.min(window.innerHeight - safeGap, rect.bottom + safeGap))
  breadcrumbSubNavMobileTop.value = `${Math.round(nextTop)}px`
}

const toggleBreadcrumbSubNav = (id: string, event?: MouseEvent) => {
  const nextId = activeBreadcrumbSubNavId.value === id ? null : id
  if (!nextId) {
    closeBreadcrumbSubNav()
    return
  }

  if (nextId) {
    updateBreadcrumbSubNavPosition(event?.currentTarget)
  }
  activeBreadcrumbSubNavId.value = nextId
  if (nextId) {
    const section = findPrimaryMegaNavSectionByPath(route.path || '/', primaryMegaNavSections, getAllLocaleCodes())
    if (section) void loadPageNavigationMessages(getPageNavigationMessageNamespacesForSection(section.id))
    isOpen.value = false
    overlayBackStack.open('breadcrumb-subnav', closeBreadcrumbSubNavState)
  }
}

const switchLocalePath = (targetLocale: string) => {
	const currentRoute = router.currentRoute.value
	// 宽松断言交给 vue-i18n 处理具体的 locale 类型，避免 TS 联合类型报错
	return localePath({
		path: currentRoute.path || '/',
		query: currentRoute.query,
		hash: currentRoute.hash,
	}, targetLocale as any)
}

const isOpen = ref(false)
const languageDropdownStyle = ref<Record<string, string>>({
  left: 'max(12px, calc(100vw - min(24rem, calc(100vw - 1.5rem)) - 12px))',
  top: 'calc(var(--site-header-overlay-offset, 0px) + 0.75rem)',
  '--language-dropdown-arrow-left': 'calc(100% - 24px)',
})
let languageDropdownPositionFrame: number | null = null

const cleanupLanguageDropdownPosition = () => {
  if (languageDropdownPositionFrame !== null && typeof window !== 'undefined') {
    window.cancelAnimationFrame(languageDropdownPositionFrame)
    languageDropdownPositionFrame = null
  }
}

const closeLanguageState = (_reason?: OverlayCloseReason) => {
  isOpen.value = false
  cleanupLanguageDropdownPosition()
}

const closeLanguage = (reason: OverlayCloseReason = 'user') => {
  // Hide the popover immediately; browser history cleanup can finish afterward.
  closeLanguageState()
  void overlayBackStack.close('language', reason)
}

type LocaleOption = { code: string; name?: string; iso?: string }

const normalizedLocales = computed<LocaleOption[]>(() => {
  const list = locales.value
  if (Array.isArray(list)) {
    return list.map((entry: any) => ({
      code: entry.code,
      name: entry.name,
      iso: entry.iso,
    }))
  }
  return []
})

type LocaleCode = typeof locale.value
const isLocaleCode = (value: string): value is LocaleCode => {
  return normalizedLocales.value.some((item: LocaleOption) => item.code === value)
}

const currentLocale = computed<LocaleOption>(() => {
  return (
    normalizedLocales.value.find((l: LocaleOption) => l.code === locale.value) ||
    normalizedLocales.value[0] ||
    { code: locale.value }
  )
})

const currentLocaleLabel = computed(() => {
  const entry = currentLocale.value
  const raw = entry.iso?.split('-')[0] || entry.code || ''
  return (raw.replace('_', '-').split('-')[0] || '').slice(0, 2).toUpperCase()
})

const availableLocales = computed<LocaleOption[]>(() => {
  return normalizedLocales.value
})

const buttonId = 'lang-switcher-button'
const dropdownId = 'lang-switcher-dropdown'
const languagePickerTitleId = 'lang-switcher-title'
const languagePickerOptionsId = 'lang-switcher-options'
const languagePickerTitle = computed(() => t('header.languagePicker.title', 'Language'))
const languagePickerTriggerLabel = computed(() => t('header.languagePicker.trigger', 'Switch language'))
const languagePickerCloseLabel = computed(() => t('header.languagePicker.close', 'Close language picker'))
const languagePickerOptionsLabel = computed(() => t('header.languagePicker.optionsLabel', 'Choose a language'))

const optionRefs = ref<HTMLElement[]>([])
const setOptionRef = (el: Element | ComponentPublicInstance | null, index: number) => {
  const target = (el && '$el' in el)
    ? ((el as ComponentPublicInstance).$el as HTMLElement | null)
    : (el as HTMLElement | null)
  if (!target) return
  optionRefs.value[index] = target
}

const setOptionRefAt = (index: number) => {
  return (el: Element | ComponentPublicInstance | null) => setOptionRef(el, index)
}

const isVisibleLanguageAnchor = (element: HTMLElement | null) => {
  if (!element) return false

  const rect = element.getBoundingClientRect()
  const styles = getComputedStyle(element)
  return (
    rect.width > 0
    && rect.height > 0
    && styles.display !== 'none'
    && styles.visibility !== 'hidden'
  )
}

const getActiveLanguageAnchor = () => {
  if (typeof window === 'undefined') return null

  const domAnchor = document.getElementById(buttonId)
  if (domAnchor instanceof HTMLElement && isVisibleLanguageAnchor(domAnchor)) {
    return domAnchor
  }

  const preferredAnchor = isDesktopLanguageLayout.value
    ? desktopLanguageTriggerRef.value
    : mobileLanguageTriggerRef.value
  const fallbackAnchor = preferredAnchor === desktopLanguageTriggerRef.value
    ? mobileLanguageTriggerRef.value
    : desktopLanguageTriggerRef.value

  if (isVisibleLanguageAnchor(preferredAnchor)) return preferredAnchor
  if (isVisibleLanguageAnchor(fallbackAnchor)) return fallbackAnchor
  return null
}

const updateLanguageDropdownPosition = () => {
  if (typeof window === 'undefined' || !isOpen.value) return

  const isDesktopLayout = isDesktopLanguageLayout.value
  if (!isDesktopLayout) {
    languageDropdownStyle.value = {
      '--language-dropdown-arrow-left': '50%',
    }
    return
  }

  const anchor = getActiveLanguageAnchor()
  const panel = languageDropdownSurfaceRef.value
  const viewportWidth = document.documentElement.clientWidth || window.innerWidth
  const viewportPadding = 12
  const gap = 12
  const panelRect = panel?.getBoundingClientRect()
  const panelWidth = panelRect?.width || Math.min(352, viewportWidth - viewportPadding * 2)
  const panelHeight = panelRect?.height || 0

  if (!anchor) {
    const fallbackLeft = Math.max(
      viewportPadding,
      viewportWidth - panelWidth - viewportPadding,
    )
    const fallbackTop = Number.parseFloat(
      getComputedStyle(document.documentElement)
        .getPropertyValue('--site-header-overlay-offset'),
    ) || 0

    languageDropdownStyle.value = {
      left: `${fallbackLeft}px`,
      top: `${fallbackTop + gap}px`,
      '--language-dropdown-arrow-left': `${Math.max(24, panelWidth - 24)}px`,
    }
    return
  }

  const anchorRect = anchor.getBoundingClientRect()
  const maxLeft = Math.max(viewportPadding, viewportWidth - panelWidth - viewportPadding)
  const left = Math.min(
    Math.max(anchorRect.left + anchorRect.width / 2 - panelWidth / 2, viewportPadding),
    maxLeft,
  )
  const maxTop = window.innerHeight - panelHeight - viewportPadding
  const top = Math.min(
    Math.max(anchorRect.bottom + gap, viewportPadding),
    Math.max(viewportPadding, maxTop),
  )
  const arrowLeft = Math.min(
    Math.max(anchorRect.left + anchorRect.width / 2 - left, 24),
    Math.max(24, panelWidth - 24),
  )

  languageDropdownStyle.value = {
    left: `${left}px`,
    top: `${top}px`,
    '--language-dropdown-arrow-left': `${arrowLeft}px`,
  }
}

const setInitialLanguageDropdownPosition = () => {
  if (typeof window === 'undefined' || !isDesktopLanguageLayout.value) return

  const anchor = getActiveLanguageAnchor()
  if (!anchor) return

  const viewportWidth = document.documentElement.clientWidth || window.innerWidth
  const viewportPadding = 12
  const gap = 12
  const panelWidth = Math.min(384, viewportWidth - viewportPadding * 2)
  const anchorRect = anchor.getBoundingClientRect()
  const maxLeft = Math.max(viewportPadding, viewportWidth - panelWidth - viewportPadding)
  const left = Math.min(
    Math.max(anchorRect.left + anchorRect.width / 2 - panelWidth / 2, viewportPadding),
    maxLeft,
  )
  const arrowLeft = Math.min(
    Math.max(anchorRect.left + anchorRect.width / 2 - left, 24),
    Math.max(24, panelWidth - 24),
  )

  languageDropdownStyle.value = {
    left: `${left}px`,
    top: `${Math.max(viewportPadding, anchorRect.bottom + gap)}px`,
    '--language-dropdown-arrow-left': `${arrowLeft}px`,
  }
}

const scheduleLanguageDropdownPosition = () => {
  if (typeof window === 'undefined') return

  if (languageDropdownPositionFrame !== null) {
    window.cancelAnimationFrame(languageDropdownPositionFrame)
  }

  languageDropdownPositionFrame = window.requestAnimationFrame(() => {
    languageDropdownPositionFrame = null
    updateLanguageDropdownPosition()
  })
}

const handleLanguageDropdownViewportChange = () => {
  scheduleLanguageDropdownPosition()
}

const toggleDropdown = () => {
  if (isOpen.value) {
    closeLanguage('user')
    return
  }

  isOpen.value = true
  setInitialLanguageDropdownPosition()
  overlayBackStack.open('language', closeLanguageState)
  nextTick(updateLanguageDropdownPosition)
}

const onButtonKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Enter' || e.key === ' ') {
    e.preventDefault()
    toggleDropdown()
    if (isOpen.value) {
      nextTick(() => optionRefs.value[0]?.focus())
    }
  } else if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
    e.preventDefault()
    if (!isOpen.value) toggleDropdown()
    nextTick(() => {
      const refs = optionRefs.value.filter(Boolean)
      const index = e.key === 'ArrowUp' ? refs.length - 1 : 0
      refs[index]?.focus()
    })
  } else if (e.key === 'Escape') {
    closeLanguage('user')
    closeMegaNav()
    closeBreadcrumbSubNav()
  }
}

const onListKeydown = (e: KeyboardEvent) => {
  if (e.key === 'Escape') {
    e.preventDefault()
    closeLanguage('user')
    closeMegaNav()
    closeBreadcrumbSubNav()
    document.getElementById(buttonId)?.focus()
    return
  }

  const refs = optionRefs.value
  if (!Array.isArray(refs) || !refs.length) return
  const idx = refs.findIndex(el => el === document.activeElement)
  if (e.key === 'ArrowDown') {
    e.preventDefault()
    const nextIndex = idx >= 0 ? (idx + 1) % refs.length : 0
    refs[nextIndex]?.focus()
  } else if (e.key === 'ArrowUp') {
    e.preventDefault()
    const prevIndex = idx >= 0 ? (idx - 1 + refs.length) % refs.length : refs.length - 1
    refs[prevIndex]?.focus()
  } else if (e.key === 'Home') {
    e.preventDefault()
    refs[0]?.focus()
  } else if (e.key === 'End') {
    e.preventDefault()
    refs[refs.length - 1]?.focus()
  }
}

const switchLanguage = async (code: string) => {
  try {
    if (!code || !isLocaleCode(code) || code === locale.value) {
      closeLanguage('user')
      return
    }

    const overrideTargetPath = alternateLinksOverride.value?.find((entry: { code: string; path: string }) => entry.code === code)?.path
    const currentRoute = router.currentRoute.value
    const currentFullPath = currentRoute.fullPath || ''
    const fallbackTargetPath = switchLocalePath(code as any)
    // SEO alternate paths omit calculator and tracking state. Language-menu
    // navigation must preserve that state even when a page supplied an override.
    const targetPath = overrideTargetPath
      ? router.resolve({ path: overrideTargetPath, query: currentRoute.query, hash: currentRoute.hash }).fullPath
      : fallbackTargetPath

    // setLocale loads the target messages before changing the active locale.
    // Assigning locale first makes its same-locale guard skip that lazy load.
    await setLocale(code)
    if (targetPath && targetPath !== currentFullPath) {
      try {
        await router.push(targetPath)
      } catch {
        window.location.assign(targetPath)
      }
    }
  } finally {
    closeLanguage('navigate')
    closeMegaNav()
    closeBreadcrumbSubNav()
  }
}

const isLanguageInteractionTarget = (target: EventTarget | null) => {
  return (
    target instanceof Element
    && (
      Boolean(target.closest('[data-lang-wrapper]'))
      || Boolean(target.closest('#' + dropdownId))
    )
  )
}

const isGlobalContentNavigationPanelOrTriggerTarget = (target: EventTarget | null): boolean => (
  target instanceof Element
  && (
    Boolean(desktopContentNavigationTriggerRef.value?.contains(target))
    || Boolean(mobileContentNavigationTriggerRef.value?.contains(target))
    || Boolean(target.closest('.global-content-navigation-transition-overlay__inner'))
  )
)

const handlePointerDownOutside = (event: PointerEvent) => {
  if (isOpen.value && !isLanguageInteractionTarget(event.target)) {
    closeLanguage('user')
  }
  if (contentNavigationTransitionOpen.value && !isGlobalContentNavigationPanelOrTriggerTarget(event.target)) {
    closeContentNavigationTransition('user')
  }
}

const handleClickOutside = (event: MouseEvent) => {
  const target = event.target
  if (!(target instanceof Element)) return
  if (isOpen.value && !isLanguageInteractionTarget(target)) {
    closeLanguage('user')
  }
  if (contentNavigationTransitionOpen.value && !isGlobalContentNavigationPanelOrTriggerTarget(target)) {
    closeContentNavigationTransition('user')
  }
  if (!target.closest('[data-breadcrumb-subnav]')) {
    closeBreadcrumbSubNav()
  }
  if (!target.closest('.site-header-root') && !target.closest('.header-mega')) {
    closeMegaNav()
  }
}

const handleHeaderKeydown = (event: KeyboardEvent) => {
	if (event.key !== 'Escape') return
	closeLanguage('user')
	closeContentNavigationTransition()
	closeHeaderProductQuickSearchDialog()
	closeGlobalFaqSearch()
	closeMegaNav()
	closeBreadcrumbSubNav()
}

const syncHeaderViewportMode = () => {
	if (typeof window === 'undefined') return

	const nextIsMobileViewport =
		isMobileDevice || window.matchMedia('(max-width: 1279px)').matches
	isMobileViewport.value = nextIsMobileViewport
	isCompactViewport.value = nextIsMobileViewport
	nextTick(updateMobilePrimaryNavigationScrollState)
}

watch(
  () => route.fullPath,
  () => {
    closeMegaNav()
    closeBreadcrumbSubNav()
    closeHeaderProductQuickSearchDialog('navigate')
    nextTick(scheduleHeaderOffsetUpdate)
  },
)

// Function refs run when this DOM has hydrated. mounted hooks can remain
// queued behind Nuxt's root Suspense while an unrelated page awaits data.
function setHeaderRootElementAndInitializeClientNavigation(element: Element | ComponentPublicInstance | null): void {
  headerRootRef.value = element instanceof HTMLElement ? element : null
  if (headerRootRef.value) void nextTick(initializeHydratedHeaderClientNavigation)
}

function initializeHydratedHeaderClientNavigation(): void {
  if (headerClientNavigationInitialized || primaryNavigationResourcesDisposed) return
  headerClientNavigationInitialized = true
  void loadCurrentPageNavigationMessages().catch(() => {})
  cancelPrimaryNavigationResourceWarmup = scheduleStorefrontPrimaryNavigationResourceWarmup(() => {
    void warmPrimaryNavigationResourcesInBackground()
  })
  document.addEventListener('pointerdown', handlePointerDownOutside, true)
  document.addEventListener('click', handleClickOutside, true)
  document.addEventListener('keydown', handleHeaderKeydown)
  window.addEventListener(SITE_HEADER_WARM_MEGA_NAV_EVENT, handleExternalSiteHeaderMegaNavigationWarmEvent)
  window.addEventListener(SITE_HEADER_TOGGLE_MEGA_NAV_EVENT, handleExternalSiteHeaderMegaNavigationToggleEvent)
  syncHeaderViewportMode()
  window.addEventListener('resize', syncHeaderViewportMode)
  window.addEventListener('resize', updateMobilePrimaryNavigationScrollState)
  window.addEventListener('resize', handleLanguageDropdownViewportChange)
  window.addEventListener('scroll', handleLanguageDropdownViewportChange, true)

  nextTick(() => {
    if (primaryNavigationResourcesDisposed) return
    scheduleHeaderOffsetUpdate()
    window.addEventListener('resize', throttledUpdateHeaderOffset)
    if ('ResizeObserver' in window) {
      headerResizeObserver = new ResizeObserver(() => {
        throttledUpdateHeaderOffset()
        updateMobilePrimaryNavigationScrollState()
      })
      if (headerRootRef.value) {
        headerResizeObserver.observe(headerRootRef.value)
      }
      if (mobileSecondaryNavScrollRef.value) {
        headerResizeObserver.observe(mobileSecondaryNavScrollRef.value)
      }
      if (mobileSecondaryNavListRef.value) {
        headerResizeObserver.observe(mobileSecondaryNavListRef.value)
      }
    }
    updateMobilePrimaryNavigationScrollState()
    window.requestAnimationFrame(updateMobilePrimaryNavigationScrollState)
  })

}

onBeforeUnmount(() => {
  primaryNavigationResourcesDisposed = true
  cancelPrimaryNavigationResourceWarmup?.()
  cancelPrimaryNavigationResourceWarmup = null
  document.removeEventListener('pointerdown', handlePointerDownOutside, true)
  document.removeEventListener('click', handleClickOutside, true)
  document.removeEventListener('keydown', handleHeaderKeydown)

  if (typeof window !== 'undefined') {
    window.removeEventListener('resize', syncHeaderViewportMode)
    window.removeEventListener('resize', updateMobilePrimaryNavigationScrollState)
    window.removeEventListener('resize', handleLanguageDropdownViewportChange)
    window.removeEventListener('scroll', handleLanguageDropdownViewportChange, true)
    window.removeEventListener('resize', throttledUpdateHeaderOffset)
    window.removeEventListener(SITE_HEADER_WARM_MEGA_NAV_EVENT, handleExternalSiteHeaderMegaNavigationWarmEvent)
    window.removeEventListener(SITE_HEADER_TOGGLE_MEGA_NAV_EVENT, handleExternalSiteHeaderMegaNavigationToggleEvent)
    if (headerMetricsFrame !== null) {
      window.cancelAnimationFrame(headerMetricsFrame)
      headerMetricsFrame = null
    }
    if (languageDropdownPositionFrame !== null) {
      window.cancelAnimationFrame(languageDropdownPositionFrame)
      languageDropdownPositionFrame = null
    }
  }

  if (headerResizeObserver) {
    headerResizeObserver.disconnect()
    headerResizeObserver = null
  }
})

const flagFilenameFromISO = (entry: LocaleOption | null | undefined) => {
  try {
    const iso = (entry && entry.iso) ? String(entry.iso) : ''
    const cc = (iso.split('-')[1] || '').toUpperCase()
    if (cc.length !== 2) return null
    const codepoints = [...cc]
      .map(c => 0x1F1E6 + (c.charCodeAt(0) - 65))
      .map(cp => cp.toString(16))
      .join('-')
    return `${codepoints}.svg`
  } catch {
    return null
  }
}

const flagSrc = (entry: LocaleOption | null | undefined) => {
  const file = flagFilenameFromISO(entry)
  if (!file) return ''
  return `/twemoji/svg/${file}`
}

const currentLocaleFlagSrc = computed(() => flagSrc(currentLocale.value))
</script>

<style scoped>
.header-mobile-nav-text {
  font-size: 14px !important;
}

.site-header-brand {
	display: inline-flex;
	min-width: 0;
	align-items: center;
	justify-content: flex-start;
	color: inherit;
	line-height: 1;
	text-decoration: none;
	transition:
		background-color 0.18s ease,
		border-color 0.18s ease,
		box-shadow 0.18s ease;
}

.site-header-brand--image {
	justify-content: center;
	border: 0;
	border-radius: 0;
	background: transparent;
	padding: 0;
	box-shadow: none;
}

.site-header-brand--image:hover,
.site-header-brand--image:focus-visible {
	border: 0;
	background: transparent;
	box-shadow: none;
}

.site-header-brand:focus-visible {
	outline: 2px solid rgba(5, 150, 105, 0.68);
	outline-offset: 4px;
}

.site-header-brand__image {
	display: block;
	max-width: 100%;
	object-fit: contain;
}

.site-header-brand--desktop {
	width: 17.5rem;
	height: 3.4rem;
	max-width: 100%;
	--tz-image-loading-surface: transparent;
}

.site-header-brand--desktop .site-header-brand__image {
	width: 100%;
	height: 100%;
	max-width: 100%;
	max-height: 100%;
	background: transparent !important;
	object-fit: contain;
	object-position: left center;
}

.site-header-brand--mobile {
	width: 100%;
	max-width: 100%;
	justify-content: center;
}

.site-header-brand--mobile .site-header-brand__image {
	max-height: 2.9rem;
}

@media (min-width: 1280px) {
	.site-header-root {
		width: 100%;
		max-width: none;
		transform: none;
	}

	.site-header-mainbar {
		position: relative;
		height: var(--tz-site-header-desktop-mainbar-height);
		min-height: var(--tz-site-header-desktop-mainbar-height);
		box-sizing: border-box;
    background: var(--tz-input-surface);
		border-bottom: 1px solid rgba(20, 32, 43, 0.12);
		box-shadow: 0 12px 28px -16px rgba(20, 32, 43, 0.26);
	}

	.desktop-header-grid {
		--site-header-desktop-side-column-width: clamp(10rem, 14vw, 17.5rem);
		display: grid !important;
		/* Equal side columns keep the navigation centered on the whole header. */
		grid-template-columns:
			minmax(0, var(--site-header-desktop-side-column-width))
			minmax(0, 1fr)
			minmax(0, var(--site-header-desktop-side-column-width));
		align-items: center;
		gap: clamp(0.5rem, 1vw, 1rem);
	}

	.desktop-header-grid > nav[data-header-mega-nav] {
		position: static;
		min-width: 0;
		z-index: 1;
		transform: none;
		gap: clamp(0.25rem, 0.9vw, 1.25rem);
	}

	.desktop-header-grid > nav[data-header-mega-nav] > .site-header-menu-laser {
		min-width: 0;
		flex: 0 1 auto;
		padding-inline: clamp(0.5rem, 0.6vw, 0.75rem);
		font-size: clamp(0.875rem, 1.15vw, 1.125rem);
	}

	.desktop-header-grid .site-header-menu-laser__text {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.desktop-header-grid > :first-child,
	.desktop-header-grid > .site-header-actions {
		position: relative;
		z-index: 2;
	}

	.desktop-header-grid > .site-header-actions {
		margin-left: auto;
	}

	.site-header-breadcrumb-row {
		height: var(--tz-site-header-desktop-breadcrumb-height);
		min-height: var(--tz-site-header-desktop-breadcrumb-height);
		box-sizing: border-box;
	}

	.site-header-breadcrumb-list {
		padding: 0.16rem 1rem 0.42rem;
	}
}

.site-header-root .site-header-top-icon-button--plain {
	border: 0 !important;
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
}

.site-header-root .site-header-top-icon-button--plain:hover,
.site-header-root .site-header-top-icon-button--plain:focus-visible,
.site-header-root .site-header-top-icon-button--plain[aria-expanded='true'] {
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
}

.site-header-actions {
	--site-header-action-width: 4.5rem;
	--site-header-action-height: 2.25rem;
	--site-header-action-icon-size: 1.375rem;
	display: flex;
	align-items: center;
	gap: 0.38rem !important;
}

.site-header-action-cell {
	display: inline-flex;
	flex: 0 0 var(--site-header-action-width);
	width: var(--site-header-action-width);
	min-width: 0;
	height: var(--site-header-action-height);
	align-items: center;
	justify-content: center;
	margin: 0;
}

.site-header-action-cell--search {
	position: relative;
	overflow: visible;
}

@media (min-width: 1280px) {
	.site-header-action-cell--search {
		flex-basis: var(--site-header-action-width);
		width: var(--site-header-action-width);
	}
}

@media (min-width: 1024px) {
	.site-header-action-cell--search {
		flex-basis: var(--site-header-action-width);
		width: var(--site-header-action-width);
	}
}

@media (min-width: 1280px) {
	.site-header-action-cell--search {
		flex-basis: var(--site-header-action-width);
		width: var(--site-header-action-width);
	}
}

.site-header-language-wrapper {
	margin: 0;
}

.site-header-action-button {
	position: relative;
	box-sizing: border-box;
	display: inline-flex;
	overflow: hidden;
	width: 100% !important;
	min-width: 0 !important;
	height: 100% !important;
	min-height: 0 !important;
	align-items: center;
	justify-content: center;
	margin: 0 !important;
	border: 0 !important;
	border-radius: 9999px;
	background: transparent !important;
	background-image: none !important;
	color: var(--tz-text-primary);
	padding: 0 0.5rem !important;
	letter-spacing: 0;
	line-height: 1;
	box-shadow: none !important;
	transition:
		background 0.18s ease,
		border-color 0.18s ease,
		color 0.18s ease,
		transform 0.18s ease;
}

.site-header-action-button:hover,
.site-header-action-button:focus-visible,
.site-header-action-button[aria-expanded='true'] {
	border: 0 !important;
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
	color: var(--tz-text-primary);
}

.site-header-action-button:focus-visible {
	outline: none !important;
}

.site-header-language-trigger {
	gap: 0.34rem !important;
	border: 0 !important;
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
	color: var(--tz-text-secondary);
	padding-inline: 0.42rem !important;
}

.site-header-language-trigger:hover,
.site-header-language-trigger:focus-visible,
.site-header-language-trigger[aria-expanded='true'] {
	border: 0 !important;
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
	color: var(--tz-text-primary);
}

.site-header-language-trigger > span:first-child {
	width: var(--site-header-action-icon-size) !important;
	height: var(--site-header-action-icon-size) !important;
	flex: 0 0 var(--site-header-action-icon-size) !important;
}

.site-header-language-trigger img {
	display: block;
	width: var(--site-header-action-icon-size) !important;
	height: var(--site-header-action-icon-size) !important;
	flex: 0 0 var(--site-header-action-icon-size) !important;
}

.site-header-language-trigger .iconify,
.site-header-language-trigger svg {
	width: var(--site-header-action-icon-size) !important;
	height: var(--site-header-action-icon-size) !important;
	flex: 0 0 var(--site-header-action-icon-size) !important;
}

.site-header-membership-trigger {
	padding: 0 !important;
}

.site-header-membership-trigger:hover,
.site-header-membership-trigger:focus-visible,
.site-header-membership-trigger[aria-expanded='true'] {
	border: 0 !important;
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
	color: #059669;
}

.site-header-membership-trigger svg {
	width: var(--site-header-action-icon-size) !important;
	height: var(--site-header-action-icon-size) !important;
	flex: 0 0 var(--site-header-action-icon-size) !important;
}

.site-header-search-trigger {
	gap: 0 !important;
	justify-content: center;
	border: 0 !important;
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
	color: var(--tz-text-primary);
	padding: 0 !important;
	font-size: 14px;
	font-weight: 720;
}

.site-header-search-trigger:hover,
.site-header-search-trigger:focus-visible {
	border: 0 !important;
	background: transparent !important;
	background-image: none !important;
	box-shadow: none !important;
	color: var(--tz-text-primary);
}

.site-header-search-trigger__icon {
	width: var(--site-header-action-icon-size);
	height: var(--site-header-action-icon-size);
	flex: 0 0 var(--site-header-action-icon-size);
	margin: 0;
	animation: site-header-search-nudge 30s ease-in-out infinite;
}

.site-header-search-trigger[aria-expanded='true'] .site-header-search-trigger__icon {
	color: var(--tz-site-accent, #059669);
}

.site-header-search-trigger__label {
	display: none;
	min-width: 0;
	align-items: center;
	overflow: hidden;
	padding: 0;
	text-overflow: ellipsis;
	text-transform: none;
	white-space: nowrap;
}

.site-header-search-trigger--mobile {
	width: 100%;
	min-width: 0;
	height: var(--site-header-action-height);
	justify-content: center;
	padding: 0 !important;
	gap: 0 !important;
}

.site-header-search-trigger--mobile .site-header-search-trigger__label {
	display: none;
	min-width: 0;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.site-header-search-hint {
	position: absolute;
	top: calc(100% + 0.55rem);
	left: 50%;
	z-index: 1250;
	display: grid;
	width: max-content;
	max-width: min(18rem, 72vw);
	transform: translate(-50%, -0.2rem);
	gap: 0.25rem;
	padding: 0.72rem 0.86rem;
	border: 1px solid rgba(20, 32, 43, 0.14);
	border-radius: 10px;
	background: #ffffff;
	box-shadow: 0 12px 34px rgba(20, 32, 43, 0.16);
	opacity: 0;
	pointer-events: none;
	transition: opacity 0.18s ease, transform 0.18s ease;
	animation: site-header-search-hint-cycle 30s ease-in-out infinite;
}

.site-header-search-hint::before {
	content: '';
	position: absolute;
	top: -5px;
	left: 50%;
	width: 9px;
	height: 9px;
	transform: translateX(-50%) rotate(45deg);
	border-top: 1px solid rgba(20, 32, 43, 0.14);
	border-left: 1px solid rgba(20, 32, 43, 0.14);
	background: #ffffff;
}

.site-header-search-hint__title {
	color: var(--tz-text-primary);
	font-size: 14px;
	font-weight: 720;
	line-height: 1.25;
	white-space: nowrap;
}

.site-header-search-hint__body {
	color: var(--tz-text-secondary);
	font-size: 14px;
	font-weight: 500;
	line-height: 1.35;
}

.site-header-action-cell--search:hover .site-header-search-hint,
.site-header-action-cell--search:focus-within .site-header-search-hint {
	transform: translate(-50%, 0);
	animation: none;
	opacity: 1;
}

.site-header-search-hint--mobile {
	top: calc(100% + 0.42rem);
	left: 50%;
	max-width: min(16rem, 78vw);
}

.site-header-actions--mobile {
	--site-header-action-height: 2.75rem;
	--site-header-action-icon-size: 1.5rem;
	display: flex;
	width: 100%;
	max-width: 100%;
	align-items: center;
	justify-content: flex-end;
	margin-left: 0;
	gap: clamp(0.75rem, 4vw, 1rem) !important;
	box-sizing: border-box;
	padding-inline-end: max(0.25rem, env(safe-area-inset-right));
}

.site-header-actions--mobile .site-header-action-cell,
.site-header-actions--mobile .site-header-language-wrapper {
	width: var(--site-header-action-height);
	min-width: var(--site-header-action-height);
	flex: 0 0 var(--site-header-action-height);
}

.site-header-actions--mobile .site-header-action-button {
	width: 100% !important;
	min-width: 100% !important;
	max-width: 100%;
	padding-inline: 0 !important;
}

.site-header-actions--mobile .site-header-search-trigger--mobile {
	width: var(--site-header-action-height);
}

@keyframes site-header-search-nudge {
	0%,
	84%,
	100% {
		transform: translateY(0) scale(1);
	}

	87% {
		transform: translateY(-1px) scale(1.06);
	}

	90% {
		transform: translateY(0) scale(1);
	}

	93% {
		transform: translateY(-1px) scale(1.04);
	}
}

@keyframes site-header-search-hint-cycle {
	0%,
	72%,
	100% {
		opacity: 0;
		transform: translate(-50%, -0.2rem);
	}

	76%,
	88% {
		opacity: 1;
		transform: translate(-50%, 0);
	}
}

@media (prefers-reduced-motion: reduce) {
	.site-header-search-trigger__icon,
	.site-header-search-hint {
		animation: none;
	}
}

.site-header-menu-laser {
	position: relative;
	display: inline-flex;
	align-items: center;
	justify-content: center;
	gap: 0.375rem;
	border: 0;
	border-radius: 9999px;
	background: transparent;
	padding: 0.5rem 0.75rem 0.75rem;
	color: var(--tz-text-primary);
	font-size: 1.125rem;
	font-weight: 800;
	letter-spacing: 0;
	line-height: 1;
	transition: color 0.3s ease;
}

.site-header-menu-laser::after {
	position: absolute;
	bottom: 0.25rem;
	left: 50%;
	width: 0;
	height: 2px;
	content: '';
	transform: translateX(-50%);
	border-radius: 9999px;
	background: #059669;
	box-shadow: 0 0 10px #059669;
	transition:
		width 0.35s cubic-bezier(0.4, 0, 0.2, 1),
		opacity 0.3s ease;
	opacity: 0;
}

.site-header-menu-laser__text {
  display: inline-block;
  transform-origin: center;
  transition:
    color 0.3s ease,
    transform 0.3s cubic-bezier(0.34, 1.56, 0.64, 1);
  text-transform: uppercase;
  white-space: nowrap;
}

.site-header-menu-laser__icon {
	width: 0.875rem;
	height: 0.875rem;
	flex-shrink: 0;
	transition:
		color 0.3s ease,
		transform 0.2s ease;
}

.site-header-menu-laser:hover,
.site-header-menu-laser:focus-visible,
.site-header-menu-laser[aria-expanded='true'] {
	color: var(--tz-text-primary);
}

.site-header-menu-laser:hover::after,
.site-header-menu-laser:focus-visible::after,
.site-header-menu-laser[aria-expanded='true']::after,
.site-header-menu-laser--active::after {
	width: calc(100% - 1.5rem);
	opacity: 1;
}

.site-header-menu-laser:hover .site-header-menu-laser__text,
.site-header-menu-laser:focus-visible .site-header-menu-laser__text,
.site-header-menu-laser[aria-expanded='true'] .site-header-menu-laser__text {
	transform: scale(1.08);
	color: var(--tz-text-primary);
}

.site-header-menu-laser--active {
	color: #059669;
	font-weight: 900;
}

.site-header-menu-laser--active .site-header-menu-laser__text {
	color: #059669;
}

.site-header-menu-laser:focus-visible {
	outline: 1px solid rgb(16 185 129 / 0.55);
	outline-offset: 0.16rem;
}

.site-header-mobile-account-slot {
	min-width: 0;
}

.site-header-mobile-account-trigger {
	display: inline-flex;
	width: var(--site-header-action-height, 2.25rem) !important;
	min-width: var(--site-header-action-height, 2.25rem) !important;
	height: var(--site-header-action-height, 2.25rem) !important;
	align-items: center;
	justify-content: center;
	padding: 0;
}

.site-header-mobile-account-trigger__icon {
	width: var(--site-header-action-icon-size, 1.5rem);
	height: var(--site-header-action-icon-size, 1.5rem);
	flex: 0 0 var(--site-header-action-icon-size, 1.5rem);
}

.site-header-mobile-account-trigger:hover,
.site-header-mobile-account-trigger:focus-visible {
	color: var(--tz-text-primary);
}

.site-header-mobile-nav-row {
	display: flex;
	overflow: hidden;
	min-height: var(--tz-site-header-mobile-nav-height);
	align-items: stretch;
	background: var(--tz-mobile-bottom-chrome-surface);
	border-bottom: 1px solid var(--tz-mobile-chrome-edge-border);
}

.site-header-mobile-nav {
	display: grid;
	width: 100%;
	min-width: 0;
	height: 100%;
	grid-template-columns: auto minmax(0, 1fr) auto;
	align-items: center;
	gap: 0.5rem;
	padding-inline: max(0.65rem, env(safe-area-inset-left)) max(0.65rem, env(safe-area-inset-right));
}

.site-header-mobile-nav__scroll {
	min-width: 0;
	height: 100%;
	display: flex;
	align-items: center;
	overflow-x: auto;
	overflow-y: hidden;
	overscroll-behavior-x: contain;
	scrollbar-width: none;
	-webkit-overflow-scrolling: touch;
}

.site-header-mobile-nav__scroll::-webkit-scrollbar {
	display: none;
}

.site-header-mobile-nav__list {
	display: flex;
	width: max-content;
	flex: 0 0 auto;
	min-width: 100%;
	align-items: center;
	justify-content: flex-start;
	gap: 0.5rem;
}

.site-header-mobile-nav__arrow,
.site-header-mobile-nav__button {
	display: inline-flex;
	min-height: 2.125rem;
	align-items: center;
	justify-content: center;
	border: 1px solid rgb(255 255 255 / 0.08);
	background: #111827;
	color: #f8fafc;
	box-shadow: 0 2px 5px rgb(15 23 42 / 0.18);
	transition:
		background-color 0.18s ease,
		border-color 0.18s ease,
		box-shadow 0.18s ease,
		color 0.18s ease,
		transform 0.18s ease;
}

.site-header-mobile-nav__arrow {
	width: 2.125rem;
	flex: 0 0 2.125rem;
	border-radius: 9999px;
	cursor: pointer;
}

.site-header-mobile-nav__arrow :deep(svg) {
	width: 1rem;
	height: 1rem;
}

.site-header-mobile-nav__arrow:dir(rtl) :deep(svg) {
	transform: scaleX(-1);
}

.site-header-mobile-nav__arrow:disabled {
	border-color: transparent;
	background: transparent;
	color: #94a3b8;
	box-shadow: none;
	cursor: default;
}

.site-header-mobile-nav__button {
	flex: none;
	inline-size: max-content;
	min-inline-size: 6.25rem;
	gap: 0.4rem;
	padding: 0.4rem 0.8rem;
	border-radius: 9999px;
	font-size: 0.875rem;
	font-weight: 650;
	line-height: 1.25;
	min-height: 2rem;
	white-space: nowrap;
	cursor: pointer;
}

.site-header-mobile-nav__button > :deep(svg) {
	width: 0.875rem;
	height: 0.875rem;
	flex: 0 0 0.875rem;
}

.site-header-mobile-nav__arrow:not(:disabled):hover,
.site-header-mobile-nav__button:hover,
.site-header-mobile-nav__button[aria-expanded='true'] {
	border-color: rgb(110 231 183 / 0.42);
	background: #1f2937;
	box-shadow: 0 3px 9px rgb(15 23 42 / 0.24);
}

.site-header-mobile-nav__button:focus-visible,
.site-header-mobile-nav__arrow:focus-visible {
	outline: 2px solid #34d399;
	outline-offset: 2px;
}

.site-header-mobile-nav__button--active {
	border-color: rgb(52 211 153 / 0.55);
	background: #172c28;
	color: #6ee7b7;
}

@media (prefers-reduced-motion: reduce) {
	.site-header-mobile-nav__arrow,
	.site-header-mobile-nav__button {
		transition: none;
	}
}

.language-dropdown-layer {
	position: fixed;
	z-index: 1200;
	width: min(24rem, calc(100vw - 1.5rem));
	pointer-events: none;
}

.language-dropdown-surface {
	--language-dropdown-accent-edge: color-mix(
		in srgb,
		var(--tz-site-accent, #059669) 74%,
		transparent
	);
	position: relative;
	display: flex;
	flex-direction: column;
	width: 100%;
	max-height: min(70vh, 34rem);
	overflow: hidden;
	padding: 0.75rem;
	border: 1px solid var(--language-dropdown-accent-edge);
	border-radius: 0.9rem;
	background: #ffffff !important;
	box-shadow:
		0 20px 54px rgba(20, 32, 43, 0.16),
		0 0 0 4px rgba(5, 150, 105, 0.08);
	pointer-events: auto;
}

.language-dropdown-header {
	display: none;
}

.language-dropdown-header__title {
	margin: 0;
	color: var(--tz-text-primary);
	font-size: 1rem;
	font-weight: 800;
	line-height: 1.2;
}

.language-dropdown-header__close {
	flex: 0 0 auto;
}

.language-dropdown-options {
	display: grid;
	grid-template-columns: repeat(2, minmax(0, 1fr));
	gap: 0.5rem;
	min-height: 0;
	overflow-y: auto;
	scrollbar-width: thin;
}

.language-dropdown-surface::after {
	position: absolute;
	top: -0.5rem;
	left: var(--language-dropdown-arrow-left, 50%);
	width: 1rem;
	height: 1rem;
	border-top: 1px solid var(--language-dropdown-accent-edge);
	border-left: 1px solid var(--language-dropdown-accent-edge);
	background: #ffffff;
	content: "";
	transform: translateX(-50%) rotate(45deg);
}

.language-dropdown-options > [role='option'] {
	position: relative;
	z-index: 1;
	min-height: 2.75rem;
	border: 0 !important;
	border-radius: 0.75rem;
	background: #f4f7f8;
	color: var(--tz-text-primary);
	font-size: 14px;
	font-weight: 700;
	line-height: 1.25;
	padding: 0.6rem 0.65rem !important;
}

.language-dropdown-options > [role='option']:hover,
.language-dropdown-options > [role='option']:focus-visible,
.language-dropdown-options > [role='option'][aria-selected='true'] {
	background: var(--tz-surface-muted, #e7edef);
	color: var(--tz-text-primary);
}

@media (max-width: 1279px) {
	.language-dropdown-layer {
		top: calc(var(--site-header-mobile-topbar-bottom, var(--tz-site-header-mobile-topbar-height)) + 1px);
		right: 1px;
		bottom: max(1px, var(--tz-safe-area-bottom, 0px));
		left: 1px;
		width: auto;
		background: transparent;
		display: flex;
		align-items: stretch;
		pointer-events: none;
	}

	.language-dropdown-surface {
		width: 100% !important;
		height: 100% !important;
		max-height: none !important;
		padding: 0.75rem !important;
		border-radius: 1rem !important;
		background: #ffffff !important;
		box-shadow: 0 18px 42px rgba(20, 32, 43, 0.16);
		pointer-events: auto;
	}

	.language-dropdown-header {
		display: flex;
		min-height: 2.75rem;
		align-items: center;
		justify-content: space-between;
		gap: 0.75rem;
		padding: 0 0.25rem 0.75rem;
	}

	.language-dropdown-options {
		flex: 1 1 auto;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		row-gap: 0.375rem;
		column-gap: 0.5rem;
		align-content: start;
		padding: 0.125rem;
	}

	.language-dropdown-surface::after {
		display: none;
	}

	.language-dropdown-options > [role='option'] {
		min-height: 2.5rem;
		padding-block: 0.5rem !important;
	}
}

.site-header-breadcrumb-row {
	display: flex;
	width: 100%;
	min-width: 0;
	align-items: center;
	background: #f7f9fa;
	border-top: 1px solid rgba(20, 32, 43, 0.1);
	border-bottom: 1px solid rgba(20, 32, 43, 0.1);
	overflow: visible;
	scrollbar-width: none;
}

.site-header-breadcrumb-row::-webkit-scrollbar {
	display: none;
}

.site-header-breadcrumb-list {
	display: flex;
	width: max-content;
	min-width: 100%;
	flex: 0 0 auto;
	flex-wrap: nowrap;
	align-items: center;
	justify-content: center;
	padding: 0.32rem 0.75rem 0.38rem;
	white-space: nowrap;
}

.site-header-breadcrumb-item {
	flex: 0 0 auto;
	min-width: 0;
	white-space: nowrap;
}

.site-header-breadcrumb-separator {
	display: inline-flex;
	flex: 0 0 auto;
	align-items: center;
	justify-content: center;
	min-width: 0.42rem;
}

.breadcrumb-subnav-trigger {
	display: inline-flex;
	max-width: min(46vw, 220px);
	align-items: center;
	gap: 0.2rem;
	border: 0;
	border-radius: 9999px;
	background: transparent;
	padding: 0;
	color: var(--tz-text-secondary);
	font: inherit;
	font-weight: 650;
	line-height: inherit;
	cursor: pointer;
	transition: color 0.18s ease;
}

.breadcrumb-subnav-trigger:hover,
.breadcrumb-subnav-trigger:focus-visible,
.breadcrumb-subnav-trigger--open {
	color: var(--tz-text-primary);
}

.breadcrumb-subnav-trigger:focus-visible {
	outline: 1px solid rgba(5, 150, 105, 0.72);
	outline-offset: 0.18rem;
}

.breadcrumb-subnav-trigger span {
	min-width: 0;
	overflow: hidden;
	text-overflow: ellipsis;
	white-space: nowrap;
}

.breadcrumb-subnav-trigger__icon {
	width: 0.82rem;
	height: 0.82rem;
	min-width: 0.82rem;
	min-height: 0.82rem;
	display: block;
	flex: 0 0 0.82rem;
	color: #059669;
	transition: transform 0.18s ease;
}

.breadcrumb-subnav-pulse-dot {
	width: 0.44rem;
	height: 0.44rem;
	flex: 0 0 auto;
	border-radius: 9999px;
	background: #059669;
	box-shadow:
		0 0 0 0 rgba(5, 150, 105, 0.46),
		0 0 10px rgba(5, 150, 105, 0.72);
	animation: breadcrumb-pulse-dot 1.35s ease-in-out infinite;
}

@keyframes breadcrumb-pulse-dot {
	0%,
	100% {
		opacity: 0.58;
		transform: scale(0.86);
		box-shadow:
			0 0 0 0 rgba(5, 150, 105, 0.42),
			0 0 8px rgba(5, 150, 105, 0.56);
	}

	50% {
		opacity: 1;
		transform: scale(1);
		box-shadow:
			0 0 0 5px rgba(5, 150, 105, 0),
			0 0 12px rgba(5, 150, 105, 0.86);
	}
}

.breadcrumb-subnav-trigger--open .breadcrumb-subnav-trigger__icon {
	transform: rotate(180deg);
}

.breadcrumb-subnav-menu {
	position: absolute;
	top: calc(100% + 0.45rem);
	left: 50%;
	z-index: 180;
	display: grid;
	width: min(88vw, 22rem);
	min-width: min(78vw, 16rem);
	max-width: calc(100vw - 2rem);
	max-height: min(58vh, 390px);
	transform: translateX(-50%);
	gap: 0.25rem;
	overflow: auto;
	border: 1px solid var(--tz-border-subtle);
	border-radius: 0.95rem;
	background: var(--tz-card-surface, #111116);
	background-image: none;
	padding: 0.42rem;
	box-shadow:
		0 24px 54px -22px rgba(20, 32, 43, 0.16),
		inset 0 1px 0 rgba(255, 255, 255, 0.8);
}

.breadcrumb-subnav-link {
	display: flex;
	align-items: center;
	justify-content: space-between;
	border-radius: 0.72rem;
	padding: 0.58rem 0.72rem;
	color: var(--tz-text-secondary);
	font-size: 14px;
	font-weight: 700;
	line-height: 1.15;
	text-decoration: none;
	overflow-wrap: anywhere;
	transition:
		background-color 0.18s ease,
		color 0.18s ease,
		transform 0.18s ease;
}

.breadcrumb-subnav-link:hover,
.breadcrumb-subnav-link:focus-visible {
	background: rgba(20, 32, 43, 0.05);
	color: var(--tz-text-primary);
	transform: translateY(-1px);
}

.breadcrumb-subnav-link:focus-visible {
	outline: 1px solid rgba(5, 150, 105, 0.72);
	outline-offset: 0.12rem;
}

.breadcrumb-subnav-link--active,
.breadcrumb-subnav-link--active:hover,
.breadcrumb-subnav-link--active:focus-visible {
	background: rgba(5, 150, 105, 0.24);
	color: var(--tz-text-primary);
}

.breadcrumb-subnav-trigger--mobile {
	max-width: 36vw;
}

.site-header-breadcrumb-row--mobile {
	width: calc(100% + 2rem);
	margin-inline: -1rem;
	overflow-x: auto;
	overflow-y: visible;
}

.site-header-breadcrumb-row--mobile .site-header-breadcrumb-list {
	min-width: max-content;
	justify-content: flex-start;
	padding-inline: max(0.75rem, env(safe-area-inset-left)) max(0.75rem, env(safe-area-inset-right));
}

.breadcrumb-subnav-menu--mobile {
	position: fixed;
	top: var(--breadcrumb-subnav-mobile-top, 8.5rem);
	right: max(0.75rem, env(safe-area-inset-right));
	left: max(0.75rem, env(safe-area-inset-left));
	width: auto;
	min-width: 0;
	max-width: none;
	max-height: min(50vh, 360px);
	transform: none;
}

@media (max-width: 1279px) {
	.site-header-root {
		height: var(--tz-site-header-mobile-stack-height);
		max-height: var(--tz-site-header-mobile-stack-height);
	}

	.site-header-surface {
		padding: 0 !important;
	}

	.site-header-language-trigger {
		height: var(--site-header-action-height);
		min-width: 0;
		gap: 0.36rem !important;
		padding-inline: 0.3rem !important;
	}

	.site-header-language-label--mobile {
		display: none;
	}

	.site-header-search-trigger {
		margin: 0 !important;
	}

	.site-header-search-trigger__icon {
		margin-right: 0;
	}

	.site-header-search-hint--mobile {
		display: none !important;
		animation: none !important;
	}

	.site-header-language-wrapper {
		margin: 0;
	}

	.site-header-membership-trigger {
		margin-left: 0;
	}

	.site-header-mobile-nav {
		padding-inline: 0.5rem;
	}

	.site-header-mobile-surface {
		width: 100%;
		margin: 0;
		padding-right: 0;
		padding-left: 0;
		padding-top: 0;
		height: var(--tz-site-header-mobile-topbar-height);
		min-height: var(--tz-site-header-mobile-topbar-height);
		box-sizing: border-box;
		background: var(--tz-surface-subtle);
		border-bottom: 0;
		box-shadow: none;
	}

	.site-header-mobile-topbar {
		--site-header-action-height: 2.75rem;
		--site-header-action-icon-size: 1.5rem;
		height: var(--tz-site-header-mobile-topbar-height);
		min-height: var(--tz-site-header-mobile-topbar-height);
		box-sizing: border-box;
		padding-right: 0;
		padding-left: 0;
		padding-top: 0;
		padding-bottom: 0;
		border-bottom: 0;
	}

	.site-header-brand--mobile {
		--tz-image-loading-surface: transparent;
		background: transparent !important;
	}

	.site-header-brand--mobile :deep(.tz-storefront-image),
	.site-header-brand--mobile .site-header-brand__image {
		width: 48px;
		height: 48px;
		max-width: 48px;
		max-height: 48px;
		background: transparent !important;
		object-fit: contain;
	}

	.site-header-actions--mobile .site-header-action-button,
	.site-header-actions--mobile .site-header-language-trigger,
	.site-header-actions--mobile .site-header-search-trigger {
		color: var(--tz-text-primary) !important;
	}

	.site-header-actions--mobile .site-header-action-button:hover,
	.site-header-actions--mobile .site-header-action-button:focus-visible,
	.site-header-actions--mobile .site-header-action-button[aria-expanded='true'],
	.site-header-actions--mobile .site-header-language-trigger:hover,
	.site-header-actions--mobile .site-header-language-trigger:focus-visible,
	.site-header-actions--mobile .site-header-language-trigger[aria-expanded='true'],
	.site-header-actions--mobile .site-header-search-trigger:hover,
	.site-header-actions--mobile .site-header-search-trigger:focus-visible {
		color: var(--tz-text-primary) !important;
	}

	.site-header-mobile-nav-row {
		--site-header-mobile-nav-inline-padding: 0px;
		width: 100%;
		margin: 0;
		padding-right: var(--site-header-mobile-nav-inline-padding);
		padding-left: var(--site-header-mobile-nav-inline-padding);
		height: var(--tz-site-header-mobile-nav-height);
		min-height: var(--tz-site-header-mobile-nav-height);
		box-sizing: border-box;
		background: var(--tz-mobile-bottom-chrome-surface);
		border-top: 0;
		border-bottom: 1px solid var(--tz-mobile-chrome-edge-border);
	}

	.site-header-breadcrumb-row--mobile {
		width: 100%;
		height: var(--tz-site-header-mobile-breadcrumb-height);
		min-height: var(--tz-site-header-mobile-breadcrumb-height);
		margin-inline: 0;
		align-items: stretch;
    background: var(--tz-mobile-top-chrome-surface);
		border-top: 0;
		border-bottom: 1px solid var(--tz-mobile-chrome-edge-border);
	}

	.site-header-breadcrumb-row--mobile .site-header-breadcrumb-list {
		--site-header-mobile-breadcrumb-inline-padding: 0.75rem;
		height: 100%;
		min-height: 0;
		padding-top: 0;
		padding-bottom: 0;
		padding-inline: max(var(--site-header-mobile-breadcrumb-inline-padding), env(safe-area-inset-left)) max(var(--site-header-mobile-breadcrumb-inline-padding), env(safe-area-inset-right));
		color: var(--tz-text-secondary);
	}

	.breadcrumb-subnav-trigger--mobile {
		color: var(--tz-text-secondary);
	}

	.breadcrumb-subnav-trigger--mobile:hover,
	.breadcrumb-subnav-trigger--mobile:focus-visible,
	.breadcrumb-subnav-trigger--mobile.breadcrumb-subnav-trigger--open {
		color: var(--tz-text-primary);
	}

}

/* iPad / small tablets: prevent desktop language switcher from overflowing header pill */
@media (min-width: 768px) and (max-width: 1100px) {
	.site-header-root {
		width: 100%;
	}

	.desktop-header-grid {
		display: grid !important;
		grid-template-columns: 168px minmax(0, 1fr) 152px;
		gap: 0.5rem;
		align-items: center;
	}

	.desktop-header-grid > :first-child {
		min-width: 0;
	}

	.desktop-header-grid > nav {
		position: static;
		min-width: 0;
		width: 100%;
		transform: none;
		justify-content: space-between;
		gap: 0;
	}

	.site-header-menu-laser {
		flex: 1 1 0;
		min-width: 0;
		padding-inline: 0.35rem;
	}

	.desktop-lang-switcher {
		width: 106px;
		padding-inline: 0.5rem;
	}
}

/* tablet-768: 768x1024 等宽度段，限制 SiteHeader 高度为 130px */
@media (min-width: 768px) and (max-width: 819px) {
	.site-header-root {
		max-height: 130px;
	}
}

/* LeverAndPoint 弹窗使用的自下而上滑入动画（与 CartDrawer/QuickBuy/Wishlist 保持一致） */
.slide-up-enter-active,
.slide-up-leave-active {
	transition: transform 0.3s ease-out, opacity 0.3s ease-out;
}

.slide-up-enter-from,
.slide-up-leave-to {
	transform: translateY(100%);
	opacity: 0;
}

.slide-up-enter-to,
.slide-up-leave-from {
	transform: translateY(0%);
	opacity: 1;
}

@media (max-width: 1279px) {
	.leverandpoint-modal-shell {
		height: min(95vh, calc(var(--tz-mobile-safe-viewport-height, 100vh) - 16px));
		max-height: min(95vh, calc(var(--tz-mobile-safe-viewport-height, 100vh) - 16px));
	}

	@supports (height: 100svh) {
		.leverandpoint-modal-shell {
			height: min(95svh, calc(var(--tz-mobile-safe-viewport-height, 100svh) - 16px));
			max-height: min(95svh, calc(var(--tz-mobile-safe-viewport-height, 100svh) - 16px));
		}
	}

	@supports (height: 100dvh) {
		.leverandpoint-modal-shell {
			height: min(95dvh, calc(var(--tz-mobile-safe-viewport-height, 100dvh) - 16px));
			max-height: min(95dvh, calc(var(--tz-mobile-safe-viewport-height, 100dvh) - 16px));
		}
	}
}

/* tablet-820: 820x1180 等宽度段，限制 SiteHeader 高度为 130px */
@media (min-width: 820px) and (max-width: 1023px) {
	.site-header-root {
		max-height: 130px;
	}
}

/* Light storefront chrome: keep the brand green for active states and focus. */
:global(.tz-light-theme) .site-header-surface {
	background: #ffffff;
	color: var(--tz-text-primary);
}

:global(.tz-light-theme) .site-header-mainbar {
    background: var(--tz-input-surface) !important;
	border-bottom: 1px solid rgba(20, 32, 43, 0.12);
	box-shadow: 0 12px 28px -16px rgba(20, 32, 43, 0.26) !important;
}

:global(.tz-light-theme) .site-header-action-button,
:global(.tz-light-theme) .site-header-language-trigger,
:global(.tz-light-theme) .site-header-menu-laser {
	color: var(--tz-text-secondary);
}

:global(.tz-light-theme) .site-header-action-button:hover,
:global(.tz-light-theme) .site-header-action-button:focus-visible,
:global(.tz-light-theme) .site-header-action-button[aria-expanded='true'],
:global(.tz-light-theme) .site-header-language-trigger:hover,
:global(.tz-light-theme) .site-header-language-trigger:focus-visible,
:global(.tz-light-theme) .site-header-language-trigger[aria-expanded='true'],
:global(.tz-light-theme) .site-header-menu-laser:hover,
:global(.tz-light-theme) .site-header-menu-laser:focus-visible,
:global(.tz-light-theme) .site-header-menu-laser[aria-expanded='true'] {
	color: var(--tz-text-primary);
}

:global(.tz-light-theme) .site-header-mobile-nav-row {
    background: var(--tz-mobile-bottom-chrome-surface);
	border-bottom-color: var(--tz-mobile-chrome-edge-border);
}

:global(.tz-light-theme) .site-header-mobile-nav__button {
	color: #f8fafc;
}

:global(.tz-light-theme) .site-header-mobile-nav__button:hover,
:global(.tz-light-theme) .site-header-mobile-nav__button:focus-visible,
:global(.tz-light-theme) .site-header-mobile-nav__button[aria-expanded='true'] {
	color: #f8fafc;
}

:global(.tz-light-theme) .site-header-mobile-nav__button--active {
	border-color: rgb(52 211 153 / 0.55);
	background: #172c28;
	color: #6ee7b7;
}

:global(.tz-light-theme) .site-header-breadcrumb-row,
:global(.tz-light-theme) .site-header-breadcrumb-row--mobile {
	background: #f7f9fa;
	border-color: rgba(20, 32, 43, 0.1);
}

:global(.tz-light-theme) .language-dropdown-surface,
:global(.tz-light-theme) .breadcrumb-subnav-menu {
	background: #ffffff !important;
	border-color: rgba(20, 32, 43, 0.12);
	box-shadow: 0 18px 42px rgba(20, 32, 43, 0.16);
}

:global(.tz-light-theme) .breadcrumb-subnav-link {
	color: var(--tz-text-secondary);
}

:global(.tz-light-theme) .breadcrumb-subnav-link:hover,
:global(.tz-light-theme) .breadcrumb-subnav-link:focus-visible {
	background: #f1f4f6;
	color: var(--tz-text-primary);
}

</style>
