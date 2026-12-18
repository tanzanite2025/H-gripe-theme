export const productRidingUseFormChoices = [
  { value: 'road', nameZh: '公路骑行', nameEn: 'Road cycling' },
  { value: 'gravel', nameZh: 'Gravel 碎石骑行', nameEn: 'Gravel cycling' },
  { value: 'cyclocross', nameZh: '公路越野 CX', nameEn: 'Cyclocross (CX)' },
  { value: 'cross-country', nameZh: '山地越野 XC', nameEn: 'Cross-country (XC)' },
  { value: 'trail', nameZh: '山地林道 Trail', nameEn: 'Trail riding' },
  { value: 'all-mountain', nameZh: '山地全能 AM', nameEn: 'All-mountain (AM)' },
  { value: 'enduro', nameZh: '山地耐力 Enduro', nameEn: 'Enduro' },
  { value: 'downhill', nameZh: '山地下坡 DH', nameEn: 'Downhill (DH)' },
  { value: 'triathlon-time-trial', nameZh: '铁人三项 / 计时赛', nameEn: 'Triathlon / time trial' },
  { value: 'track', nameZh: '场地骑行', nameEn: 'Track cycling' },
  { value: 'touring-bikepacking', nameZh: '旅行 / Bikepacking', nameEn: 'Touring / bikepacking' },
  { value: 'urban-commuting', nameZh: '城市通勤', nameEn: 'Urban commuting' },
  { value: 'folding-bike', nameZh: '折叠车骑行', nameEn: 'Folding bike' },
  { value: 'snow', nameZh: '雪地骑行', nameEn: 'Snow riding' },
  { value: 'fat-bike', nameZh: '胖胎骑行', nameEn: 'Fat bike' },
  { value: 'bmx', nameZh: 'BMX 小轮车', nameEn: 'BMX' },
  { value: 'dirt-jump', nameZh: '土坡跳跃', nameEn: 'Dirt jumping' },
  { value: 'trials', nameZh: '攀爬 / 竞速攀爬', nameEn: 'Trials / competitive trials' },
] as const

export type ProductRidingUseKey = string
