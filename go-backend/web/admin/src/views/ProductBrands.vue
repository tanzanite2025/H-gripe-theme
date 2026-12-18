<template>
  <div class="space-y-4">
    <AdminPageHeader :title="t('productBrands.pageTitle')" :description="t('productBrands.pageDescription')">
      <template #actions>
        <Button variant="outline" as-child>
          <RouterLink to="/catalog/products">{{ t('productBrands.productsLink') }}</RouterLink>
        </Button>
      </template>
    </AdminPageHeader>

    <ProductBrandManager />
  </div>
</template>

<script setup lang="ts">
import { RouterLink } from 'vue-router'
import AdminPageHeader from '@/components/admin/AdminPageHeader.vue'
import ProductBrandManager from '@/components/admin/product/ProductBrandManager.vue'
import { Button } from '@/components/ui/button'
import { useAdminI18n } from '@/i18n'

const { t } = useAdminI18n()
</script>
