# 辐条编法预览弹窗：分步实施与验收

## 目标

在 `/company/about/hole-patterns` 上提供一个弹窗，让读者选择后端支持的辐条编法并立即查看对应的轮组拓扑图。独立的 `/tools/spoke-lacing-topology-simulator` 继续提供完整参数工作台；钻孔页面继续以 SSR 输出原有说明、静态钻孔示意、视频、实拍图库和专属 SEO 元数据。

## 设计决定

1. Go 的 wheelset-lacing topology catalog 是支持项与辐条孔位映射的权威来源；display-geometry API 是坐标的权威来源。前端不再另行维护弹窗可选拓扑清单。
2. 独立工具页与弹窗共用同一个拓扑选择/绘图组件。弹窗使用只读预览模式，只有拓扑选择和正视图；尺寸、法兰参数、图层和轴向剖面控件留在完整工具页。
3. 现有钻孔方向静态图继续留在钻孔页 SSR 内容中。它们说明制造和孔轴方向，不作为动态拓扑数据源，也不由弹窗替代。
4. SEO head、canonical、alternate、视频和图库 JSON-LD 继续由各自页面级逻辑拥有。共享组件不声明 head 元数据。弹窗首次打开时才挂载和请求动态数据。
5. 弹窗沿用站点 dialog stack、focus trap、滚动锁定和 Escape 关闭约定。API 失败时保留钻孔页静态说明，并在弹窗内明确显示加载错误。
6. 新文件和函数使用能直接说明职责的名字。

## 分步实施

### 第 1 步：记录方案并建立验收基线

- 记录现有工作区改动，确认本次涉及文件没有已存在的用户改动。
- 新建本文档，并完成 Markdown/差异检查。

**验收：** 本文档内容与目标一致；`git diff --check` 无空白错误。之后将本步标为通过。

### 第 2 步：标准化后端拓扑目录

- 将目录响应校验提取为可独立验证的纯函数。
- 保留 topology ID、selection、孔数、交叉数、分布、display layout 和 `spoke_head_style`。
- 在规范后的目录摘要中保留辐条头型字段；共享长度计算器的目录标签保持原有格式。

**验收：** 目录解析回归检查通过，确认两种辐条头型及 1:1、均匀 2:1、G3 拓扑均保留；失败时先修复本步。

### 第 3 步：让完整工具页消费后端目录

- 将完整工具页的拓扑/编法选项改为从 `/wheelset-lacing/topologies` 目录生成；以 topology ID 定位和请求当前拓扑。
- 保持 G3、18H/24H 2:1、J-bend、straight-pull 的有效选项和既有切换行为。
- 保留共享几何响应验证，移除由页面按钮清单决定后端支持组合的逻辑。

**验收：** `npm run test:wheelset-lacing-topology` 通过；前端类型检查通过；SSR 与客户端选中状态一致，所有 API 目录项均可选择。失败时先修复本步。

### 第 4 步：把完整拓扑工作台抽成共享组件

- 将当前模拟器工作台移到命名清晰的 `WheelsetLacingTopologySelectionAndPreview.vue`，包含目录选择、display-geometry 请求/校验、SVG 图示、参数控件和完整工作台布局。
- 将 DOM 查询限制在组件自身的根节点内，避免组件依赖页面全局查找。
- `/tools/spoke-lacing-topology-simulator` 保留路由、页面级 canonical/alternate、robots、TechArticle 与 FAQ JSON-LD；页面用完整模式挂载工作台。
- 页面级 FAQ 数据和 SEO 逻辑留在路由页，组件不声明 head 元数据。

**验收：** 拓扑契约与前端类型检查通过；工具页 SSR 元数据/结构化数据回归通过；浏览器确认完整模式保留参数、图层、法兰剖面和所有目录选项。失败时先修复本步。

### 第 5 步：加入只读预览模式和钻孔页弹窗

- 共享工作台提供 `preview` 模式，只显示拓扑选择和轮组正视图，隐藏尺寸输入、图层、法兰剖面和工具页 FAQ。
- 钻孔页现有静态示意继续保留 SSR；增加按钮打开可访问弹窗。首次打开后再挂载工作台并请求目录及 display-only GET 几何。
- 支持把当前静态示意映射的 topology ID 作为弹窗初始项；保留独立模拟器入口。
- 增加清楚的英文/简体中文弹窗文案、加载失败/空状态、Escape 关闭、焦点锁定和关闭后焦点恢复。

**验收：** 拓扑契约、前端类型和钻孔页 SEO SSR 检查通过；浏览器确认弹窗只显示选择和图示，选择更新拓扑，Escape 可关闭并恢复焦点。失败时先修复本步。

### 第 6 步：完成回归与记录

- 检查钻孔页的 canonical、语言 alternate、WebPage/BreadcrumbList/VideoObject/ImageGallery 和所有 SSR 静态图片。
- 检查独立工具页的 canonical、locale 发布策略、TechArticle/FAQ JSON-LD、控件和共享图示。
- 运行最终相关检查，记录通过项、未能运行的项和环境限制。

**验收：** 本任务相关检查全部通过；`git diff --check` 通过；文档记录最终检查命令及结果。未通过时不标记完成。

## 执行记录

