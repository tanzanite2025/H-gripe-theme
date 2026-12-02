<template>
  <AdminFormSection id="hub-product-specification" title="花鼓系列资料" description="本区维护系列共用资料；每个销售 SKU 独立选择前花鼓、后花鼓或套装并填写实际规格。">
    <AdminFormField label="系列 / 共用型号" required>
      <Input v-model="specification.series_name" maxlength="160" :disabled="locked" placeholder="填写制造商系列或共用型号" />
    </AdminFormField>
    <p v-if="locked" class="mt-3 text-sm text-muted-foreground">系列资料由源语言商品维护。</p>
    <p v-if="error" role="alert" class="mt-3 text-sm text-destructive">{{ error }}</p>
  </AdminFormSection>
</template>
<script setup lang="ts">
import AdminFormField from '@/components/admin/AdminFormField.vue'
import AdminFormSection from '@/components/admin/AdminFormSection.vue'
import { Input } from '@/components/ui/input'
import type { HubSpecificationForm } from '@/modules/product/hubDedicatedProductSpecificationFormValuesAndValidation'
withDefaults(defineProps<{specification: HubSpecificationForm; locked?: boolean; error?: string}>(), {locked: false, error: ''})
</script>
