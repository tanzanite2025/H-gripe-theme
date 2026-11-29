# Product SKU Complete Cost and Profitability Editor

## Purpose

The shared product cost and profitability section is used by the standard product editor and dedicated product editors. When a product has many SKUs, rendering every SKU's information at once makes the editor unnecessarily tall. The section therefore presents one SKU at a time through a horizontal tab list.

## Editor behavior

- Each tab identifies one SKU by SKU code and variant title, and shows its current profitability status.
- The first SKU is selected by default. Selecting another tab changes only which SKU draft is visible; each SKU continues to use its own draft and save payload.
- Arrow Left / Arrow Right move between tabs. Home and End select the first and last SKU.
- The SKU unit-cost input and profit preview remain visible for the selected SKU.
- Supplier name, contact, phone, email, lead time, and minimum order quantity are in an optional supplier details section. It starts collapsed for every SKU and can be expanded independently.
- Changing tabs or collapsing supplier details does not alter draft values, API payloads, save retry behavior, or backend calculations.
- Freight, packaging, and other per-unit cost fields are not entered or calculated separately. The helper text tells staff to include packaging and other expenses in SKU unit cost; freight is excluded from this profitability calculation.

## Required cost input and calculation contract

The red required marker is shown on **SKU unit cost** because the backend cannot produce gross profit or gross margin until this cost is explicitly known. Packaging and other per-unit expenses must be included manually in this value. Freight is excluded from this profitability calculation. An explicit zero is valid and distinct from an unknown cost. If unit cost is unknown, product saving continues through the existing flow, while the profitability status remains `missing_unit_cost` and no profit value is generated.

Profit calculation is `catalog selling price - SKU unit cost`. The backend does not separately add freight, packaging, or other costs. The cost currency is initialized from the product currency; calculation is available only when the two currencies match, and no exchange conversion is performed.

Supplier details are optional descriptive procurement data. The client attaches these details to the profitability save payload only when unit cost is known, following the existing API contract.

## Source of truth

- UI and tab state: `src/components/admin/product/ProductProfitabilitySection.vue`
- Draft loading, payload construction, and retry behavior: `src/composables/product/useProductSupplierCostProfitDraft.ts`
- Standalone SKU cost records: `src/views/ProductSupplierCostRecords.vue`
- Backend calculation rules: `../../internal/domain/productsuppliercost/profit_calculation.go`
- Backend profitability persistence flow: `../../internal/service/product_profitability_service.go`
- Database consolidation and removal of redundant cost columns: `../../migrations/449_consolidate_product_supplier_costs_into_complete_sku_unit_cost.up.sql`

## Existing data migration

Migration 449 folds saved packaging and other per-SKU amounts into `purchase_price_minor`, excludes saved freight from the profitability cost, and recalculates existing profitability snapshots before removing the breakdown columns. Rolling the migration back restores the old columns with zero breakdown values while keeping the consolidated unit cost in `purchase_price_minor`; the original breakdown cannot be reconstructed after consolidation.
