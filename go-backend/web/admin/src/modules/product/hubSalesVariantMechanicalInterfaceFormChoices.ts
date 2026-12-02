export const hubBrakeInterfaceFormChoices = [
  { value: '6_bolt', label: '6 螺栓碟刹' },
  { value: 'center_lock', label: 'Center Lock' },
  { value: 'rim_brake', label: '圈刹' },
  { value: 'no_disc_mount', label: '无碟刹安装座' },
  { value: 'other', label: '其他' },
] as const

export const hubSpokeHeadStyleFormChoices = [
  { value: 'j_bend', label: '弯头 J-bend' },
  { value: 'straight_pull', label: '直拉 Straight-pull' },
  { value: 'other', label: '其他' },
] as const

export const hubSpokeHoleDistributionFormChoices = [
  { value: 'uniform', label: '均匀分布' },
  { value: 'paired', label: '成对分布' },
  { value: '2-to-1', label: '2:1 分布' },
  { value: 'g3', label: 'G3 分布' },
  { value: 'other', label: '其他非均匀分布' },
] as const

export const hubRearDriveInterfaceFormChoices = [
  { value: 'freehub', label: '飞轮塔基' },
  { value: 'freewheel', label: '旋飞' },
  { value: 'fixed', label: '死飞' },
  { value: 'single_speed', label: '单速' },
  { value: 'internal_gear', label: '内变速' },
  { value: 'other', label: '其他' },
] as const
