<template>
  <TabsContent value="overview" class="space-y-4">
    <section class="grid gap-4 xl:grid-cols-3">
      <div class="rounded-lg border bg-card p-4 shadow-xs">
        <div class="flex items-start justify-between gap-3">
          <div>
            <h2 class="text-sm font-black tracking-tighter uppercase">当前已接入</h2>
            <p class="mt-1 text-[14px] text-muted-foreground">已把核心配置入口放到独立物流后台里。</p>
          </div>
          <Badge variant="outline" class="border-emerald-200 bg-emerald-50 text-emerald-700">Phase 1/2</Badge>
        </div>
        <ul class="mt-4 space-y-2 text-sm text-muted-foreground">
          <li class="flex gap-2"><CircleCheck class="mt-0.5 size-4 text-emerald-600" />聚合线路与线路计费模板分别管理</li>
          <li class="flex gap-2"><CircleCheck class="mt-0.5 size-4 text-emerald-600" />国家覆盖来自聚合线路的已发布集合投影</li>
          <li class="flex gap-2"><CircleCheck class="mt-0.5 size-4 text-emerald-600" />默认、商品规格模板、商品和 SKU 模板绑定</li>
          <li class="flex gap-2"><CircleCheck class="mt-0.5 size-4 text-emerald-600" />承运商列表、新增、编辑、删除</li>
          <li class="flex gap-2"><CircleCheck class="mt-0.5 size-4 text-emerald-600" />追踪 Provider 配置独立维护，不和承运商档案混用</li>
          <li class="flex gap-2"><CircleCheck class="mt-0.5 size-4 text-emerald-600" />包装规则列表、新增、编辑、删除</li>
        </ul>
      </div>

      <div class="rounded-lg border bg-card p-4 shadow-xs">
        <div class="flex items-start justify-between gap-3">
          <div>
            <h2 class="text-sm font-black tracking-tighter uppercase">下一阶段</h2>
            <p class="mt-1 text-[14px] text-muted-foreground">当前报价链路已由 Checkout 读取客户线路计费模板。</p>
          </div>
          <Badge variant="outline" class="border-amber-200 bg-amber-50 text-amber-700">Active</Badge>
        </div>
        <ul class="mt-4 space-y-2 text-sm text-muted-foreground">
          <li class="flex gap-2"><CircleCheck class="mt-0.5 size-4 text-emerald-600" />线路计费模板维护客户首续重、体积重和附加费</li>
          <li class="flex gap-2"><CircleCheck class="mt-0.5 size-4 text-emerald-600" />前台结账报价 API 与报价快照</li>
          <li class="flex gap-2"><CircleCheck class="mt-0.5 size-4 text-emerald-600" />17TRACK 等追踪 Provider API 凭证、Webhook、同步策略配置</li>
          <li class="flex gap-2"><CircleCheck class="mt-0.5 size-4 text-emerald-600" />追踪任务面板已承接手动同步、自动轮询和 Webhook 状态落库</li>
          <li class="flex gap-2"><CircleDashed class="mt-0.5 size-4 text-amber-600" />产品/SKU 多模板绑定与 Checkout 多运输方案</li>
        </ul>
      </div>

      <div class="rounded-lg border bg-card p-4 shadow-xs">
        <div class="flex items-start justify-between gap-3">
          <div>
            <h2 class="text-sm font-black tracking-tighter uppercase">前台原则</h2>
            <p class="mt-1 text-[14px] text-muted-foreground">Nuxt 不再用硬编码运费，后续统一调用后端报价。</p>
          </div>
          <Badge variant="outline" class="border-blue-200 bg-blue-50 text-blue-700">Nuxt</Badge>
        </div>
        <ul class="mt-4 space-y-2 text-sm text-muted-foreground">
          <li class="flex gap-2"><CircleCheck class="mt-0.5 size-4 text-blue-600" />单品页未选 SKU 时显示重量范围</li>
          <li class="flex gap-2"><CircleCheck class="mt-0.5 size-4 text-blue-600" />选中 SKU 后使用该 SKU 的 weight_grams</li>
          <li class="flex gap-2"><CircleCheck class="mt-0.5 size-4 text-blue-600" />购物车不再硬显示免运，结算读取后端 shipping_quote 明细</li>
        </ul>
      </div>
    </section>
  </TabsContent>
</template>

<script setup lang="ts">
import { CircleCheck, CircleDashed } from '@lucide/vue'
import { Badge } from '@/components/ui/badge'
import { TabsContent } from '@/components/ui/tabs'
</script>
