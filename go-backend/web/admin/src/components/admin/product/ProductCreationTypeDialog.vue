<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent size="xl" class="grid-rows-[auto_minmax(0,1fr)_auto] overflow-hidden">
      <DialogHeader>
        <DialogTitle>选择商品类型</DialogTitle>
        <DialogDescription>先选择要创建的商品类型，随后会打开对应的商品编辑窗口。</DialogDescription>
      </DialogHeader>

      <RadioGroup v-model="selectedType" class="grid min-h-0 grid-cols-1 gap-3 overflow-y-auto py-2 sm:grid-cols-2 lg:grid-cols-3">
        <label
          v-for="option in options"
          :key="option.value"
          class="flex cursor-pointer items-start gap-3 rounded-lg border p-4 transition-colors hover:border-primary/60"
          :class="selectedType === option.value ? 'border-primary bg-primary/5' : 'border-border'"
        >
          <RadioGroupItem class="mt-0.5" :value="option.value" />
          <span class="min-w-0">
            <span class="block text-sm font-semibold text-foreground">{{ option.title }}</span>
            <span class="mt-1 block text-[14px] leading-5 text-muted-foreground">{{ option.description }}</span>
          </span>
        </label>
      </RadioGroup>

      <DialogFooter>
        <Button type="button" variant="outline" @click="emit('update:open', false)">取消</Button>
        <Button type="button" :disabled="!selectedType" @click="handleContinueProductCreation">继续</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'

export type ProductCreationType = 'standard' | 'spoke' | 'spoke-nipple' | 'spoke-repair-kit' | 'carbon-rim' | 'carbon-spoke' | 'bicycle-tire' | 'wheelset' | 'hub'

const props = withDefaults(defineProps<{
  open?: boolean
  defaultType?: ProductCreationType
}>(), {
  open: false,
  defaultType: 'standard'
})

const emit = defineEmits<{
  (event: 'update:open', value: boolean): void
  (event: 'continue', value: ProductCreationType): void
}>()

const options: Array<{ value: ProductCreationType; title: string; description: string }> = [
  { value: 'bicycle-tire', title: '自行车外胎', description: '按外胎专用规格新建商品；制造商资料缺失的字段可以留空。' },
  { value: 'spoke', title: '自行车辐条', description: '按辐条专用产品规格新建；型号必填，其它技术资料可留空。' },
  { value: 'spoke-nipple', title: '自行车辐条帽', description: '按辐条帽专用产品规格新建；型号必填，其它制造商资料可留空。' },
  { value: 'wheelset', title: '碳纤维轮组', description: '分别填写前后轮的产品级规格；没有可靠资料的可选字段可以留空。' },
  { value: 'hub', title: '自行车花鼓', description: '同一系列下，每个销售 SKU 独立选择前花鼓、后花鼓或套装，并从共享目录选择轴接口规格。' },
  { value: 'carbon-spoke', title: '碳纤维辐条', description: '填写辐条型号、长度、两端接口和单支净重，再维护销售 SKU。' },
  { value: 'carbon-rim', title: '碳纤维车圈', description: '单只碟刹车圈：填写截面规格、孔数与涂装，分别维护各销售 SKU 的价格和库存。' },
  {
    value: 'standard',
    title: '普通商品',
    description: '打开现有的商品编辑窗口，按现有商品流程填写。',
  },
  {
    value: 'spoke-repair-kit',
    title: '辐条修补件',
    description: '打开专用修补件窗口，只维护商品资料、SKU、价格、库存和适配轮组型号。',
  },
]

const selectedType = ref<ProductCreationType>(props.defaultType)

watch(() => props.open, (open) => {
  if (open) selectedType.value = props.defaultType
})

const handleContinueProductCreation = (): void => {
  if (!selectedType.value) return
  emit('continue', selectedType.value)
  emit('update:open', false)
}
</script>
