# 车圈 SKU 用户选项分组与媒体关联设计说明

**适用范围：仅车圈（`carbon_rim`）。** 本文定义车圈从管理端 SKU 数据到 Nuxt 商品页选择、图片展示和加购的边界。轮组（`wheelset`）和花鼓（`hub`）使用不同的商品规格、SKU 语义和用户选择流程，不属于本文，也不得直接套用本文的字段或交互。轮组需求应另写独立文档，花鼓同样独立处理。

**文档状态：车圈选项、图片与 Excel 导入契约。** 对照当前工作区源码核对于 2026-12-13。管理端、后端和 Nuxt 商品详情页及快速购买面板支持车圈多级 SKU 选择。涂装和水标选项由车圈商品规格保存，每项都需关联选项缩略图后才能启用商品；SKU 仍独立保存销售、库存和履约数据。车圈 SKU Excel 模板和预览导入只填充当前编辑表单，不会直接保存商品。

## 1. 车圈商品的三层数据

| 层级 | 归属 | 车圈示例 | 用途 |
| --- | --- | --- | --- |
| 商品固定工程规格 | 商品 | 型号、轮径、框高、内宽、外宽、钩边结构、真空能力 | 描述同一车圈型号共有的事实 |
| 可售 SKU | 每个实际销售组合 | SKU 编码、价格、库存、履约重量，以及该 SKU 的孔数、孔位、涂装和 ERD | 定价、库存、运费、订单和售后使用的销售身份 |
| 用户选择分组 | 商品详情页的选择界面 | 版本、孔数、涂装、水标/LOGO | 让用户逐组选择，并最终定位到一个已存在的可售 SKU |

用户选择分组是商品详情页的展示和匹配方式。它不取代商品工程规格，也不创建额外库存实体。孔数和涂装可以同时是 SKU 工程事实和前台选择维度，前台读取 SKU 的结构化值来生成选项。

只有实际存在、已启用的 SKU 组合才能成为可选结果。不能因为页面列出了 24、28、32 孔和多种涂装，就默认所有交叉组合都存在。

## 2. 当前代码已经支持的车圈数据

商品级 `CarbonRimSpecification` 保存型号、轮径、尺寸和其他固定工程规格，也保存 `finish_options` 和 `decal_options`。每个选项包含稳定的 `value`、可选的 `label`、`image_url` 和可关联的 `image_media_asset_id`。SKU 级 `CarbonRimVariantSpecification` 保存孔数、辐条孔位布局、涂装代码、`decal_name`、ERD、ERD 测量约定和重量公差。涂装 `value` 对应 `finish_code`，水标 `value` 对应 `decal_name`。后端会根据 SKU 工程规格生成组合标题，并拒绝车圈 SKU 提交通用 `option_values`。

车圈版本名称使用 SKU 的 `title`。名称完全由管理员填写，系统不判断它是否为「普通版」等语义，也允许任意文字。管理员可以让不同 SKU 使用同一名称，也可以为每个 SKU 写不同名称。Nuxt 以这些原文展示选择，不解析名称内容。`finish_code` 是涂装代码，例如 `ud-matte`。

涂装和水标的可选值及选项缩略图由车圈商品级目录维护。SKU 行通过弹窗选择已有目录值，也可以在弹窗内新增或编辑选项名称和图片。编辑旧商品时，管理端会把现有 SKU 中尚未登记的涂装代码和水标名称补入目录，保留当前选择。未关联图片的目录选项可暂存在未启用草稿中，但启用商品前必须为每项选择图片。水标/LOGO 仍是独立库存 SKU 维度，不采用下单后的定制选项。空 `decal_name` 表示无水标；水标不同而孔数、涂装或版本相同时，仍是不同 SKU，库存、价格和 SKU 图集各自维护。

### 车圈 SKU Excel 导入

SKU 编辑步骤提供车圈专用 `.xlsx` 模板和导入预览。每行对应一条真实销售 SKU，模板字段包括 SKU 编码、SKU 名称、价格、库存、重量、默认与启用状态、孔数、孔位布局、涂装代码、水标名称、重量公差和 ERD 资料。模板不包含 SKU 图片、成本或线路计费模板。

