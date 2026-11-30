# Storefront Chat Side Handle and Mobile Tools Loading Contract

本文档定义顾客聊天入口、底部菜单和顶部 Tools 导航在桌面端与移动端的职责边界。实现和回归检查都按本文档执行，避免把聊天按需加载、底栏延迟加载和顶部导航预热混在一起。

## 决策范围

- 聊天关闭时，页面显示一个独立的轻量侧边聊天入口。
- 独立入口使用与聊天面板收起手柄方向一致的左向 Chevron 箭头；箭头为绿色，浅色主体页面上用绿色描边和轻微外沿保持可见。
- 聊天打开后，独立入口隐藏，`WhatsAppChatModal` 内部现有侧边手柄继续负责聊天面板的展开与收起。
- 底部菜单移除 Chat 按钮，原位置改为 Tools。
- 移动端移除顶部第一行的 Tools 图标，移动端底部菜单成为 Tools 的入口。
- 桌面端保留顶部主导航中的 Tools 文字入口；桌面底部菜单只提供同一个功能的辅助入口时，必须使用同一份 Mega Menu 状态。
- 不复制工具菜单、不复制聊天面板，也不改变现有聊天和底栏的动态导入边界。

## 当前组件职责

| 组件或状态 | 职责 | 不负责的事情 |
| --- | --- | --- |
| `StorefrontChatEntryHandle` | 聊天关闭时提供全局可发现的打开入口；显示延迟读取的未读提示 | 不导入聊天面板，不控制聊天收起状态 |
| `GradientDockMenuDeferred` | 移动端只输出轻量入口，桌面端客户端挂载后加载完整底栏 | 不提前加载聊天模块 |
| `GradientDockMenu` | 用户中心、Tools、QuickBuy、购物车四个底栏动作；Tools 使用站点图标集的 `lucide:wrench` | 不再持有聊天入口或聊天未读计数 |
| `useChatWidget` | 保存 `currentConversation`、`isChatOpen`、`isChatCollapsed`，并触发 overlay 激活 | 不负责入口样式 |
| `StorefrontClientOverlaysDeferred` | 延迟挂载 overlay 容器；收到聊天状态后继续由内部 watcher 动态导入聊天面板 | 不在首屏导入 `WhatsAppChatModal` |
| `WhatsAppChatModal` | 欢迎页、客服选择、消息和聊天内部折叠手柄 | 不承担聊天关闭状态下的全局入口 |
| `SiteHeader` / `HeaderMegaMenu` | 维护顶部导航、Mega Menu、遮罩、Escape 和导航资源预热 | 不复制底栏按钮 |
| `usePrimaryMegaNavState` | 让顶部和底部 Tools 按钮共享 `activeMegaNavId` | 不负责渲染菜单 |

## 状态与加载时序

### 手机端首屏闲置

1. `StorefrontChatEntryHandle` 只输出按钮、内联 SVG 和必要 CSS。
2. `GradientDockMenuDeferred` 只输出收起态底栏手柄。
3. 不下载 `WhatsAppChatModal`、聊天子组件或完整 `GradientDockMenu` 业务模块；现有 `StorefrontClientOverlays.client.vue` 仍可按全局约 15 秒 idle 策略加载，但它只建立 overlay 状态监听，不会因此加载聊天面板。
4. 未读数量沿用现有约 5 秒后的延迟统计；读取聊天存储的代码通过动态模块加载，不能进入首屏同步依赖。

### 手机端打开聊天

1. 点击独立侧边入口。
2. 先发出 `quickbuy:close-all`，再调用 `openChat({ showAgentList: true })`。
3. `openChat` 激活 `StorefrontClientOverlaysDeferred`，设置 `currentConversation`。
4. `StorefrontClientOverlays.client.vue` 只在 `currentConversation` 存在时动态导入 `WhatsAppChatModal.vue`。
5. 独立入口因 `isChatOpen` 变为真而隐藏；聊天内部手柄接管展开和收起。

### 手机端关闭或收起聊天

- 收起只改变 `isChatCollapsed`，聊天模块和内部手柄继续保留。
- 关闭会清空 `currentConversation`，聊天面板卸载，独立入口重新出现。
- 同一个浏览器会话再次打开聊天时复用已缓存的动态模块，不应产生重复下载。

### 桌面端

1. `GradientDockMenuDeferred` 在客户端挂载后立即加载完整底栏，继续保持当前桌面契约。
2. 桌面端不显示移动端收起箭头。
3. 顶部 Tools 文字入口继续保留，作为主导航和键盘导航入口。
4. 若使用底栏 Tools，按钮必须通过现有 `SiteHeader` 的 Mega Menu 状态和事件打开同一个 Tools 面板。
5. 桌面端聊天入口同样使用独立侧边入口；打开后仍由聊天内部手柄负责收起。

## Tools 入口通信契约

底栏不能直接导入或渲染 `HeaderMegaMenu.vue`。底栏按钮只发送带有明确 section id 的事件：

- `site-header:warm-mega-nav`：焦点或指针意图发生时预热现有导航资源。
- `site-header:toggle-mega-nav`：点击时调用现有 `toggleMegaNav('tools')`。

