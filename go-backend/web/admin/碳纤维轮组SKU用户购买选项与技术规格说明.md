# 碳纤维轮组 SKU 用户购买选项与技术规格说明

**适用范围：** 使用专用商品类型 `wheelset` 录入的碳纤维轮组。本说明只描述商品详情页中用户实际能选什么，以及选择如何定位到一条真实销售 SKU。

**文档状态：** 根据当前工作区的管理端、后端 public product 接口和 Nuxt 商品详情页源码核对，更新于 2026-12-13。

## 1. 用户实际选择什么

轮组有多条已启用 SKU 时，Nuxt 商品页显示一个 SKU 下拉框。每个选项表示一整套已建立的前轮、后轮配置及其价格和库存。显示文字由 SKU 名称 `title` 和前、后轮轴接口名称组成；未填写 `title` 时使用 SKU 编码 `sku`。例如，“竞赛款 · 前轮 [轴接口名称] · 后轮 [轴接口名称]”说明的是一个 SKU 的完整配置，不是三个可以分别组合的购买选项。

轴接口名称根据该 SKU 实际关联的轴接口目录代码显示。一个 SKU 的前轮或后轮若关联了多个轴接口代码，显示文字会列出这些目录名称。商品页展示选中的 SKU 的前后轴接口尺寸信息。

SKU 选择器只在商品存在多条已启用 SKU 时出现。商品有单条 SKU 时沿用自动选中的 SKU，不显示多余的选择框。默认选中可售的默认 SKU；商品链接包含有效的 `?variant=<SKU ID>` 时，页面恢复该 SKU。添加购物车时，价格、可售状态和库存均对应最终选中的实际 SKU。

## 2. 产品规格和购买 SKU 的边界

### 商品级规格

管理端的轮组商品规格分别保存前轮和后轮的轮径、实际辐条孔数、左右侧编法、BSD、车圈／花鼓／辐条材质、制动接口、胎圈结构、轮胎系统、框高、内宽、外宽、辐条类型、轮重和最大胎压。整组资料另存骑行场景、整组净重、最大系统重量及认证。

这些是该轮组商品的技术说明和筛选资料，不会自动成为 Nuxt SKU 购买下拉框的选项。比如商品级「塔基」和前后轮「框高」字段本身不会生成相应的购买按钮。

### 每条销售 SKU

每条轮组 SKU 都有独立的 SKU 编码、SKU 名称、售价、库存、默认状态和启用状态，并保存销售变体规格 `wheelset_variant_specification`。此规格版本为 2，分别记录前轮和后轮所支持的轴接口目录代码。管理端当前允许每个位置多选代码。代码列表描述该 SKU 支持的开档规格，库存仍属于整条 SKU，不按列表中的每个代码分别计数。后端向前台公开目录对应名称及尺寸资料。

商品级 Schema 版本 5 另外记录后花鼓的驱动啮合结构。选项按厂商公开的啮合机构分类为棘爪式、齿环棘轮式、Sprag 楔块离合式和其他结构。该项描述后花鼓如何传递驱动扭矩及单向空转，不记录塔基制式、棘轮齿数、棘爪数量或啮合角度。资料未知时可以留空。前花鼓没有该项。