预览按 SKU 编码忽略大小写匹配现有行。匹配行更新模板涵盖的销售和工程字段，原 SKU ID 和线路计费配置保留；文件中未列出的现有 SKU 保留。新编码作为新 SKU 追加。每次导入文件必须且只能标记一个默认 SKU。已保存 SKU 的孔数不可通过导入修改，语言副本不可新增 SKU。导入的新涂装代码和非空水标名称会加入商品目录，需在目录弹窗中关联图片后才能启用商品。

应用预览只修改当前编辑表单。管理员仍需检查线路、图片和成本等未包含字段，并通过商品编辑器保存 SKU。

Nuxt 商品页现在通过车圈专用选择器读取每个 public SKU 的 `title` 和 `carbon_rim_specification`，不依赖通用规格模板或 `option_values`。水标/LOGO 使用 `decal_name`，空值表示无水标。不同水标对应独立 SKU，不增加购物车自定义选项。

## 3. 车圈前台选择行为

车圈商品详情页根据当前商品实际启用的 SKU 生成选项：

1. **SKU 名称/版本**：显示管理员填写的 SKU `title` 原文，不新增版本代码，也不限制名称内容。多条 SKU 使用不同的自定义名称时显示该组。后端自动生成的工程组合标题不再重复展示为一组。
2. **孔数**：例如 24、28、32 孔。候选值来自实际 SKU 的 `spoke_hole_count`。
3. **涂装**：例如 UD 消光、UD 亮光。候选值来自 `finish_code`。Nuxt 将常用英文代码转换为显示名称，未知代码显示其代码文本；完整的逐语言标签目录仍可后续补充。
4. **水标/LOGO**：来自 SKU 的 `decal_name`。空值显示「无水标」，各非空值显示其实际名称。每个选项必须映射到实际独立库存 SKU。

SKU 名称和水标名称按填写原文显示，不做语义检查或自动翻译。涂装标签只转换 Nuxt 已配置的常用代码；新增代码会显示原值。

辐条孔位布局是工程规格。只有 SKU 名称、孔数、涂装和水标仍无法唯一地区分真实 SKU、且孔位布局存在差异时，Nuxt 才额外显示孔位布局组。ERD、ERD 测量约定和重量公差属于技术信息，不作为购买选项。

用户选择一项后，Nuxt 保留前面已经选好的分组值，筛选真实 SKU 候选，再从这些 SKU 生成后续分组的可选值。界面不会生成不存在的组合。每一步都解析到一个真实 `variant.id`，并使用该 SKU 的价格、可售状态、重量和加购身份。`variant.id` 继续写入商品 URL 的变体参数，以支持刷新和分享后恢复所选 SKU。

若所选组合对应多个 SKU，数据模型或选择分组还缺少区分维度。若没有 SKU 匹配完整选择，则应提示组合不可售或清除失效的后续选择，不能静默切换到另一个孔数或涂装。

## 4. 版本和 LOGO 应如何归属

「普通版」等名称直接存入 SKU `title`，这是用户可编辑的选项值。系统不会将它映射到固定枚举，也不会验证其含义。

水标/LOGO 已确定为独立库存 SKU 维度。其价格、库存和订单身份来自选中的具体 SKU；不使用通用自定义选项价格差、生产周期或定制策略。后端组合唯一性要包含孔数、孔位、涂装、水标名称和 SKU 名称，以允许这些真实销售组合各自持有库存。

## 5. SKU 图片和选项缩略图

### 已存在的 SKU 图片能力

管理端媒体区可以把媒体关联到商品或已保存的 SKU。public product media 暴露 `variant_id`，Nuxt 商品图集在选中 SKU 后优先读取该 SKU 的媒体。未配置该 SKU 媒体时，当前实现回退到商品公共媒体。新 SKU 需要先保存，之后才会出现在媒体关联范围列表。

因此，SKU 独立图片上传和按 SKU 切换展示已有基础支持。管理员可以把能识别孔数、涂装或 LOGO 差异的图片绑定到相应 SKU。各 SKU 共用的产品角度、尺寸和工艺图继续绑定为商品公共媒体。

