const productRidingUseDisplayNames: Record<string, [string, string]> = {
  road: ['公路骑行', 'Road'], gravel: ['Gravel 碎石骑行', 'Gravel'], cyclocross: ['公路越野 CX', 'Cyclocross'],
  'cross-country': ['山地越野 XC', 'Cross-country'], trail: ['山地林道 Trail', 'Trail'], enduro: ['山地耐力 Enduro', 'Enduro'],
  downhill: ['山地下坡 DH', 'Downhill'], 'triathlon-time-trial': ['铁人三项 / 计时赛', 'Triathlon / time trial'],
  'touring-bikepacking': ['旅行 / Bikepacking', 'Touring / bikepacking'], 'urban-commuting': ['城市通勤', 'Urban / commuting'],
}

export function getProductRidingUseDisplayLabel(ridingUseKey: string, locale: string): string {
  return productRidingUseDisplayNames[ridingUseKey]?.[locale === 'zh_cn' ? 0 : 1] || ridingUseKey
}
