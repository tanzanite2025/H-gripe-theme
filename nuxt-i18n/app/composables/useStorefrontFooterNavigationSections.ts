import { computed } from 'vue'
import { useRouter } from '#imports'
import type { FooterLink, FooterSection } from '~/utils/footerMenus'
import {
  createFooterMenusFromRoutes,
  createFooterShopLinksFromProductCategories,
  isFooterLink,
} from '~/utils/footerMenus'
import { useProductCategories } from '~/composables/useProductCategories'

export const useStorefrontFooterNavigationSections = () => {
  const router = useRouter()
  const {
    tree: productCategoryTree,
    loadCategories: loadProductCategories,
  } = useProductCategories()

  const shopCategoryLinks = computed(() => (
    createFooterShopLinksFromProductCategories(productCategoryTree.value)
  ))
  const footerSections = computed<FooterSection[]>(() => (
    createFooterMenusFromRoutes(router.getRoutes(), {
      shopLinks: shopCategoryLinks.value,
    })
  ))
  const siteOverviewLinks = computed<FooterLink[]>(() => {
    const links = footerSections.value.find(section => section.id === 'siteOverview')?.links || []
    return links.filter(isFooterLink)
  })
  const siteOverviewSection = computed(() => (
    footerSections.value.find(section => section.id === 'siteOverview') || null
  ))
  const routeMenuSections = computed<FooterSection[]>(() => (
    footerSections.value.filter(section => section.id !== 'siteOverview')
  ))
  const allFooterNavigationSections = computed<FooterSection[]>(() => ([
    ...(siteOverviewSection.value
      ? [{ ...siteOverviewSection.value, links: siteOverviewLinks.value }]
      : []),
    ...routeMenuSections.value,
  ]))

  return {
    allFooterNavigationSections,
    siteOverviewLinks,
    routeMenuSections,
    loadProductCategories,
  }
}
