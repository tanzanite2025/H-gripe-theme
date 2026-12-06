<template>
  <AdminBottomUtilityDock v-if="canViewCustomerService">
    <CustomerServiceDockInboxAction />
  </AdminBottomUtilityDock>
</template>

<script setup lang="ts">
import { defineAsyncComponent } from 'vue'
import AdminBottomUtilityDock from './AdminBottomUtilityDock.vue'

defineProps<{
  canViewCustomerService: boolean
}>()

const CustomerServiceDockInboxAction = defineAsyncComponent(
  () => import('@/components/admin/customer-service/CustomerServiceDockInboxAction.vue'),
)
</script>
