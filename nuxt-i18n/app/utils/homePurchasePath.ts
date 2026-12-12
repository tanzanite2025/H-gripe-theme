export type HomePurchasePathActionKind = 'route' | 'contact-service' | 'quickbuy-options'

export interface HomePurchasePathQuickBuyAction {
  id: 'direct-select' | 'wheelset-selection-assistant'
  label: string
  icon: string
}

export interface HomePurchasePathCard {
  id: string
  title: string
  description: string
  highlights?: string[]
  quickBuyActions?: HomePurchasePathQuickBuyAction[]
  actionLabel?: string
  icon: string
  kind: HomePurchasePathActionKind
  route?: string
  chatSource?: string
}

export interface HomePurchasePathSection {
  eyebrow: string
  title: string
  cards: HomePurchasePathCard[]
}

export function createHomePurchasePathSection(
  translateHomePurchasePathMessage: (key: string) => string,
): HomePurchasePathSection {
  return {
    eyebrow: translateHomePurchasePathMessage('home.purchasePath.eyebrow'),
    title: translateHomePurchasePathMessage('home.purchasePath.title'),
    cards: [
      {
        id: 'fit-guide',
        title: translateHomePurchasePathMessage('home.purchasePath.cards.fitGuide.title'),
        description: translateHomePurchasePathMessage('home.purchasePath.cards.fitGuide.description'),
        actionLabel: translateHomePurchasePathMessage('home.purchasePath.cards.fitGuide.action'),
        icon: 'lucide:route',
        kind: 'route',
        route: '/guides/wheelset-buyers',
      },
      {
        id: 'talk-to-support',
        title: translateHomePurchasePathMessage('home.purchasePath.cards.contactSupport.title'),
        description: translateHomePurchasePathMessage('home.purchasePath.cards.contactSupport.description'),
        actionLabel: translateHomePurchasePathMessage('home.purchasePath.cards.contactSupport.action'),
        icon: 'lucide:message-circle-more',
        kind: 'contact-service',
      },
      {
        id: 'quickbuy-options',
        title: translateHomePurchasePathMessage('home.purchasePath.cards.quickBuy.title'),
        description: translateHomePurchasePathMessage('home.purchasePath.cards.quickBuy.description'),
        quickBuyActions: [
          {
            id: 'direct-select',
            label: translateHomePurchasePathMessage('home.purchasePath.cards.quickBuy.actions.directSelect'),
            icon: 'lucide:sliders-horizontal',
          },
          {
            id: 'wheelset-selection-assistant',
            label: translateHomePurchasePathMessage('home.purchasePath.cards.quickBuy.actions.findBikeSpecs'),
            icon: 'lucide:circle-help',
          },
        ],
        icon: 'lucide:zap',
        kind: 'quickbuy-options',
      },
    ],
  }
}
