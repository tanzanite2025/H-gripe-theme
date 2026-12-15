# Nuxt 用户端加载、延迟激活与生产构建架构

2026-11-19 字体资源更新：保留内置字体及 `font-display: block`，将原 6.4 MB CJK／扩展合并文件细分为按字符命中的 WOFF2；完整覆盖和字形一致性由构建检查约束。字体的生成、Stripe 同步、发布门禁及验收口径见 [CJK 字符分片契约](./storefront-cjk-font-character-sharding-generation-validation-and-loading-contract.md)。

复审日期：2026-12-11。本文维护当前代码的加载边界、框架相关实现和升级验收要求；历史体积、浏览器记录及测量条件见[构建分析报告](../../../frontend-bundle-tree-shaking-analysis-and-safe-optimization-guide.md)。本次复审核对源码、锁文件、移动导航链接输出和 Google Search Central 导航说明，没有重新测量线上性能。

2026-11-17 更新桌面主导航加载契约：桌面七个菜单统一为立即可显示的外壳和导航链接，菜单文案与商店专用组件在首屏稳定后预热。2026-12-11 起，移动端改用顶部单一站点导航入口及按需弹层，链接数据和渲染组件复用 SSR 页脚。2026-10 的体积与性能数字仍是历史数据。

本文放在 `config/storefront/`，使加载契约与代码一起保存。仓库的 `docs/` 目录默认被 Git 忽略，本地架构索引和 `output/` 报告不能承担唯一的长期维护入口。

## 1. Nuxt、Vite 与打包引擎的层次

Nuxt 是应用框架，管理 SSR、路由、自动导入、payload、head 和资源清单；Vite 是 Nuxt builder 使用的开发与构建工具。Rollup / Rolldown 是具体打包引擎，Nitro 还负责服务端产物与运行时。后台使用 Vue + Vite 的客户端应用，不经过 Nuxt 的 SSR 和 hydration 链路。

2026-10-26 在当前工作区核对 `package-lock.json` 和实际安装依赖得到：

| 项目 | 当前链路 | 配置位置 |
| --- | --- | --- |
| 用户端浏览器产物 | Nuxt 4.4.8 → `@nuxt/vite-builder` → Vite 7.3.6 → Rollup 4.62.2；Vue 3.5.43 | [`nuxt.config.ts`](../../nuxt.config.ts) 的 `vite.build.rollupOptions` |
| 用户端服务端产物 | Nuxt SSR + Nitro 2.13.4 | `nuxt.config.ts` 的 `nitro`；不能用客户端 treemap 代表服务端体积 |
| 后台浏览器产物 | Vue → Vite 8.1.5 → Rolldown 1.1.5 | [`vite.config.ts`](../../../go-backend/web/admin/vite.config.ts) 的 `build.rollupOptions`，当前 Vite 提供兼容映射 |

这些是核对时的版本，不是永久固定的架构条件。`package.json` 的版本范围、编辑器解析到的类型和顶层 `node_modules/vite` 都不能单独证明实际构建引擎：用户端顶层 Vite 是 **8.1.5**，而 builder 实际解析到其自身目录下的 **7.3.6**。插件的类型检查通过，也不能替代实际 builder 的运行验证。

在 `nuxt-i18n/` 中可检查 builder 的解析位置和版本：

```powershell
node -e 'const { createRequire } = require("node:module"); const nuxtBuilderRequire = createRequire(require.resolve("@nuxt/vite-builder")); console.log(nuxtBuilderRequire.resolve("vite/package.json")); console.log(nuxtBuilderRequire("vite/package.json").version);'
```

后台在 `go-backend/web/admin/` 核对：

```powershell
node -p 'require("vite/package.json").version'
node -p 'require("rolldown/package.json").version'
```

Nuxt 的顶层 `build` 还包含 `analyze` 等框架选项；不能把普通 Vite 示例的 `build.rollupOptions` 直接贴到 Nuxt 顶层。开发服务器的 ESM、依赖预构建和 HMR 也不能证明生产树摇、chunk 拆分和 SSR 预加载正确。

## 2. 优化必须区分的六个边界

| 边界 | 解决的问题 | 当前实现与限制 |
| --- | --- | --- |
| Tree shaking | 删除未使用且可证明无副作用的代码 | 已使用的国家、省州及富文本安全解析数据仍需保留 |
| Chunk 拆分 | 把代码组织到不同文件 | `manualChunks` 只分组；静态依赖或共享 vendor 仍可把代码带回入口 |
| 按需下载 | 用户需要时再发起模块请求 | 动态 `import()` 必须位于真正延后的执行路径；请求时机由生产浏览器验证 |
| 延迟 hydration | 推迟 Vue 接管已有 SSR DOM 和事件 | SSR 正文仍存在；仅添加 hydration strategy 不保证 loader 延后执行 |
| 资源提示 | 控制浏览器提前获取资源 | SSR `prefetch`、`modulepreload` 与客户端 NuxtLink 预取是不同路径 |
| SSR 与 payload | 保留抓取内容并复用服务端数据 | 推迟 UI 下载不会自动减少 HTML、FAQ 数据或 payload 大小 |

### 默认树摇及副作用参数

两端都保留默认树摇与依赖包的副作用声明。需要改变某个包时，先定位引用链，再验证行为与最终产物。

| 参数 | 不能照搬的原因 |
| --- | --- |
| `moduleSideEffects: 'no-external'` | 假设 external 模块没有导入副作用，并不表示严格分析所有 npm 包；已打包依赖也不会因此自动全部变小 |
| `propertyReadSideEffects: false` | 可以删掉结果未使用但会触发 getter 或异常的属性读取，可能改变运行行为 |
| `tryCatchDeoptimization: false` | Rollup 支持，但会影响依赖异常进行能力探测的代码；当前 Rolldown 1.1.5 的公开树摇选项不包含它 |

不要为整个应用声明 `moduleSideEffects: false`，或未经验证移除 CSS、polyfill、全局注册。后台保留 `rollupOptions` 兼容入口不代表两个引擎的配置语义和插件行为完全相同。

`country-region-data` 在用户端已按支持国家命名导入，位于账户/结账加载链路。支持范围及省州代码关联地址、运费、税率和 Stripe，不按地名冷热随意裁剪。后台税率页需要全球目录，目录延迟到相关页签再加载；这是推迟下载，不能算作全部产物体积消失。

## 3. 当前用户端加载责任