`SiteHeader` 在现有客户端导航初始化阶段注册和清理事件监听。`activeMegaNavId` 使用共享状态，使顶部按钮、底部按钮、Escape、遮罩点击和路由跳转始终同步 `aria-expanded`。

## 性能保护条件

- 独立聊天入口不得静态导入 `WhatsAppChatModal.vue`。
- 独立聊天入口不得为了显示按钮而调用客服 API、加载客服目录或提前创建 overlay；全局 overlay 容器的既有 idle 加载仍由 `StorefrontClientOverlaysDeferred` 管理。
- 聊天未读计数必须延迟执行；不能把完整 `GradientDockMenu` 的认证和聊天存储依赖搬回移动端首屏。
- 移动端底栏仍由 `GradientDockMenuDeferred` 管理，点击手柄、QuickBuy 事件和明确向下滚动意图继续复用同一个动态 import Promise。滚动意图必须来自最近 1.5 秒内可信的向下输入：正向滚轮、手指／指针向上移动至少 8 px，或向下滚动键；任意点击、反向滚轮、合成事件、程序滚动、恢复位置和锚点跳转本身不能触发下载。
- Tools 按钮的显示不能触发 Mega Menu 内容预加载；只有焦点、指针或点击意图才沿用 `SiteHeader` 现有预热逻辑。
- 所有新 CSS 必须使用固定尺寸、边框和安全区规则，避免入口出现后改变首屏内容布局。

## 无障碍与交互要求

- 独立入口必须有本地化 `aria-label` 和 `title`。
- 聊天打开时独立入口从可访问树移除，避免同时出现两个相同功能的按钮。
- 聊天内部手柄继续更新 `aria-expanded`、`aria-controls` 和收起/展开文案。
- 底部 Tools 必须有本地化名称、`aria-haspopup="dialog"`、`aria-controls="header-primary-mega-menu"` 和同步的 `aria-expanded`。
- Escape、遮罩点击和路由导航关闭 Tools 后，底部按钮的状态必须立即同步。
- `prefers-reduced-motion: reduce` 下，入口和聊天手柄都不能强制播放长动画。

## 分步实施顺序

1. 新增 `StorefrontChatEntryHandle.vue`，只实现轻量入口、聊天打开调用和延迟未读计数。
2. 把入口挂到全局应用层，确认聊天关闭时显示、打开时隐藏，且不触发聊天模块下载。
3. 从 `GradientDockMenu.vue` 移除 Chat 按钮、聊天状态和未读计数逻辑，保留用户中心、Tools、QuickBuy 和购物车。
4. 新增共享 Mega Menu 状态和明确的 SiteHeader 事件工具。
5. 在 `SiteHeader.vue` 注册外部 Tools 预热/切换事件，并移除移动端顶部 Tools 图标；桌面顶部 Tools 保留。
6. 在 `GradientDockMenu.vue` 原 Chat 位置加入 Tools 按钮，复用共享状态和现有 Mega Menu。
7. 更新加载契约文档和聊天系统文档，记录组件责任及桌面/移动差异。
8. 执行类型检查、生产构建和浏览器回归。

## 验收清单

### 手机端

- [ ] 首屏闲置 17 秒不请求 `WhatsAppChatModal`、聊天子组件或聊天 CSS，也没有这些模块对应的 preload；现有约 5 秒后的未读统计可以只加载聊天存储小模块。
- [ ] 侧边入口可见、可聚焦、可本地化识别；使用绿色左向 Chevron 箭头和可见描边，底栏不再出现 Chat。
- [ ] 点击侧边入口后聊天模块和必要 CSS 各请求一次。
- [ ] Chat 打开、收起、展开、关闭时入口和内部手柄没有重复或消失错误。
- [ ] 再次打开聊天不重复下载动态模块。
- [ ] 底栏展开后显示用户中心、Tools、QuickBuy、购物车。
- [ ] 点击底栏 Tools 打开原 Mega Menu，Escape 和遮罩关闭后状态同步。
- [ ] 最近可信向下手势后的页面滚动到 96 px 并停止约 220 ms 时加载完整底栏；任意点击后跟随的程序滚动、反向滚轮、程序滚动、恢复位置和锚点跳转不会单独触发下载。

### 桌面端

- [ ] 客户端挂载后完整底栏直接显示，不显示移动箭头。
- [ ] 顶部 Tools 文字入口继续存在并可键盘操作。
- [ ] 底栏 Tools 和顶部 Tools 打开同一个 Mega Menu，不出现两份菜单状态。
- [ ] 聊天侧边入口可见；打开后只保留聊天内部手柄。

### SSR、性能和产物

- [ ] SSR HTML 与 hydration 后的入口结构稳定，无 hydration mismatch。
- [ ] 入口出现不会改变首屏主内容尺寸或产生 CLS。
- [ ] `WhatsAppChatModal.vue` 仍属于 intent-only 动态模块。
- [ ] 生产产物没有为聊天入口生成意外的同步大依赖。
- [ ] 生产预览必须使用同一批构建产物；动态 chunk 不得出现 `ERR_CONNECTION_REFUSED`。