- 开始前工作区已有未提交修改；其中 `app/pages/company/about.vue` 与 `app/composables/seo/useCompanyAboutSectionSearchSocialAndStructuredData.ts` 已被修改，本任务将保留这些现有差异。
- 第 1 步通过：方案与验收步骤已记录；新增文件 whitespace 检查未发现空白错误。

- 第 2 步通过：目录响应纯函数覆盖 topology ID、选择事实、分布、display layout 和辐条头型；合法头型与非法头型测试通过。
- 第 2 步检查：`npm run test:wheelset-lacing-topology` 通过；本步修改文件 `git diff --check` 通过。
- 第 3 步通过：完整模拟器从后端目录渲染拓扑与交叉数控件，拓扑 ID 直接来自目录项；SSR 默认几何与客户端状态均使用同一目录。
- 第 3 步验证：目录实际含 51 项（25 个 J-bend、26 个 straight-pull）；浏览器验证 32H 3X 绘制 32 根辐条、straight-pull G3 绘制 21 根辐条、切回 J-bend 恢复先前的 32H 3X；工具 SSR 回归检查通过。
- 第 3 步检查命令：`npm run test:wheelset-lacing-topology`、`npx nuxt typecheck`、`npx tsx scripts/storefront/check-spoke-lacing-topology-whole-page-tools-migration-http-and-search-metadata.ts`（设置 `SPOKE_LACING_TOPOLOGY_BASE_URL=http://127.0.0.1:10240` 与 `STOREFRONT_ALLOW_DEVELOPMENT_CACHE_HEADERS=true`）及本步 `git diff --check` 均通过。
- 工具页 SSR 回归首次运行因开发服务器返回 `Cache-Control: no-transform` 未满足生产缓存断言；按脚本支持的开发服务器环境标记重跑后通过，canonical、alternate、robots、TechArticle、FAQ、缓存策略和退役路由检查均通过。
- 第 4 步通过：完整工作台移入 `WheelsetLacingTopologySelectionAndPreview.vue`；工具路由只保留页面级 head、语言策略与 FAQ 数据/JSON-LD，组件内无 `useHead`、canonical 或结构化数据声明。
- 第 4 步验证：`npm run test:wheelset-lacing-topology`、`npx nuxt typecheck`、工具页 SSR SEO/结构化数据回归和 `git diff --check` 通过；浏览器重载后 32H 3X 图示正确绘制 32 根辐条。
- 第 4 步通过（最终复查）：`npm run test:wheelset-lacing-topology`、`npx nuxt typecheck`、工具页 SEO/SSR 回归和 `git diff --check` 均通过；浏览器确认抽取后的完整模式仍能选择 32H 3X 并绘制 32 根辐条。
- 第 5 步通过：钻孔页保留全部静态 SSR 说明；共享组件的 preview 模式只显示辐条头型/拓扑选择与轮组正视图，按所选拓扑 ID 请求 display-only GET 坐标；钻孔页弹窗首次打开后才加载该组件。
- 第 5 步浏览器检查：32H 3X 初始预设显示 32 根辐条；切换为 24H uniform 2:1 后图示显示 24 根辐条，唯一可用的 2X 控件自动隐藏；尺寸输入、视图切换、图层、轴向剖面和状态列均隐藏。Escape 关闭弹窗并把焦点还给原按钮；后台 catalog 与 display-geometry GET 均返回 200。
- 第 5 步 SEO 检查：SSR 回归确认中英文静态标题、说明、图片、视频、图库及 JSON-LD 保留；弹窗触发按钮存在于 SSR HTML，关闭时弹窗体没有 SSR 到页面内容中。中英文 i18n 完整性检查通过。
- 第 6 步通过：`npm run test:wheelset-lacing-topology`、`npx nuxt typecheck`、`npm run i18n:check`、工具页 SEO/SSR 回归、公司页面 SEO/SSR 回归、`git diff --check` 均通过。后端目录实测 51 项（25 个 J-bend、26 个 straight-pull）。
- 最终浏览器环境为本地 Nuxt `http://127.0.0.1:10244`，并以同源 `/api/v1` 转发到 API，以保留开发环境的 CORS 约束。已存在的站点 logo 上传路径与商品规格模板接口有 404/404 响应；它们不影响辐条目录、拓扑图或本次断言。初始 10240 开发进程超出 worker heap，浏览器复查改用独立 dev 实例完成。
- 第 6 步工具页 SEO 终检：`npx tsx scripts/storefront/check-spoke-lacing-topology-whole-page-tools-migration-http-and-search-metadata.ts`（`SPOKE_LACING_TOPOLOGY_BASE_URL=http://127.0.0.1:10244` 且 `STOREFRONT_ALLOW_DEVELOPMENT_CACHE_HEADERS=true`）通过，覆盖 180 个退役 URL、SSR/schema/FAQ/几何基线、locale SEO、导航、缓存策略和 20 份 sitemap。
- 最终共享兼容性复查：规范目录仍保留头型并由工具按 J-bend/straight-pull 分组；为避免影响共用该 composable 的辐条长度计算器，恢复其原有下拉选项标签格式。拓扑回归、Nuxt 类型检查、i18n 完整性和最终 `git diff --check` 复验通过。
