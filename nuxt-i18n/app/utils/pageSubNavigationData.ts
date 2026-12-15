export interface PageSubNavigationTab {
  id: string
  label?: string
  labelKey?: string
  fallback?: string
  description?: string
  descriptionKey?: string
  pageTitle?: string
  pageTitleKey?: string
  pageIntro?: string
  pageIntroKey?: string
  seoTitle?: string
  seoTitleKey?: string
  seoDescription?: string
  seoDescriptionKey?: string
  feedbackThreadKey?: string
  feedbackTitle?: string
  feedbackTitleKey?: string
  feedbackSubtitle?: string
  feedbackSubtitleKey?: string
  to?: string
}

export interface PageSubNavigationEntry {
  /**
   * Canonical page route that owns the tabs.
   * Child route paths are generated from tab ids unless a tab provides its own `to`.
   */
  path: string
  tabs: readonly PageSubNavigationTab[]
  feedbackOnLandingPage?: boolean
}

export type PageSubNavigationChild = PageSubNavigationTab & {
  to: string
}

export type PageSubNavigationPathMatchMode = 'exact' | 'nested'

export interface PageSubNavigationTabFromPathOptions {
  localeCodes?: string[]
  match?: PageSubNavigationPathMatchMode
}

export const tireGuideTabs = [
  {
    id: 'how-to-choose-tire',
    labelKey: 'guidesTireSelectionGuide.title',
    fallback: 'How to choose a tire',
    descriptionKey: 'guidesTireSelectionGuide.title',
    description: 'How to choose a tire',
    to: '/guides/tireguides/how-to-choose-tire',
    feedbackThreadKey: 'guides-tireguides',
    feedbackTitleKey: 'guidesTireguides.feedbackTitle',
  },
  {
    id: 'tire-frame-clearance',
    labelKey: 'nav.guideTabs.tireFrameClearance',
    fallback: 'Tire and frame clearance',
    descriptionKey: 'guidesTireguides.tabs.tireFrameClearance.description',
    description: 'Check tire dimensions against frame, fork, and stay clearance.',
    feedbackThreadKey: 'guides-tireguides',
    feedbackTitleKey: 'guidesTireguides.feedbackTitle',
  },
  {
    id: 'schwalbe-tire-circumference',
    labelKey: 'nav.guideTabs.schwalbeCircumference',
    fallback: 'Schwalbe tire circumference',
    descriptionKey: 'guidesTireguides.tabs.schwalbeCircumference.description',
    description: 'Reference circumference values for Schwalbe bicycle tire sizes.',
    feedbackThreadKey: 'guides-tireguides',
    feedbackTitleKey: 'guidesTireguides.feedbackTitle',
  },
  {
    id: 'tubeless',
    labelKey: 'nav.guideTabs.tubeless',
    fallback: 'Tubeless tires & installation',
    descriptionKey: 'guidesTireguides.tabs.tubeless.description',
    description: 'Tubeless compatibility, setup, and step-by-step installation in one guide.',
    feedbackThreadKey: 'guides-tireguides',
    feedbackTitleKey: 'guidesTireguides.feedbackTitle',
  },
] as const satisfies readonly PageSubNavigationTab[]

// Migrated tools can still use their guide metadata namespace while they retain
// their standalone SEO implementation; they are not virtual guide tabs.
export type TireGuideTabId = (typeof tireGuideTabs)[number]['id'] | 'tire-pressure' | 'choose-inner-tube' | 'tire-size-markings'

export const wheelsetBuyerTabs = [
  {
    id: 'overview',
    labelKey: 'nav.guideTabs.overview',
    fallback: 'Buying overview',
    descriptionKey: 'guidesWheelsetBuyers.tabs.overview.description',
    description: 'Start here for the wheelset buying path and key checks.',
    feedbackThreadKey: 'guides-wheelset-buyers',
    feedbackTitleKey: 'guidesWheelsetBuyers.feedbackTitle',
  },
  {
    id: 'safety-instructions',
    labelKey: 'nav.guideTabs.safetyInstructions',
    fallback: 'Safety instructions',
    descriptionKey: 'guidesWheelsetBuyers.tabs.safetyInstructions.description',
    description: 'Core safety checks before riding and servicing.',
    feedbackThreadKey: 'guides-wheelset-buyers',
    feedbackTitleKey: 'guidesWheelsetBuyers.feedbackTitle',
  },
  {
    id: 'sample-assembly',
    labelKey: 'nav.guideTabs.sampleAssembly',
    fallback: 'Wheel building & custom builds',
    descriptionKey: 'guidesWheelsetBuyers.tabs.sampleAssembly.description',
    description: 'Wheel building service, custom builds, replacement wheels, parts, and fees.',
    feedbackThreadKey: 'guides-wheelset-buyers',
    feedbackTitleKey: 'guidesWheelsetBuyers.feedbackTitle',
  },
  {
    id: 'appearance-logo',
    labelKey: 'nav.guideTabs.appearanceLogo',
    fallback: 'Appearance Logo',
    descriptionKey: 'guidesWheelsetBuyers.tabs.appearanceLogo.description',
    description: 'Decal, finish, and logo customization notes.',
    feedbackThreadKey: 'guides-wheelset-buyers',
    feedbackTitleKey: 'guidesWheelsetBuyers.feedbackTitle',
  },
] as const satisfies readonly PageSubNavigationTab[]

