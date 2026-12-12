export const productRidingUseFormChoices = [
  { value: 'road', label: '公路骑行' },
  { value: 'gravel', label: 'Gravel 碎石骑行' },
  { value: 'cyclocross', label: '公路越野 CX' },
  { value: 'cross-country', label: '山地越野 XC' },
  { value: 'trail', label: '山地林道 Trail' },
  { value: 'all-mountain', label: '山地全能 AM' },
  { value: 'enduro', label: '山地耐力 Enduro' },
  { value: 'downhill', label: '山地下坡 DH' },
  { value: 'triathlon-time-trial', label: '铁人三项 / 计时赛' },
  { value: 'track', label: '场地骑行' },
  { value: 'touring-bikepacking', label: '旅行 / Bikepacking' },
  { value: 'urban-commuting', label: '城市通勤' },
  { value: 'folding-bike', label: '折叠车骑行' },
  { value: 'snow', label: '雪地骑行' },
  { value: 'fat-bike', label: '胖胎骑行' },
  { value: 'bmx', label: 'BMX 小轮车' },
  { value: 'dirt-jump', label: '土坡跳跃' },
  { value: 'trials', label: '攀爬 / 竞速攀爬' },
] as const

export type ProductRidingUseKey = string