| 责任 | 实现入口 |
| --- | --- |
| SSR 资源清单、交互预取、vendor 拆分及分析器 | [`nuxt.config.ts`](../../nuxt.config.ts) |
| 全局入口静态依赖约束 | [`public-client-entry-javascript-dependency-boundary-plugin.ts`](public-client-entry-javascript-dependency-boundary-plugin.ts) |
| 加载分层与可见范围参数 | [`storefrontLoadingPolicy.ts`](../../app/utils/storefrontLoadingPolicy.ts) |
| 页面字典命名空间与语言分块 | [`usePageMessages.ts`](../../app/composables/usePageMessages.ts)、[`page-message-namespace-locale-loaders`](../../app/i18n/page-message-namespace-locale-loaders) 与 [`generate-page-message-namespace-locale-loaders.ts`](../../scripts/i18n/generate-page-message-namespace-locale-loaders.ts) |
| 首页 SSR 保留、下载延迟及 CSR 占位 | [`HomeDeferredSection.vue`](../../app/components/home/HomeDeferredSection.vue) 与 [`index.vue`](../../app/pages/index.vue) |
| FAQ 数据、立即管理的 head 与延迟 UI | [`PageFaqSlot.vue`](../../app/components/PageFaqSlot.vue) 与 [`PageFaq.vue`](../../app/components/PageFaq.vue) |
| 未激活页脚的语言切换 | [`StorefrontFooterWithLocaleSafeDeferredHydration.vue`](../../app/components/StorefrontFooterWithLocaleSafeDeferredHydration.vue)，供四种公共布局使用 |
| 账户首次打开、页签首次加载与实例保留 | [`SidePanel.vue`](../../app/components/SidePanel.vue) 与 [`AccountSidebarPanel.vue`](../../app/components/account/AccountSidebarPanel.vue) |
| 页头翻译、桌面导航预热、移动端入口及页脚路由数据复用 | [`SiteHeader.vue`](../../app/components/SiteHeader.vue) 与 [`useStorefrontFooterNavigationSections.ts`](../../app/composables/useStorefrontFooterNavigationSections.ts) |
| 桌面七个主导航菜单与商店加载反馈 | [`HeaderMegaMenu.vue`](../../app/components/HeaderMegaMenu.vue) |
| 移动端完整站点导航弹层 | [`MobileStorefrontSiteNavigationDialog.vue`](../../app/components/MobileStorefrontSiteNavigationDialog.vue)、[`FooterMenus.vue`](../../app/components/FooterMenus.vue)、[`FooterMenuNavigationItem.vue`](../../app/components/FooterMenuNavigationItem.vue) 与[移动端导航 Tab 和方向箭头尺寸契约](./storefront-mobile-navigation-tab-and-directional-arrow-size-contract.md) |
| 首屏稳定后的菜单资源预热与 10 秒启动兜底 | [`scheduleStorefrontPrimaryNavigationResourceWarmup.ts`](../../app/utils/scheduleStorefrontPrimaryNavigationResourceWarmup.ts) |
| 单项翻译慢请求的等待上限与过期语言任务停止 | [`warmStorefrontPrimaryNavigationMessagesWithBoundedNamespaceWait.ts`](../../app/utils/warmStorefrontPrimaryNavigationMessagesWithBoundedNamespaceWait.ts) |
| 商店菜单组件下载复用与失败重试 | [`headerPrimaryNavigationShopComponentPreloading.ts`](../../app/utils/headerPrimaryNavigationShopComponentPreloading.ts) |
| 底栏首次可信操作加载、菜单常驻与按项懒加载 | [`useStorefrontBottomDockActivation.ts`](../../app/composables/useStorefrontBottomDockActivation.ts)、[`GradientDockMenuDeferred.vue`](../../app/components/GradientDockMenuDeferred.vue) 与 [`GradientDockMenu.vue`](../../app/components/GradientDockMenu.vue) |
| HTML 与资源缓存 | [`html-cache-policies.ts`](html-cache-policies.ts)、[`route-rules.ts`](route-rules.ts) 和[缓存维护说明](README.md) |

### 顶部主导航：立即响应、稳定后预热、页面按需下载

桌面端的商城、技术、资源、支持与服务、关于我们、工具、指南共用 `HeaderMegaMenu`。移动端使用顶部单一入口，弹层直接复用页脚的路由分组、商品分类树和递归链接组件。两个端的菜单都独立于 `StorefrontClientOverlaysDeferred` 中的购物车、结账和专用商品搜索抽屉。页头与商城菜单打开的全局商品筛选由 `SiteHeader` 按需加载。

此前菜单仅由 `LazyHeaderMegaMenu v-if` 在点击后首次下载，既无空闲预热，也无下载期间的可见反馈。2026-11-17 本机访问线上中文首页，停留约 255 秒后点击技术，才发起菜单 JS/CSS 请求，本次资源响应等待约 8.9 秒；加载完成后再次打开约 53 毫秒且无新增资源请求。这是单次、本机网络条件下的排查证据，不能当作所有用户的耗时或 PageSpeed 分数。

当前契约：

| 阶段 | 行为与边界 |
| --- | --- |
| 页头首次加载 | 桌面主导航按钮随页头 SSR 输出，关闭态不渲染弹层链接。移动端只 SSR 输出一个可访问的站点导航按钮。移动端弹层和完整菜单在首次交互时加载。弹层复用页脚同一份路由与商品分类数据，并复用相同的递归链接组件，因此每个菜单目标使用与页脚一致的本地化 `href`。页脚路由链接仍在 SSR HTML 中输出，页脚 hydration 继续延迟；由服务端商品分类 API 提供的动态分类链接仅在该 API 成功返回后进入 HTML，失败时页眉导航和页脚都无法呈现这些分类链接。弹层打开时会主动请求共享商品分类数据，以补充尚未进入视口、仍未 hydration 的页脚状态。 |
| 页头初始化时刻 | 页头 DOM 的函数 ref 确认其已接管后初始化关闭监听、尺寸测量和预热调度；不等待正文组件的异步 setup，也不依赖可能被 Nuxt 根 Suspense 延后的 mounted 回调。组件卸载前后都检查取消状态。 |
| 首屏稳定后 | 桌面端从页头 DOM 接管后的初始化时刻起至少等待 2,500 ms，且最近一次观察到的 LCP 候选后安静 800 ms，再在 `requestIdleCallback` 中启动主导航预热。不支持相关 API 时按相同最短延迟使用定时器。移动端不下载桌面主导航菜单资源；Tools 仍在用户意图时预热。 |
| 启动兜底 | 桌面端从同一初始化时刻起 10,000 ms 独立启动预热，不等 `window.load`，也不再叠加 idle 超时。后台标签等待重新可见；浏览器节流、主线程阻塞仍可能推迟执行。10 秒约束启动调度，不保证资源已下载完成。 |
| 明确导航意图 | 桌面主导航按钮的 pointerenter、键盘 focus 和点击立即请求对应菜单文案；商城同时请求商店专用组件。移动端站点导航按钮的 pointerenter、键盘 focus 和点击预加载完整导航弹层。失败可在后续意图时重试。 |
| 后台预热内容 | 桌面端仅下载商店组件定义及当前语言导航使用的翻译 namespace；翻译逐项请求，单项最多等待 1,500 ms 后继续下一项，避免一个挂起请求挡住所有后续菜单。原动态 import 无法中止，超时后仍可完成合并，不能把等待上限理解为网络取消或失败缓存。英文回退和当前语言由现有翻译加载器合并。namespace 资源仍包含其原有文本，尚未细拆为逐条菜单词条。移动端页脚导航翻译随站点导航弹层打开后加载。切语言使用递增任务代次，A→B→A 也不会让旧任务恢复启动后续下载；卸载同样停止启动新项。 |
| 商城组件和数据 | 商城组件与普通菜单分离，不因点击技术等菜单而加载。预热只下载组件定义，不挂载、不提前请求组件数据或图片。商城点击后立即出现可关闭外壳及商城入口；组件未就绪时显示加载状态，下载失败可重试。主力产品异步 setup 有独立 Suspense 占位，不阻塞整个弹层。弹层主力产品使用独立锚点与紧凑布局，不能重复首页 `home-main-product-categories` ID 或覆盖首页自身间距。 |
| 具体跳转页面 | 不在定时菜单预热中加载目标页面组件、路由 payload、页面图片或全语言资源。页面仍使用 NuxtLink 的悬停／聚焦预取和点击导航。 |