export type WheelsetBuyerTabId = (typeof wheelsetBuyerTabs)[number]['id']

export const companyAboutTabs = [
  {
    id: 'factory',
    labelKey: 'company.aboutTabs.factory.label',
    fallback: 'Factory',
    descriptionKey: 'company.aboutTabs.factory.description',
    description: 'Production scale, workshop flow, and factory context.',
    feedbackThreadKey: 'company-about-factory',
    feedbackTitleKey: 'feedback.defaultTitle',
    feedbackSubtitleKey: 'feedback.defaultSubtitle',
    pageTitleKey: 'company.aboutTabs.factory.label',
  },
  {
    id: 'appearance',
    labelKey: 'company.aboutTabs.appearance.label',
    fallback: 'Appearance',
    descriptionKey: 'company.aboutTabs.appearance.description',
    description: 'Brand visuals, finishes, decals, and surface details.',
    feedbackThreadKey: 'company-about-appearance',
    feedbackTitleKey: 'feedback.defaultTitle',
    feedbackSubtitleKey: 'feedback.defaultSubtitle',
    pageTitleKey: 'company.aboutTabs.appearance.label',
  },
  {
    id: 'hole-patterns',
    labelKey: 'company.aboutTabs.holePatterns.label',
    fallback: 'Hole Patterns',
    descriptionKey: 'company.aboutTabs.holePatterns.description',
    description: 'Drilling layouts for rim, spoke, and hub matching.',
    feedbackThreadKey: 'company-about-hole-patterns',
    feedbackTitleKey: 'feedback.defaultTitle',
    feedbackSubtitleKey: 'feedback.defaultSubtitle',
    pageTitleKey: 'company.aboutTabs.holePatterns.label',
  },
] as const satisfies readonly PageSubNavigationTab[]

export type CompanyAboutTabId = (typeof companyAboutTabs)[number]['id']

export const warrantyTabs = [
  {
    id: 'damaged-lost',
    labelKey: 'supportWarranty.tabs.damagedLost.label',
    fallback: 'Damaged or Lost Goods',
    descriptionKey: 'supportWarranty.tabs.damagedLost.description',
    description: 'What to do when goods arrive damaged or missing.',
  },
  {
    id: 'warranty',
    labelKey: 'supportWarranty.tabs.warranty.label',
    fallback: 'Warranty',
    descriptionKey: 'supportWarranty.tabs.warranty.description',
    description: 'Coverage scope, duration, and claim basics.',
  },
  {
    id: 'accidental-damage',
    labelKey: 'supportWarranty.tabs.accidentalDamage.label',
    fallback: 'Accidental Damage',
    descriptionKey: 'supportWarranty.tabs.accidentalDamage.description',
    description: 'Support for accidental riding or handling damage.',
  },
  {
    id: 'submit-warranty',
    labelKey: 'supportWarranty.tabs.submitWarranty.label',
    fallback: 'Submit Warranty',
    descriptionKey: 'supportWarranty.tabs.submitWarranty.description',
    description: 'Submit documents and start a warranty request.',
  },
] as const satisfies readonly PageSubNavigationTab[]

export type WarrantyTabId = (typeof warrantyTabs)[number]['id']