车圈商品图集会先显示当前 SKU 专属媒体，再合并商品公共媒体，并按媒体 ID 或 URL 去重。没有 SKU 专属图时显示公共图集。全屏商品详情和全局商品详情面板都按当前选中的 SKU 更新图片。

### 图片选项的差别

完整 SKU 图片属于商品图集，继续通过 SKU 媒体关联维护。涂装和水标按钮上的缩略图属于商品级车圈选项目录，分别保存在 `finish_options` 和 `decal_options` 中。管理端可以从媒体库选择图片，也可以在选项编辑弹窗中本地上传。选项图只接受 JPG、PNG、WebP，单张不超过 2 MB，图片必须为 1:1 正方形，宽高均不能超过 2048 px，建议使用 512×512 px。后端按 `product_variant_swatch` 规范执行相同校验。本地上传会登记为商品目录素材，保存选项时同时保存图片 URL 和媒体素材 ID。后端在商品事务中验证图片归属并保留素材引用，避免仍被选项使用的素材被删除。Public product API 隐藏内部素材 ID，并将图片地址转换为前台可访问 URL。Nuxt 商品详情页和快速购买面板使用 `swatchUrl` 显示缩略图。选择仍按 SKU 规格值筛选真实 SKU，最终选中 SKU 后再切换其独立图集。

选项缩略图不进入 SKU 图集，也不作为独立商品媒体卡片展示。公共商品图片继续通过商品媒体作用域合并到车圈图库。

Nuxt 媒体 composable 仍保留读取 `variant_option_value_id` 和 `variant_option_values` 的分支，但 Go public product DTO 当前不序列化这些字段。常规商品详情 API 因此无法为该分支提供数据，应在后续实现中删除过时兼容分支，或重新定义公开契约。

## 6. 推荐的接口边界

车圈 public product 保留商品级车圈规格中的 `finish_options`、`decal_options` 和每个 SKU 的 `carbon_rim_specification`。前台候选值仍受已启用 SKU 约束，显示名称和缩略图从商品级目录补充。SKU `title` 和 `decal_name` 保留用户填写的原文。孔数、孔位和涂装仍是结构化 SKU 工程字段。目录不会复制价格或库存数据。

孔数可由数值直接生成名称。水标名称允许用户填写。现有的常用涂装代码有中文显示映射，其他涂装代码按原值显示。选项分组和所有值都受真实启用 SKU 约束，购物车仍以 SKU ID 和后端当前配置校验为准。

车圈选择不要依赖通用规格模板字段，因为 public product 契约当前刻意不公开模板、`option_values`、通用 option values 和 option-value relations。也不要把用户选项拼成不可解析的标题，再从标题反向推导 SKU。

## 7. 实施验收条件

- 商品固定规格、SKU 工程事实和前台用户选项在代码与 API 中有清晰边界。
- 「普通版」、孔数、涂装和经确认的 LOGO 选项能对应到明确的结构化值。
- 前台只显示实际 SKU 支持的选项组合，不生成虚构的笛卡尔积组合。
- 完整选择能够稳定解析到唯一的 SKU ID，并同步价格、库存状态、URL 和购物车。
- 涂装和水标选择项显示各自目录图片；切换 SKU 后图集显示对应 SKU 图片，并按确定后的公共图片合并规则展示。
- SSR 首屏和客户端恢复出相同的默认 SKU 或 URL 指定 SKU。
- 选项显示名称和需要的图片在不同语言环境下正确呈现。
- 后端拒绝与所选 SKU 不匹配的选项组合。

## 8. 代码核对位置

