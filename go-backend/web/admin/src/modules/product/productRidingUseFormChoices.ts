export const productRidingUseFormChoices = [
  { value: 'road', label: '公路骑行' },
  { value: 'gravel', label: 'Gravel 碎石骑行' },
  { value: 'cyclocross', label: '公路越野 CX' },
  { value: 'cross-country', label: '山地越野 XC' },
  { value: 'trail', label: '山地林道 Trail' },
  { value: 'enduro', label: '山地耐力 Enduro' },
  { value: 'downhill', label: '山地下坡 DH' },
  { value: 'triathlon-time-trial', label: '铁人三项 / 计时赛' },
  { value: 'touring-bikepacking', label: '旅行 / Bikepacking' },
  { value: 'urban-commuting', label: '城市通勤' },
] as const

export type ProductRidingUseKey = typeof productRidingUseFormChoices[number]['value']
