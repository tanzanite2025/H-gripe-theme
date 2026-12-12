const productRidingUseDisplayNames: Record<string, [string, string]> = {
  road: ['公路骑行', 'Road'], gravel: ['Gravel 碎石骑行', 'Gravel'], cyclocross: ['公路越野 CX', 'Cyclocross'],
  'cross-country': ['山地越野 XC', 'Cross-country'], trail: ['山地林道 Trail', 'Trail'],
  'all-mountain': ['山地全能 AM', 'All-mountain'], enduro: ['山地耐力 Enduro', 'Enduro'],
  downhill: ['山地下坡 DH', 'Downhill'], 'triathlon-time-trial': ['铁人三项 / 计时赛', 'Triathlon / time trial'],
  track: ['场地骑行', 'Track cycling'], snow: ['雪地骑行', 'Snow cycling'], 'fat-bike': ['胖胎骑行', 'Fat biking'],
  bmx: ['BMX 小轮车', 'BMX'], 'dirt-jump': ['土坡跳跃', 'Dirt jumping'], trials: ['攀爬 / 竞速攀爬', 'Trials'],
  'touring-bikepacking': ['旅行 / Bikepacking', 'Touring / bikepacking'], 'urban-commuting': ['城市通勤', 'Urban / commuting'],
  'folding-bike': ['折叠车骑行', 'Folding bike'],
}

export function getProductRidingUseDisplayLabel(ridingUseKey: string, locale: string): string {
  return productRidingUseDisplayNames[ridingUseKey]?.[locale === 'zh_cn' ? 0 : 1] || ridingUseKey
}