- 车圈商品与 SKU schema：[`carbon_rim_dedicated_product_and_sales_variant_specifications.go`](../../internal/domain/product/carbon_rim_dedicated_product_and_sales_variant_specifications.go)
- 车圈销售 SKU 校验和组合标题：[`carbon_rim_dedicated_product_validation_and_sales_variant_building.go`](../../internal/service/carbon_rim_dedicated_product_validation_and_sales_variant_building.go)
- 车圈 SKU Excel 模板与只读预览解析：[`carbon_rim_sales_variant_excel_template_and_import_preview.go`](../../internal/service/carbon_rim_sales_variant_excel_template_and_import_preview.go)、[`carbon_rim_sales_variant_excel_template_handlers.go`](../../internal/api/admin/carbon_rim_sales_variant_excel_template_handlers.go)
- 管理端车圈 SKU Excel 预览和表单导入：[`CarbonRimSalesVariantExcelImportDialog.vue`](src/components/admin/product/CarbonRimSalesVariantExcelImportDialog.vue)
- Public product、SKU 和媒体 DTO：[`public_response.go`](../../internal/api/v1/product/public_response.go)
- 管理端 SKU 行弹窗选择、新增、编辑车圈涂装/水标及图片：[`CarbonRimSalesVariantOptionPickerDialog.vue`](src/components/admin/product/CarbonRimSalesVariantOptionPickerDialog.vue)
- 选项图片的商品事务绑定与素材引用扫描：[`product_rich_text_and_option_swatch_combined_transactional_media_binding_plan.go`](../../internal/repository/product_rich_text_and_option_swatch_combined_transactional_media_binding_plan.go)、[`carbon_rim_selectable_option_image_media_asset_references.go`](../../internal/repository/carbon_rim_selectable_option_image_media_asset_references.go)
- 通用模板选项从 public API 隐藏的回归约束：[`public_response_test.go`](../../internal/api/v1/product/public_response_test.go)
- 管理端 SKU 媒体关联：[`ProductMediaSection.vue`](src/components/admin/product/ProductMediaSection.vue)
- Nuxt 通用 SKU 选择和回退下拉框：[`ProductDetailVariantSelector.vue`](../../../nuxt-i18n/app/components/shop/product-detail/ProductDetailVariantSelector.vue) 与 [`useProductDetailVariants.ts`](../../../nuxt-i18n/app/composables/useProductDetailVariants.ts)
- Nuxt 按 SKU 选择商品媒体：[`useProductDetailMedia.ts`](../../../nuxt-i18n/app/composables/useProductDetailMedia.ts)
- 车圈 SKU 分组生成和真实 SKU 匹配：[`carbonRimSalesVariantOptionGroups.ts`](../../../nuxt-i18n/app/utils/productDetail/carbonRimSalesVariantOptionGroups.ts)
- Nuxt public product 类型和车圈重量展示：[`productDetail.ts`](../../../nuxt-i18n/app/types/productDetail.ts)、[`CarbonRimSelectedSalesVariantFacts.vue`](../../../nuxt-i18n/app/components/shop/product-detail/CarbonRimSelectedSalesVariantFacts.vue)、[`carbonRimSalesVariantEngineeringProperties.ts`](../../../nuxt-i18n/app/utils/seo/carbonRimSalesVariantEngineeringProperties.ts)

## 9. 不同产品类型的文档边界

本文只定义车圈。轮组的前后轮、花鼓塔基、轴规格等有不同的工程事实和销售选择，应该分别设计。后续轮组工作应从独立文档开始，不能把本文中的车圈字段、选项组和匹配规则复制成轮组规范。花鼓也应使用自己的独立规范。

## 10. 相关文档现状核对

- `product-sku-cost-profitability-editor-tabs-and-required-fields.md` 描述 SKU 成本和利润编辑器。对照当前组件、计算逻辑和 migration 449 后，内容仍与实现一致；它不描述购买选项或媒体，不需要为本文改写。
- `API.md` 中的商品响应是通用示例，未定义车圈分组选项或 SKU 图片切换规则。它不与本文冲突，但对车圈选择契约不完整。
- Nuxt 曾按不存在的 `net_weight_grams` 展示车圈净重，现已移除该读取。SKU 的 `weight_grams` 是履约重量，商品页明确标为履约重量，没有把它当作车圈净重。
- Nuxt storefront README 描述 HTML 缓存及商品、SKU、媒体更新后的失效范围。相关内容仍与当前职责一致，不包含车圈选择细节。
- Admin README 原先只索引 SKU 成本文档，未索引车圈选项设计。新增本文链接后可发现该设计。
- 仓库中未发现另一份车圈 SKU 多级用户选择和图片关联的专门契约。ISO/ETRTO 手册和商品目录恢复文档属于工程标准或数据恢复主题，不作为本功能的选项设计依据。