export const membershipAndPointsTabs = [
  {
    id: 'myinfo',
    labelKey: 'member.tabs.myInfo',
    fallback: 'My info',
    description: 'Account profile, benefits, and member details.',
    pageTitleKey: 'resourcesMembershipMyInfo.title',
    pageTitle: 'My Membership Info',
    pageIntroKey: 'resourcesMembershipMyInfo.intro',
    pageIntro: 'View your profile, membership level, points balance, coupons, and warranty tools.',
    seoTitleKey: 'resourcesMembershipMyInfo.seoTitle',
    seoTitle: 'My Membership Info - Points and Benefits',
    seoDescriptionKey: 'resourcesMembershipMyInfo.seoDescription',
    seoDescription: 'View your member profile, loyalty level, points balance, coupons, and warranty tools.',
    feedbackThreadKey: 'membership-myinfo',
    feedbackTitleKey: 'resourcesMembershipMyInfo.feedbackTitle',
    feedbackTitle: 'Share your feedback about your membership info',
    feedbackSubtitleKey: 'resourcesMembershipMyInfo.feedbackSubtitle',
    feedbackSubtitle: 'Tell us whether account details, benefits, coupons, or warranty tools are clear.',
  },
  {
    id: 'levers',
    labelKey: 'member.tabs.levers',
    fallback: 'Levers',
    description: 'Reward levels, points rules, and upgrade status.',
    pageTitleKey: 'resourcesMembershipLevers.title',
    pageTitle: 'Membership Levels and Point Rules',
    pageIntroKey: 'resourcesMembershipLevers.intro',
    pageIntro: 'Review member tiers, earning rules, referral rewards, and check-in rules.',
    seoTitleKey: 'resourcesMembershipLevers.seoTitle',
    seoTitle: 'Membership Levels and Point Rules',
    seoDescriptionKey: 'resourcesMembershipLevers.seoDescription',
    seoDescription: 'Review membership levels, points earning rules, referral rewards, and daily check-in rewards.',
    feedbackThreadKey: 'membership-levers',
    feedbackTitleKey: 'resourcesMembershipLevers.feedbackTitle',
    feedbackTitle: 'Share your feedback about membership levels and points',
    feedbackSubtitleKey: 'resourcesMembershipLevers.feedbackSubtitle',
    feedbackSubtitle: 'Tell us whether tier rules, earning rules, referral rewards, or check-in details are clear.',
  },
  {
    id: 'referral',
    labelKey: 'member.tabs.referral',
    fallback: 'Referral code',
    description: 'Your referral code, sharing link, and referral activity.',
    pageTitleKey: 'resourcesMembershipReferral.title',
    pageTitle: 'Referral Code and Rewards',
    pageIntroKey: 'resourcesMembershipReferral.intro',
    pageIntro: 'View your automatically generated referral code and share it with friends. Registration points are added to the same points balance as every other loyalty point.',
    seoTitleKey: 'resourcesMembershipReferral.seoTitle',
    seoTitle: 'Referral Code and Rewards - Membership Points',
    seoDescriptionKey: 'resourcesMembershipReferral.seoDescription',
    seoDescription: 'View your referral code, share link, and referral activity from the membership and points center.',
    feedbackThreadKey: 'membership-referral',
    feedbackTitleKey: 'resourcesMembershipReferral.feedbackTitle',
    feedbackTitle: 'Share your feedback about referral rewards',
    feedbackSubtitleKey: 'resourcesMembershipReferral.feedbackSubtitle',
    feedbackSubtitle: 'Tell us whether your referral code, sharing link, and points rules are clear.',
  },
] as const satisfies readonly PageSubNavigationTab[]

export type MembershipTabId = (typeof membershipAndPointsTabs)[number]['id']

export const pictureWarehouseTabs = [
  {
    id: 'riders',
    labelKey: 'resourcesPictureWarehouseRiders.navLabel',
    fallback: 'Rider photos',
    descriptionKey: 'resourcesPictureWarehouseRiders.navDescription',
    description: 'Customer and rider photo references.',
  },
  {
    id: 'brand',
    labelKey: 'resourcesPictureWarehouseBrand.navLabel',
    fallback: 'Brand photos',
    descriptionKey: 'resourcesPictureWarehouseBrand.navDescription',
    description: 'Product and brand image library.',
  },
] as const satisfies readonly PageSubNavigationTab[]

export type PictureWarehouseTabId = (typeof pictureWarehouseTabs)[number]['id']

/**
 * Navigation for pages whose child routes are virtual tabs generated by Nuxt.
 * Real child page directories are discovered separately by pageSubNavigation.ts.
 */
export const virtualPageSubNavigationEntries = [
  { path: '/guides/tireguides', tabs: tireGuideTabs, feedbackOnLandingPage: false },
  { path: '/guides/wheelset-buyers', tabs: wheelsetBuyerTabs, feedbackOnLandingPage: false },
  { path: '/company/about', tabs: companyAboutTabs },
  { path: '/support/warranty', tabs: warrantyTabs },
  { path: '/resources/membershipandpoints', tabs: membershipAndPointsTabs },
  { path: '/resources/picture-warehouse', tabs: pictureWarehouseTabs },
] as const satisfies readonly PageSubNavigationEntry[]