上述分类按驱动啮合的主要活动部件确定。Industry Nine Hydra2 使用棘爪机构；Chris King RingDrive 使用主动环与从动环啮合；DT Swiss Ratchet 由相对的带齿棘轮环啮合传递驱动；Onyx 明确将其结构称为 Sprag Clutch，并说明它不同于带弹簧棘爪的传统机构。因此，具有驱动环齿和棘爪的系统归入棘爪式；两个带齿环直接啮合的系统归入齿环棘轮式。不同厂牌的零件数量、齿数和专用名称并不改变这个结构分类。([Industry Nine Hub Technology](https://industrynine.com/pages/choose-your-hub), [Chris King Technology](https://chrisking.com/pages/technology), [DT Swiss Ratchet Technology](https://www.dtswiss.com/en/wheels/wheels-technology/ratchet-technology), [Onyx Sprag Clutch Technology](https://onyxrp.com/tech/))

因此，选择轮组时，用户选择的是该 SKU 上已经定义好的完整组合。前轮与后轮规格共同区分 SKU 的库存、价格和订单身份，不由下单时的临时自定义选项拼装。

## 3. 哪些数据不会变成轮组购买选项

轮径、辐条孔数、编法、框高、内外宽、制动接口、塔基、胎圈结构、轮胎系统、重量、骑行用途和认证当前属于商品级规格或公开技术资料。它们可用于页面说明或查询筛选，但当前商品页不会根据这些字段逐组生成 SKU 选择器。

SKU 的前轮和后轮轴接口代码属于变体规格，Nuxt 会把轴接口目录名称附在整个 SKU 的下拉项名称中，并在选中后显示接口资料。前轴、后轴当前不是两个独立的前台选择组。轮组的通用 SKU 选项组 `variantOptionGroups` 当前返回空数组。

一个轮组 SKU 目前分别保存前轮和后轮支持的代码列表，没有保存“前轮某代码＋后轮某代码”这类组合到另一条库存记录的子映射。查询会在同一条 SKU 上分别匹配前、后轮代码。因此同一 SKU 的两个列表都填多项时，系统会把这些前后组合视作该 SKU 支持的组合，库存依旧是整条 SKU 共用的一份数量。

SKU 的 `option_values`、通用商品规格模板、选项关系和选项内部 ID 不由 public product API 序列化。因此，当前前台 SKU 选择仍以实际销售 SKU 为准，也不能直接通过 public product 数据读取这些通用选项来绘制图片中的多组选择器。

## 4. 前后开档规格如何对应库存

如果库存要区分“前轮开档＋后轮开档”的组合，最直接的记法是一条实际组合对应一条 SKU，每条 SKU 填一项前轮开档代码、一项后轮开档代码，并为该 SKU 单独录入库存。

下面的数量按现货销售举例。若商品按预订生产，前台应使用 SKU 的可售状态，不能单凭库存为 0 就判定不可购买。

| SKU 示例 | 前轮开档 | 后轮开档 | 库存 |
| --- | --- | --- | ---: |
| `W-15-148` | `front_ta_15x100` | `rear_ta_12x148` | 4 |
| `W-15-142` | `front_ta_15x100` | `rear_ta_12x142` | 0 |
| `W-12-142` | `front_ta_12x100` | `rear_ta_12x142` | 2 |

示例中，选择前轮 `15×100` 后，后轮 `12×148` 有货、`12×142` 无货；选择前轮 `12×100` 后，后轮 `12×142` 有货。库存跟随完整 SKU 组合，因此不会把前轮某规格或后轮某规格的库存错误地套用到其他组合。

### 多选列表目前表示兼容范围

管理端提示只勾选随该销售 SKU 提供且有制造商资料支持的开档规格。也就是说，某 SKU 的前轮列表和后轮列表描述这个 SKU 支持的规格；`stock = 4` 表示这条 SKU 有四组货，并不表示每项规格各有四组货。多选适用于这些规格确实共用该 SKU 库存的场景。

如果一个 SKU 同时勾选多个前轮和多个后轮代码，目前的数据也没有记录哪些前后配对各自有货。需要分别控制前后配对库存时，每条 SKU 应记录一个前轮代码和一个后轮代码。后台录入 UI 可以将该选择器限制为每个位置单选，同时允许通过新增 SKU 行增加其他组合。旧 SKU 的多个代码不能自动拆出库存数量；整理现有数据时应由管理员按真实库存建立各组合 SKU。

### Nuxt 分组选择必须从真实 SKU 配对生成

Nuxt 可以将匹配 SKU 里的前轮和后轮代码显示为两个选择组。选中前轮规格后，后轮选项只能来自该前轮所对应的实际 SKU 行。标记可售组合时检查该 SKU 的公开可售状态；无库存的组合显示为售罄或不可选择。全部选择解析到一条真实 SKU 后，使用其 `variant_id`、价格、媒体和库存身份加购。

不要把前轮候选列表和后轮候选列表分别合并后做笛卡尔积。比如商品有 `15×100/12×148` 和 `12×100/12×142` 两种真实组合时，不能凭两组列表再显示并不存在的 `15×100/12×142`。

图中深度、塔基、棘轮和 LOGO 的选择层级与具体库存分配仍是待讨论构想，本节不将其定为最终方案。这里先确定开档库存问题的 SKU 粒度，即每条 SKU 只记录它实际适用的一组前后开档代码。

## 5. 图片和已售变体

Nuxt 按 SKU ID 查找对应的 SKU 媒体。存在当前 SKU 图片时，商品图集使用该 SKU 媒体；否则使用可见的选项媒体、商品媒体或缩略图回退规则。图片绑定使用 SKU 媒体关联能力，不改变 SKU 价格、库存或前台可选项。

## 6. 当前能力与待补内容

后端 SKU 已公开前、后轮开档代码、目录显示名称、SKU 可售状态和实际 SKU ID。管理端已有前轮与后轮目录选择器、SKU 独立库存和加 SKU 行功能。当前选择器允许多选，后端对每个位置也允许一个 SKU 关联多达 32 个代码。

Nuxt 当前会把 SKU 和其全部开档名称放在同一个 SKU 下拉选项里；`wheelset` 的 `variantOptionGroups` 目前为空。如果要实现前轮、后轮两个选择组，需要 Nuxt 从每条实际 SKU 建立配对关系、依据当前前一项选择筛选后一项，并把最终选择映射回那条 SKU 的 `variant_id`。后台也需按库存是否区分具体组合，决定轮组 SKU 开档字段保留兼容规格多选，还是改成每个位置单选。

## 7. 代码核对位置

- 轮组产品级规格与轮径等查询筛选定义：[wheelset_dedicated_product_specifications.go](../../internal/domain/product/wheelset_dedicated_product_specifications.go)
- 后花鼓驱动啮合结构的数据库校验与版本 5 迁移：[492_add_rear_hub_drive_mechanism_to_wheelset_specification.up.sql](../../migrations/492_add_rear_hub_drive_mechanism_to_wheelset_specification.up.sql)
- 版本 5 迁移安全回退脚本：[492_add_rear_hub_drive_mechanism_to_wheelset_specification.down.sql](../../migrations/492_add_rear_hub_drive_mechanism_to_wheelset_specification.down.sql)
- 官方结构分类参考：[DT Swiss Ratchet Technology](https://www.dtswiss.com/en/wheels/wheels-technology/ratchet-technology)、[Industry Nine Hub Technology](https://industrynine.com/pages/choose-your-hub)、[Chris King RingDrive](https://chrisking.com/pages/technology)、[Onyx Sprag Clutch](https://onyxrp.com/tech/)
- SKU 级前后轴接口规格和版本校验：[sales_variant_axle_interface_standard_code_specifications.go](../../internal/domain/product/sales_variant_axle_interface_standard_code_specifications.go)
- 管理端前后轮商品级字段：[WheelsetDedicatedProductSpecificationFields.vue](src/components/admin/product/WheelsetDedicatedProductSpecificationFields.vue)
- 管理端 SKU 名称、价格、库存和前后轴接口目录选择：[ProductVariantEditor.vue](src/components/admin/product/ProductVariantEditor.vue)、[SalesVariantAxleInterfaceStandardCatalogSelection.vue](src/components/admin/product/SalesVariantAxleInterfaceStandardCatalogSelection.vue)
- 轮组 SKU 创建时的销售规格校验：[product_sales_variant_building_by_product_type.go](../../internal/service/product_sales_variant_building_by_product_type.go)
- SKU 开档标准筛选和组合查询：[product_sales_variant_axle_interface_catalog_search.go](../../internal/repository/product_sales_variant_axle_interface_catalog_search.go)
- 前后开档筛选必须命中同一 SKU 且保留该 SKU 库存身份：[product_sales_variant_axle_catalog_matching_preserves_sku_identity_and_lifecycle_test.go](../../internal/repository/product_sales_variant_axle_catalog_matching_preserves_sku_identity_and_lifecycle_test.go)
- public product 的轮组规格及 SKU 资料：[public_response.go](../../internal/api/v1/product/public_response.go)
- public product 不公开后台模板和通用选项内部关系的约束：[public_option_value_relation_test.go](../../internal/api/v1/product/public_option_value_relation_test.go)
- Nuxt SKU 名称、默认变体及 `variant` URL 恢复：[useProductDetailVariants.ts](../../../nuxt-i18n/app/composables/useProductDetailVariants.ts)
- Nuxt SKU 下拉、轴接口信息和 SKU 图片读取：[ProductDetailVariantSelector.vue](../../../nuxt-i18n/app/components/shop/product-detail/ProductDetailVariantSelector.vue)、[SelectedSalesVariantAxleInterfaceCatalogFacts.vue](../../../nuxt-i18n/app/components/shop/product-detail/SelectedSalesVariantAxleInterfaceCatalogFacts.vue)、[useProductDetailMedia.ts](../../../nuxt-i18n/app/composables/useProductDetailMedia.ts)

## 8. 与车圈文档的边界

车圈 `carbon_rim` 当前会按实际 SKU 的 SKU 名称、孔数、涂装和水标组织多级购买选项。轮组 `wheelset` 当前显示完整 SKU 下拉；如果增加前轮和后轮开档选择组，应让每个选择组合解析到其对应的真实 SKU。两种商品类型的现有规格和选择流程不同，应分别维护各自的契约。