移动端的站点导航按钮是 JavaScript 交互入口，Google 不需要、也不应被假定会点击它来发现链接。发现路径由 SSR 页脚的普通 `<a href>` 链接和 sitemap 提供；由于页脚本身采用可见时 hydration，页脚链接 HTML 会先于其客户端交互代码输出。商品分类来自 API，检查 SSR 时必须同时确认分类 API 成功，否则相同数据来源会让页脚和弹层都缺失该组链接。

SEO 复核依据 Google Search Central 在 2026-12-11 可访问的[JavaScript SEO 基础](https://developers.google.com/search/docs/crawling-indexing/javascript/javascript-seo-basics)、[移动优先索引说明](https://developers.google.com/search/docs/crawling-indexing/mobile/mobile-sites-mobile-first-indexing)和[可抓取链接指南](https://developers.google.com/search/docs/crawling-indexing/links-crawlable)。Google 会渲染 JavaScript，但渲染与抓取是不同阶段，不能假定爬虫会点击、滑动或输入来加载关键链接。折叠导航适合节省手机空间，前提是同一组重要页面仍能从初始 SSR HTML 的普通链接到达。面包屑只表示当前页面的祖先层级，不代替站点导航；sitemap 用于补充发现，不应成为唯一的内部链接来源。

参数唯一入口是 `STOREFRONT_PRIMARY_NAVIGATION_RESOURCE_WARMUP`。调度取消与页头生命周期绑定；商店组件下载 Promise 供预热和点击复用，失败清除缓存以允许重试。原有 7.5 秒商品分类数据预热、15 秒全局容器／其他后台任务属于不同责任，不作为菜单准备完成的信号。

PageSpeed / Lighthouse 与搜索引擎抓取没有统一的“10 秒结束”时刻。后台下载或脚本执行仍可能竞争带宽、CPU，并影响仍在发生的最大内容绘制；加载耗时和 INP 也须独立验收。禁止根据爬虫、测速 User-Agent 切换菜单行为。验收目标是页面已接管后点击立即出现有内容或加载状态的弹层，不能以单一首屏分数接受数秒无反馈。

2026-11-17 第二轮复查确认并修复了此前首页常规点击测试遗漏的边界：内页客户端 setup 仍等待完整导航 namespace；正文 async setup 会经 Nuxt 根 Suspense 延后 mounted 回调，连带延后关闭监听和预热计时；一个挂起 namespace 会阻塞全部后续预热；商城主力产品与首页重复 ID，且紧凑样式把同一个根节点误当成后代，导致桌面上下仍各有 56 px 留白。相应修复见上述初始化、导航词条快照、单项等待上限与独立锚点契约。

2026-11-17 桌面主导航改版的本地生产预览记录包含 12 个浏览器场景：桌面及 390 × 844 手机 UA／触摸仿真中，主动阻断商店组件与技术菜单翻译请求，七个菜单点击到可见约 40～117 ms；直接进入轮圈测试内页并持续挂起页面翻译时，桌面／手机约 54／50 ms，Esc 仍能关闭，中文面包屑在完整词条到达前后相同。商城下载失败重试、接口慢请求下的加载反馈／失败重试、关闭后不自动重开、快速连续切菜单后一次浏览器返回关闭、独立锚点／零紧凑内边距、完整 entry CSS 阻断下的外壳均通过。挂起第一个翻译请求时，后续 namespace 仍在约导航后 4.6 秒发起；中文→英文→中文后链接使用当前语言路由。该手机七菜单场景属于 2026-12-11 移动端单入口改版前的历史验收。

2026-12-11 移动端导航改为用户图标左侧的单一站点导航按钮。按钮和对话框关闭态不输出弹层链接；页脚导航链接仍由 SSR 输出，页脚 hydration 继续延迟。导航弹层复用页脚路由、分类树和递归链接组件。脚本 SSR 回归检查 17 个链接，实际中文首页的生产预览在打开弹层后检查了 55 个页脚／弹层 `href`，集合完全相同，含多层商品分类；关闭态 SSR HTML 中存在入口、不含弹层。弹层打开时主动加载共享商品分类，避免页脚尚未进入视口时缺少 API 分类数据。此导航不依赖爬虫点击入口；动态商品分类仍取决于分类 API 是否在 SSR 或客户端成功返回，站点地图继续覆盖公开路由。Google 搜索文档复核记录见[SEO 架构](../../../docs/design/seo/SEO_SYSTEM_ARCHITECTURE.md)。

独立内容页无操作时约导航后 2.81 秒开始空闲预热，未请求主力商品展示数据；禁用所有 idle 回调并持续挂起 `window.load` 时，约导航后 10.29 秒开始预热。另一个场景持续挂起内页翻译以保持根 Suspense 未完成，并禁用 idle 回调，仍通过 10 秒预热启动与 Esc 关闭检查。时间均含页头接管前耗时，10 秒约束从页头自身初始化时刻计算。各场景没有未捕获浏览器异常或 hydration 不一致；本地媒体缺失通过只读图片夹具隔离。以上不是手机 CPU／网速仿真，也不是线上 PageSpeed 复测。

同次验证通过调度与挂起请求／语言任务代次回归、面包屑与页脚翻译回归、脚本与 Vue 类型检查、生产构建的账户／支付静态依赖边界、关键 CSS、HTML cache 和首页 SSR 检查；首页仍有 9 个非空延迟区块，17 项延迟资源不进入 modulepreload／prefetch。浏览器脚本与记录保存在被 Git 忽略的 `nuxt-i18n/output/playwright/`：`verify-production-primary-navigation-immediate-shell-loading-failure-retry-and-warmup-deadline.js`、`verify-production-header-inner-page-hydration-stalled-translations-shop-anchors-and-slow-api-recovery.js`、`verify-production-header-warmup-deadline-while-page-translation-keeps-root-suspense-pending.js`，对应最新记录为 `primary-navigation-production-browser-verification-after-hidden-issues-fix.log`、`primary-navigation-hidden-issues-production-browser-verification.log`、`primary-navigation-root-suspense-independent-warmup-deadline-verification.log`。确定性回归通过 `npm run test:primary-navigation-resource-warmup` 执行。

### 底栏：首次可信操作加载，当前标签页常驻

2026-12-07 起，桌面与移动端首次打开页面时都不挂载底栏，也不请求底栏业务模块。首次可信点击、交互控件上的 Enter／Space 激活，或带有可信滚动输入的实际页面滚动后，在空闲期加载底栏。事件监听不阻止原操作。向上和向下滚动都生效，单独的程序滚动、滚动恢复和锚点跳转不会触发。

| 状态与操作 | 当前契约 |
| --- | --- |
| 激活调度 | `scheduleDeferredClientWork` 在零延迟任务后等待 `requestIdleCallback`，最长等待 700 ms。共享 Promise 只请求一次 JS／CSS；失败后允许下一次可信操作重试。全局 `quickbuy:open-entry` 保留其显式请求路径。 |
| 激活后菜单 | 直接显示 Tools、聊天、QuickBuy 和购物车。通过 `useState` 在当前标签页内跨 Nuxt layout 保持激活，刷新后重新等待首次操作。 |
| 响应式布局 | 小于 768 px 时底栏宽度为视口宽度减 4 px，左右各留 2 px，贴近底部安全区。图标行按原 320、390 px 金额和按钮断点布局。用户中心位于页头左侧，由 `LazyAccountSidebarPanel` 在首次打开时挂载。 |
| QuickBuy、聊天与购物车 | QuickBuy 使用 `LazyGradientDockQuickBuy`，用户点击入口后再下载。聊天弹窗由聊天按钮的悬停／焦点预热及点击路径单独加载。`CartDrawer` 仍只在购物车打开后下载。 |
| 桌面行为 | 与移动端共用首次操作激活。客户端挂载和桌面视口初始化不自动请求底栏。顶部 Tools 导航不受影响。 |

2026-12-07 的开发浏览器验证通过首次点击、真实滚动、键盘激活、桌面滚轮、程序滚动不激活、模块失败重试、跨 layout 常驻以及 320、390、767 px 横向溢出检查。生产预览冷加载没有底栏 DOM、资源请求或底栏 preload。首次操作后按共享模块 Promise 加载，点击 QuickBuy 后才加载它自己的 JS／CSS，底栏出现期间没有提前请求聊天和购物车模块。以 200 KB/s 下载、150 ms 请求延迟和 4 倍 CPU 降速复查，商城点击 event timing 为 112 ms，底栏约 1.58 秒后显示；浏览器报告的最后 LCP 候选为 5.35 秒。该本机预览缺失品牌图片、两组字体和商品分类 API，因此 LCP 不作为页面基线，生产环境也尚未复测。聊天与移动端 Tools 的独立加载边界见[底栏聊天与移动端 Tools 加载约定](./storefront-dock-chat-and-mobile-tools-loading-contract.md)。

### 底栏聊天与移动端 Tools

聊天入口位于底栏，点击直接打开客服主弹窗。聊天 JS 和 CSS 由按钮交互按需加载，等待时显示可关闭的骨架。约 5 秒后共享未读 composable 请求服务端聊天未读摘要，角标状态由服务端会话阅读游标计算。[底栏聊天与移动端 Tools 加载约定](./storefront-dock-chat-and-mobile-tools-loading-contract.md)

移动端底栏 Tools 通过 `SiteHeader` 的共享 Mega Menu 状态和事件打开现有面板。桌面端使用顶部 Tools 主导航。Tools 的焦点、指针预热及点击切换继续使用公共导航加载逻辑。

### 底栏首次操作加载方案

分阶段目标、验收顺序和生产性能边界见[底栏首次操作加载与分阶段实施计划](./storefront-bottom-dock-first-user-interaction-loading-and-staged-implementation-plan.md)。共享加载、移动端和桌面端阶段已完成开发浏览器验证。生产网络与指标回归仍待执行。

### 异步 loader 与 hydration 的先后顺序

Vue 3.5.43 的 `__asyncHydrate` 先解析异步组件 loader，再运行 hydration strategy。`defineAsyncComponent({ loader: () => import(...), hydrate: ... })` 会先请求业务 JS，即使 hydration 被推迟。

`HomeDeferredSection` 使用两层异步组件：外层 loader 只返回本地组件定义，内层才导入业务模块。接近视口、鼠标进入或键盘聚焦后激活外层，才有机会执行内层 loader。这与当前 Nuxt 原生 lazy runtime 的结构一致；仍需同时排除静态导入和 SSR 提示造成的提前请求。

SSR 首次访问与 CSR 导航必须分别验收：

- 首次 SSR 与初始接管保留完整首页正文，不能用 `ClientOnly` 或客户端 `v-if` 删除可抓取内容。
- 从其他页面导航回首页没有现成 SSR DOM；`HomeDeferredSection` 使用近视口再挂载的占位路径。最小高度保留到真实内容 mounted，锚点在占位与内容之间交接，不能重复 ID 或让主按钮找不到目标。
- Nuxt 的 `hydrate-on-visible` 面向已有 SSR DOM。FAQ 与页脚在普通 CSR 挂载时可能直接下载，不能把它描述为所有导航路径的可见范围下载门槛。
- 延迟组件的输入在接管前发生变化也可能促使 Vue 提前接管。必须检查快速切页、切语言和异步数据更新，而非只检查静止的首屏。

#### SSR 目录与公开 API 响应

公开 API 的服务端结果在 hydration 阶段复用 Nuxt payload。同一页面不能在 SSR 成功后再无条件发起相同目录请求；这样会让一次短暂的客户端网络错误覆盖服务器已经交付的选项。

目录、搜索索引和 FAQ 等公开数据统一使用 `useStorefrontPublicApiAsyncDataWithLastSuccessfulResponse`。请求 key 包含影响响应的身份，例如 API base、语言和页面 ID；Nuxt 按 key 去重并复用 hydration payload。成功的空数组或 `null` 仍是成功结果，与“尚未加载”和请求错误分开表达。

客户端同一 key 的请求错误会保留 24 小时内最近一次成功响应，并继续公开错误状态供界面反馈和重试。成功数据在 5 分钟内可复用以避免重复请求；过期后会尝试更新，更新失败时仍展示最近成功值。缓存只存于当前 Nuxt 应用的 `useState`，最多保留 40 项。服务端 `useState` 按 SSR 请求隔离，只把当前请求的数据写入页面 payload，不跨访客共享。该约定适用于公开且允许短时陈旧显示的数据。用户会话、购物车、付款状态和私有资料必须按自身授权与时效规则处理。

公开请求的规范化函数必须让网络失败和畸形响应继续抛错，不能把它们转换为空数组。只有 API 明确返回合法空结果时才显示空目录。拓扑选择、FAQ、URL 搜索目录复用此加载器。拓扑目录失败时保留已渲染的选项，并提供显式重试。

对应回归覆盖服务端拓扑目录生成后客户端同一路径请求失败的场景，检查 hydration 不重复请求且选项仍可见。修改通用加载器时，同时核对 locale/key 隔离、成功空结果、错误重试和最近成功值保留。

### SSR 资源提示：依赖内部调用顺序的兼容点

`build:manifest` 关闭 SSR 自动 `prefetch`，并关闭指定首页区块的 `preload`。NuxtLink 使用交互预取，保留实际 HTML 链接和当前页面必需的 `modulepreload`。首次点击未预取页面可能需要现场下载，应在减少无操作下载与导航等待之间验收。

当前 Nuxt renderer 的顺序为：

```text
完成 SSR HTML
  → 收集 SFC 内联样式
  → app:rendered
  → getRequestDependencies 收集并缓存样式和脚本依赖
  → 按 ~lazyHydratedModules 删除模块登记
  → 生成 preload / prefetch
```

仅依赖最后的原生 lazy 排除可能已晚于依赖缓存。首页包装与 FAQ slot 在 `app:rendered` 中提前移除特定 `ssrContext.modules` 登记；首页同时登记到 `~lazyHydratedModules`。FAQ 的排除范围是 `PageFaq.vue`、`FaqAnswerContent.vue`、`faq/DesktopFaqMasterDetail.vue`、`SafeRichText.vue` 的组件模块 ID。

这是**当前版本的兼容实现**：`~lazyHydratedModules`、模块 ID 和 renderer 顺序都依赖框架内部机制。此时内联样式已收集，不删除 SSR HTML。共享富文本正文仍须通过自身页面静态依赖获得资源；同一模块的其他使用者必须作为对照验证，不能把 FAQ 的排除逻辑扩大成全站删除共享依赖。

### SEO、富文本安全与状态保留

- FAQ 所有折叠答案继续由 SSR 输出，折叠使用 `v-show`；接口失败继续提供占位与重试。数据请求与 UI 延迟分开，不能把网络错误解释为无内容。
- 自动插入 FAQ 的 JSON-LD 由立即运行的 `PageFaqSlot` 管理，使用稳定 key `storefront-page-faq-structured-data`。内部 `PageFaq` 关闭重复输出；独立使用 `PageFaq` 默认仍输出结构化数据。切页、无 FAQ 页面和切语言后都只保留当前内容的 schema。schema 存在不代表搜索引擎承诺富结果展示。
- FAQ 内容身份还可由 `route.meta.faqPageId` 指定，不能假设每条新 URL 都必须创建新 FAQ 数据。canonical、语言和内容身份分别按现有规则解析。
- `FaqAnswerContent → SafeRichText → utils/security/safeRichText.ts → parse5` 承担 HTML 清洗、链接和媒体来源限制以及 SSR/客户端一致性。优化下载时机必须保留这条安全路径，不能用原始 `v-html` 替换解析器。需要富文本正文的页面仍可能首屏下载 parse5。
- 页脚尚未激活时切语言，旧 SSR 文本可能与新 locale 不一致。公共页脚包装只替换尚未激活的实例；已激活实例保留，让翻译正常更新且订阅邮箱草稿不丢失。
- 账户区首次打开后保留实例，页签以“首次访问才挂载 + 后续 `v-show`”保留地址等草稿。改成只按当前页签 `v-if` 会反复销毁表单。
- 当前页面导航词条需在 SSR 就绪，并通过少量导航词条快照保持接管一致；客户端不能再次 await 整个页面翻译 namespace 才让页头接管。其他分组词条在导航意图或首屏稳定后的后台预热时请求。词条缺失或失败时使用已有文字回退，不能阻塞弹层或让首屏导航退化为原始翻译 key。

### 关键 CSS 与页面翻译的加载边界

首页和轮组购买指南的服务端 HTML 只内联 `<head>` 中本地字体 preload 对应的 `@font-face`。完整字符覆盖声明留在异步 entry CSS，浏览器在声明可用后按实际文本与 `unicode-range` 请求其余字形。无脚本时使用完整样式的 `noscript` 链接。构建预检核对字体文件名、CSS 声明和磁盘资源，生产检查对 20 种语言首页与英、简中指南核对字体集合、CSP 和 gzip 体积。首页关键 CSS 加页头的预算为 16 KiB，购买指南为 20 KiB。

Nuxt I18N 按语言加载共享字典 `app/i18n/locales/<locale>.json`，它由 `app/i18n/messages/<locale>/` 生成。页面字典由 `scripts/i18n/generate-page-message-namespace-locale-loaders.ts` 按命名空间生成语言加载器，当前入口只登记 60 个命名空间加载器；选中命名空间后，浏览器和 SSR 再按当前语言读取其 JSON。页面仍在原来的 `await usePageMessages(namespace).loadPageMessages(locale)` 位置完成加载，因此 SEO head、标题、正文和 JSON-LD 会在 SSR 中读取完整译文后输出。生产检查会核对加载器与语言清单同步；完整翻译命名空间只请求当前语言，未完成的命名空间继续支持英文回退。新增或移动页面字典文件后运行 `npm run i18n:generate-page-message-namespace-loaders`，`npm run i18n:check` 会检查生成结果。

页面翻译分批迁移，按以下顺序验收每一批。

1. 找出页面正文、SEO 与共享导航分别使用的翻译键，核对已有文件和语言覆盖。页头、页脚和跨页面组件共同使用的键留在共用字典。
2. 用现有 `usePageMessages` 挂载当前页面字典。逐语言保留现有内容和回退，确认模板、服务端元数据与客户端切语言后读取同一批键。
3. 从共用源删除已迁走的键，执行 `npm run i18n:build`。生产构建校验源文件、聚合文件及页面翻译键。首页常用字符在迁移后继续参与字体分片生成与校验。
4. 使用生产预览检查目标页直达、站内导航、语言切换和无关页面的请求。导航链接使用页面长字典的场景需验证字典是否会在首页被提前下载，再逐组调整。

轮胎指南和轮组购买指南的七个子页标签已迁入 20 种语言的共享 `nav.guideTabs`。页头、页脚和指南页面共用这些标签，两份指南字典继续为指南页提供正文、描述与 SEO 文案。

#### 页面翻译补齐顺序

截至 2026-12-12，`app/i18n/page-messages/` 有 60 个命名空间，其中 58 个已补齐 20 种语言。已补齐的资源包括首页、Schwalbe 外胎选择器页面字典、隐私政策、配送页、支付页、售后政策、六个保修页面字典、商城入口 SEO、退款与取消页面字典、服务条款、Cookie 政策、公司介绍与合作页面、会员与积分三个页面、图片仓库主页面与两个图片分类页、品牌轮组辐条规格页、辐条长度计算器、编法拓扑模拟器、轮胎指南与相关工具，以及轮组测试报告和轮组购买指南入口、购买概览、安全说明、组装／定制服务、外观定制，以及塔基指南和共用选择器。其余 2 个尚未全部补齐。

按页面目录安排顺序，在目录内按可以独立验收的功能交付。跨目录共用的命名空间跟随其功能组，只维护一份。以下顺序优先覆盖购买和售后路径，纯技术参考放在后面。

| 顺序 | 页面目录与交付顺序 | 命名空间 |
| --- | --- | --- |
| 1 | `/support`。配送、支付和售后政策已完成。FAQ 界面暂缓，后续与后台编辑和发布链路一起验收。保修入口、查询和四个专题标签页已完成。 | `supportShipping`、`supportPayment`、`supportFaqs`、`supportAfterSales`、`supportWarranty`、`supportWarrantyCheck`、`warrantyDamagedLost`、`warrantyPolicy`、`warrantyAccidentalDamage`、`warrantySubmitClaim` |
| 2 | `/shop` 与 `/policies`。商城入口 SEO、退款与取消页面字典、服务条款和 Cookie 政策已完成。隐私政策用作已覆盖 20 语言的对照。 | `shopRootCollectionPageSeo`、`refundCancellation`、`terms`、`cookie` |
| 3 | `/company`。联系方式、品牌故事、认证页、工厂介绍、外观、孔型和 OEM/ODM 页已完成；下一步处理全球合作伙伴页面。合作表单与其入口一起验收。 | `companyContact`、`companyOurStory`、`companyCertificates`、`companyAboutFactory`、`companyAboutAppearance`、`companyAboutHolePatterns`、`companyOemOdm`、`companyGlobalPartners` |
| 4 | `/resources`。会员与积分的三个标签页、图片仓库主页面和两个图片分类页已完成 20 种语言。 | `resourcesMembershipMyInfo`、`resourcesMembershipLevers`、`resourcesMembershipReferral`、`resourcesPictureWarehouseShared`、`resourcesPictureWarehouseBrand`、`resourcesPictureWarehouseRiders` |
| 5 | `/guides/wheelset-buyers` 与塔基工具。入口、购买概览、安全说明、组装／定制服务、外观定制，以及塔基指南和共用选择器均已覆盖 20 种语言；塔基标准与购买指南共用统一术语。 | `guidesWheelsetBuyers`、`guidesWheelsetBuyersOverview`、`guidesWheelsetBuyersSafety`、`guidesWheelsetBuyersSample`、`guidesWheelsetBuyersAppearance`、`guidesWheelsetBuyersChooseFreehub`、`wheelsetFreehubHelper` |
| 6 | `/guides/tireguides` 与轮胎相关工具。指南入口、现有子页、胎压计算器、胎宽兼容工具、规格标识转换器、内胎指南和 Schwalbe 外胎选择器完整页面字典均已覆盖 20 种语言。 | `guidesTireguides`、`guidesTireFrameClearance`、`guidesSchwalbeTireCircumference`、`guidesSchwalbeTireSelector`、`guidesTireTubeless`、`guidesTireInstallation`、`guidesTirePressure`、`guidesTireChoose`、`guidesTireRimHelper`、`guidesTireSize`、`guidesTireInnerTube` |
| 7 | `/technology`。按轮圈、轮组、张力和组装报告验收，同时覆盖首页组装区和商品详情报告弹窗。弹窗的简中／英文专用加载分支需要随翻译改为读取当前语言。 | `supportTestReport`、`testReportRim`、`testReportWheelset`、`testReportTension`、`testReportAssembly`、`testReportDialog` |
| 8 | `/tools` 的品牌轮组辐条规格页、辐条长度计算器和编法拓扑模拟器已完成 20 种语言；应力消除工具继续按工具交付，校对单位、公式说明、数据来源和适用范围。 | `brandWheelsetSpokeSpecs`、`resourcesSpokeCalculator`、`wheelsetLacingTopology`、`guidesSpokeDislocationMechanics` |
编法拓扑模拟器的 `wheelsetLacingTopology` 字典包含 98 个界面、图示、状态和 SEO 文案键，现覆盖 20 种语言并加入完整翻译命名空间集合。已核对 16H–36H 孔数标签、18H／24H 均孔 2:1、21H G3 2:1、0X–4X 交叉、PCD 和 G3 七组直头辐条几何说明；插值变量及数字单位结构已核对。新增译文经机器翻译后修正了多种语言的辐条、编法术语和占位符。母语者最终审校仍待完成。


Schwalbe 外胎选择器的 `guidesSchwalbeTireSelector` 字典包含 288 个文案字段，现覆盖 20 种语言并加入完整翻译命名空间集合。动态插值变量已核对，Schwalbe、ADDIX、SmartGuard、Green Marathon 等官方技术名称和型号均保留原文。机器译文仍待母语者复核胎体结构、胎压、载荷和防护等级术语。

配送页试点通过标准生产构建。生产预览验证了 20 种语言的 SSR 标题和正文、法语支付页经页脚进入配送页后才请求法语配送字典、切换日语时只追加日语配送字典，以及移动端直达阿拉伯语时的 RTL 和字典请求。

支付页通过标准生产构建。生产预览验证了 20 种语言的 SSR 标题、47 条页面文案及三个本地化链接。法语首页和配送页均未请求支付字典，经配送页页脚进入支付页时只请求法语支付字典，切换日语时只追加日语支付字典。移动端直达阿拉伯语支付页时采用 RTL，只请求阿拉伯语支付字典。

售后政策通过标准生产构建。生产预览验证了 20 种语言的 SSR 标题、65 条政策文案、关键期限与费用、动态联系信息位置及本地化政策链接。法语首页和支付页均未请求售后字典，经页脚进入售后页时只请求法语字典，切换日语时只追加日语字典。移动端直达阿拉伯语售后页时采用 RTL，只请求阿拉伯语售后字典。FAQ 前台展示来自后台发布的分类和问答内容，该批继续暂缓；重新安排时会连同后台编辑、发布和缓存刷新一起验收。

保修功能组通过标准生产构建，并检查了构建生成的六类字典每类 20 个语言版本及插值占位符。生产预览验证了保修入口、查询和四个标签页在 20 种语言下的服务端标题与正文，以及四个虚拟标签路由的语言标签和阿拉伯语 RTL。首页没有提前下载保修页面字典。保修查询只加载当前语言的查询界面字典，保修页面只加载入口和当前标签页对应的字典；切换到日语时只追加入口和当前标签页的日语字典。阿拉伯语移动端只请求入口和当前标签页字典。使用本地后端响应验证了查询页展示发货信息、服务记录、错误状态及本地化日期；申请流程展示本地化成功提示，并在刷新时继续显示接口更新后的处理结果。Go 侧两组保修 API 契约测试通过。

商城入口 SEO 通过标准生产构建，首页关键 CSS 最大为 8.27 KiB gzip，预算为 16 KiB。生产预览使用模拟分类 API，验证了 20 种语言的 SSR 标题、搜索和社交元数据、canonical 以及包含 API 分类的 `CollectionPage`。法语首页未请求商城入口字典，站内进入商城时只请求法语字典，切换日语只追加日语字典。移动端直达阿拉伯语商城时采用 RTL，只请求阿拉伯语商城入口字典。连接本地后端后，商城、分类与轮组指南的英文、简中和法语组合回归共通过 27 条路由。

退款与取消页的前端字典覆盖 20 种语言，包括取消阶段、签收提示、接口状态、客服链接标签与更新日期。发布的政策章节通过后台接口读取，缺少相应语言的发布版本时显示标准政策，并标注回退正文的实际语言。后台成功保存后触发已有的异步 HTML 缓存清理。Go 测试验证保存触发清理请求，生产预览用模拟政策接口验证清理前读到旧章节、清理后读到新章节，以及 20 种语言的 SSR、签收章节优先显示和接口错误提示。浏览器中法语首页与售后页没有请求退款字典，进入退款页只加载法语字典，切换日语只追加日语字典。阿拉伯语移动端通过 RTL 和字典请求检查。标准生产构建通过，首页关键 CSS 最大为 8.27 KiB gzip。

服务条款页的 20 种语言字典保持原有 36 个文案字段，保留订单金额、法律适用范围和页面显示的更新时间。标准生产构建与 i18n:check 通过。生产预览核对 20 个语言路由的服务端标题、H1、12 个章节、页内本地化政策链接及 canonical；浏览器验证首页不请求条款字典，进入条款页才加载当前语言，切换语言只追加目标语言字典。阿拉伯语移动端沿用页面 RTL 设置。

公司认证页的 `companyCertificates` 字典含 28 个页面文案键，现已覆盖 20 种语言，并加入完整翻译命名空间列表，使页面只加载当前语言字典。产品型号和检测报告编号继续由页面组件提供。AI 二次复核核对了 UCI 赛事类别、ISO 4210、SGS 与 Intertek 测试说明、内部测试比例及三年质保文案；母语审校和 UCI／ISO 营销主张的内容负责人确认仍待完成。生产构建和路由渲染验收记录见 [`I18N-CURRENT-STATUS.md`](../../docs/notes/I18N-CURRENT-STATUS.md)。

公司介绍页默认工厂标签使用的 `companyAboutFactory` 字典现含 73 个文案、图片替代文本与 SEO 键，覆盖 20 种语言，并加入完整翻译命名空间列表。译文保留 Toray、T700/T800/T1000、UCI/ISO、R&D、OEM/ODM、CNC、-5°C、切割角度、1 克测量精度及每月 25,000 个轮圈等源数据。母语审校与制造能力主张的内容负责人确认仍待完成。生产编译、20 个本地化路由和按需字典加载验证见 [`I18N-CURRENT-STATUS.md`](../../docs/notes/I18N-CURRENT-STATUS.md)。

公司介绍页的外观标签使用 `companyAboutAppearance` 字典，含 74 个页面文案、图片替代文本、视频说明和 SEO 键，现覆盖 20 种语言并加入完整翻译命名空间列表。译文保留 UD、3K/12K、OEM/ODM 与刹车边整体 260°C 耐热规格，并区分 Logo 雕刻和刹车边激光处理。标准构建及本地化路由验收见 [`I18N-CURRENT-STATUS.md`](../../docs/notes/I18N-CURRENT-STATUS.md)。各语言的母语审校仍待完成。

公司介绍页的孔型标签使用 `companyAboutHolePatterns` 字典，含 101 个页面、交互预览、图示替代文本和 SEO 键，现覆盖 20 种语言并加入完整翻译命名空间列表。译文保留 WL/WR、PCD、ERD、孔数、2:1、G3 和四个钻孔角度，并区分轮组编法模拟与实际加工角度，说明成型和装配公差限制。新增的 18 种语言经机器翻译后，对辐条、辐条帽、编法和受力说明作了术语校正；母语审校仍待完成。验收见 [`I18N-CURRENT-STATUS.md`](../../docs/notes/I18N-CURRENT-STATUS.md)。

OEM/ODM 页面使用 `companyOemOdm` 字典，含 53 个服务说明、制造优势、项目准备清单、流程和 SEO 文案键，现覆盖 20 种语言并加入完整翻译命名空间列表。依原文保留 ISO/UCI、100% 全检和高于 ISO 4210 的标准等制造主张；这些主张仍待内容负责人确认。新增的 18 种语言经机器翻译后，对碳纤维铺层术语作了校正，母语审校仍待完成。OEM 询价弹窗复用 `companyGlobalPartners` 中的 27 个表单与合作类型词条，已新增 18 种语言的局部覆盖；该命名空间其余全球合作伙伴页面文案仍待翻译。验收见 [`I18N-CURRENT-STATUS.md`](../../docs/notes/I18N-CURRENT-STATUS.md)。

每个功能组按以下步骤交付。

1. 从实际路由和组件核对正文、按钮、错误状态、无障碍标签和 SEO 文案。以 `en.json` 的键结构为基线，用 `zh_cn.json` 辅助核对术语。后端提供的 FAQ、商品数据和地区政策分别核对其来源。
2. 在现有命名空间目录下按语言新增 JSON。校对占位符、复数规则、链接、品牌型号、单位、数值和技术术语。支付、退款、保修与安全文案逐条核对适用条件。尚未完成的语言由现有英文回退处理。
3. 运行 `npm run i18n:check`。已补齐 20 种语言并通过键覆盖验证的命名空间，可加入 `fullyTranslatedStorefrontPageMessageNamespaces`，使完整译文只请求当前语言包。改动共享词条时运行 `npm run i18n:build` 更新聚合文件，再以生产构建验证字体覆盖和首屏 CSS 预算。
4. 在生产预览检查直达、切语言、跨路由和相关弹窗。核对 SSR 正文、标题和元数据，并在浏览器确认无关路径的首屏没有新增该字典请求。每批更新实际覆盖语言和已验证页面。

译文覆盖和搜索发布分别记录。内胎工具、辐条长度计算、编法模拟器等已有独立发布规则。需要新增可索引的语言时，先核对实际渲染语言和页面内容，再同步验收 `robots`、canonical、hreflang 与 sitemap。

## 4. 最终产物与缓存的限制

依赖边界插件在 `writeBundle` 遍历入口 chunk 及其静态 `imports`，使 Nuxt 在 `generateBundle` 中追加的依赖也进入检查。账户组件、CheckoutModal、country-region-data、Zod、focus-trap、qrcode、Stripe SDK 进入此静态图会使构建失败。

这个检查不遍历动态 imports，不覆盖额外的路由/语言块、SSR head、CSS、图片、字体，也没有宣称固定体积预算。构建通过仍需用 SSR 检查与生产浏览器确认未操作时的实际请求。升级后应再次独立解析 `.output/public/` 的真实文件，确认插件记录与最终 import 图一致。

所有语言首页（`/`、`/zh_cn`、`/fr` 等）当前都是 `no-store`；hashed `/_nuxt/**` 资源仍长期缓存。曾经遇到浏览器复用旧构建 HTML、请求已删除哈希文件的情况，不能把旧页面请求失败判成当前构建的拆包错误。

其他公开内容页仍可使用 Nitro HTML cache。首页 `no-store` 不能替代全站部署时的 HTML/资源版本一致性：发布时需要清理旧 HTML cache 或保留其引用的旧资源，CDN 与浏览器缓存也要按各自层次处理。开发环境关闭 HTML cache，不足以验证生产缓存行为。

## 5. 修改与框架升级后的验收

升级 Nuxt、Vue、Vite builder、Nitro 或打包引擎，或移动延迟组件时，先核对实际解析版本，再检查以下当前源码位置；框架升级后路径也可能变化：

| 依赖源码（相对于 `nuxt-i18n/node_modules/`） | 要核对的行为 |
| --- | --- |
| `@vue/runtime-core/dist/runtime-core.esm-bundler.js` | `__asyncHydrate` 的 loader 与 strategy 顺序、更新时的提前接管 |
| `nuxt/dist/components/runtime/lazy-hydrated-component.js` | 两层包装、hydrated 事件和服务端模块登记 |
| `@nuxt/nitro-server/dist/runtime/handlers/renderer.mjs` | 内联样式、`app:rendered`、依赖缓存和 lazy 排除的先后顺序 |
| `@nuxt/vite-builder/dist/index.mjs` | 产物依赖后处理、manifest 与分析器集成；不能只按插件类型推断 |

在用户端目录执行对应检查；修改运行实现或升级依赖时再运行生产构建：

```powershell
npm run scripts:typecheck
npm run test:primary-navigation-resource-warmup
npm run test:checkout-state-province-catalog
npm run test:footer-independent-translation-loading
npm run build:analyze
npm run check:html-cache
```

`npm run build:analyze` 使用 Nuxt 生产构建，输出 `output/bundle-analysis/storefront-client-treemap.html`；每次普通构建也输出 `storefront-global-entry-dependency-summary.json`。后台同名命令输出其自己的 treemap，保持生产 mode 和字体检查，不能改用 `--mode analyze` 而遗漏 `.env.production`。

运行独立生产预览后，再让只读检查指向它与相应后端；以下地址仅为示例，应使用当前验证环境的真实端口：

```powershell
# 一个终端运行生产预览
npm run preview -- --host 127.0.0.1 --port 10340
```

```powershell
# 另一个终端运行检查
$env:HOME_SSR_URL = 'http://127.0.0.1:10340/'
npm run check:home-ssr
$env:COMPANY_ABOUT_SSR_ORIGIN = 'http://127.0.0.1:10340'
$env:COMPANY_ABOUT_FAQ_BACKEND_ORIGIN = 'http://127.0.0.1:20241'
npm run test:backend-configured-page-faq-ssr
```

生产浏览器验收至少覆盖：

1. 禁用缓存的新会话首次打开桌面和窄屏首页、胎压页、胎宽兼容页及 Schwalbe 页。先不滚动、不悬停链接，记录初始请求，再滚动激活。进入预加载边距内的区块允许立即下载，不能要求所有 FAQ 都等到滚动。
2. 检查完整 SSR 问答、标题、canonical、hreflang 与 JSON-LD；从有 FAQ 页面切到其他页面及切语言后，不遗留旧 schema。以需要富文本的 `/website/me-this-website` 和 `/website/why-this-name` 为对照，确认共享安全依赖仍能及时加载。
3. 检查 CSR 返回首页、主按钮锚点、占位高度，以及激活后的 FAQ 展开与键盘交互。
4. 四种布局分别检查未激活页脚前切语言、已激活页脚填邮箱草稿后切语言；账户页签与侧栏开关后地址草稿保留。记录 hydration 警告、控制台错误与网络失败。
5. 请求各语言首页，核对 `no-store` 与无 Nitro HTML cache 配置；构建哈希变化后验证 HTML 与资源版本一致。现有 `check:html-cache` 不能代替全部语言首页及浏览器缓存层的实测。
6. 桌面端冷缓存首次点击七个菜单时，确保无需等待菜单资源即可出现外壳和普通链接；延迟或阻断商店组件时，验证加载占位、失败重试、Escape、关闭按钮、点击外部及快速换菜单。移动端验证单一站点导航入口、按需弹层、全量链接、本地化 `href` 与页脚 SSR 链接集合一致。弹层关闭态不应输出完整弹层 DOM。不允许下载完成后自动重开已关闭的菜单。阻断完整 entry CSS 时，内联关键 CSS 仍须提供可见、可关闭的菜单。
7. 无操作时核对最早启动、LCP 候选变化、浏览器一直不空闲、`window.load` 未完成、后台标签恢复及组件卸载；普通可见页 10 秒兜底必须独立于 load 和 idle。预热不应请求目的页面、支付与账户模块；当前语言和英文回退之外的语言不应预取。切语言、CSR 导航后重复检查。

## 6. 如何解释性能证据

treemap 用于定位模块与引用关系。模块级 gzip 不能直接相加；全局入口静态图的 gzip 是涉及文件分别压缩后的和，既不是整个页面下载量，也不是服务器真实传输字节数。

按需下载会改变首次加载成本，用户打开功能后仍可能下载相同总代码。窄 viewport 不等于手机 CPU/网络仿真；本地采样和体积下降也不能直接换算为线上 LCP、INP、CLS、TTFB 或搜索排名提升。

本次复审没有新增浏览器或线上指标结论。2026-10-24 的历史测量、对照路由与限制保留在[分析报告](../../../frontend-bundle-tree-shaking-analysis-and-safe-optimization-guide.md)，避免把历史数字当作持续有效的性能承诺。
