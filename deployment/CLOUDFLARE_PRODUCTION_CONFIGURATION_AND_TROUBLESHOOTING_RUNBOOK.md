# Cloudflare 生产配置与故障排查责任文档

本文是本系统 Cloudflare Zone 的配置基线。它说明 Cloudflare 负责什么、应用代码已经负责什么、哪些功能默认开启、哪些功能默认关闭，以及出现异常时的检查顺序。

本文适用于用户端 storefront、后台 admin 和它们对应的生产域名。实际域名以 Ops 中的 domain binding、DNS 记录和部署环境为准。

## 使用原则

- Cloudflare Dashboard 的实际状态以线上读取结果为准。后台 Cloudflare 页面只显示授权、Zone、DNS、代理/TLS 和 Cache Rules 的实时读取结果。
- 本文的默认策略优先保护页面性能、缓存正确性、交易数据新鲜度和搜索引擎可达性。
- 每次只修改一个 Cloudflare 功能。记录 Zone、主机名、路径、旧值、新值、操作者、时间和验证结果。
- 修改后必须从公开 CDN 域名验证。只访问源站无法证明 Cloudflare 的代理、WAF、缓存和 HTML 改写状态。
- 修改 Cloudflare 后发现异常，先保留 Ray ID、时间、主机名、路径、国家、User-Agent、HTTP 状态和命中的规则名称，再调整规则。

## 系统边界

```text
浏览器
  -> Cloudflare DNS / CDN / WAF / TLS
  -> Caddy edge reverse proxy
  -> Nginx web container
  -> Nuxt storefront 或 Go API
```

### Cloudflare 负责

- 公网 DNS、代理、TLS 证书和网络层 DDoS 防护。
- WAF 托管规则、边缘速率限制和安全事件记录。
- 静态资源和公开媒体的边缘缓存。
- 根据明确批准的规则执行挑战或阻断。

### 应用和源站负责

- 登录、购物车、结账、库存、价格、订单和上传授权。
- API 的 `no-store`、认证响应和业务限流。
- Nuxt SSR、i18n Cookie、HTML cache 和 HTML cache purge。
- CSP、Trusted Types、Turnstile 页面集成和应用级安全响应头。
- Lighthouse 站点质量检测和性能预算。

### 相关代码和文档

| 责任 | 事实来源 |
| --- | --- |
| CDN、WAF、源站保护、客户端 IP、上传边界 | [`deployment/EDGE_SECURITY_RUNBOOK.md`](EDGE_SECURITY_RUNBOOK.md) |
| HTML cache、静态资源 cache 和路由策略 | [`nuxt-i18n/config/storefront/route-rules.ts`](../nuxt-i18n/config/storefront/route-rules.ts) |
| HTML `no-transform`、CSP 和 Cloudflare HTML 改写兼容 | [`nuxt-i18n/server/plugins/20-content-security-policy.server.ts`](../nuxt-i18n/server/plugins/20-content-security-policy.server.ts) |
| Cloudflare 后台实时状态和配置提醒 | [`go-backend/web/admin/src/views/services/CloudflareService.vue`](../go-backend/web/admin/src/views/services/CloudflareService.vue) |
| Cloudflare Zone、DNS、SSL/TLS 和 Cache Rules 读取 | [Zone、DNS 和 SSL/TLS 读取](../go-backend/internal/service/live_domain_configuration_reader.go) · [Cache Rules 读取](../go-backend/internal/service/cloudflare_cache_rules_service.go) |
| Lighthouse LCP、INP、CLS 和性能结果 | `go-backend/internal/service/lighthouse_runner_service.go` |

## Cloudflare 默认配置基线

状态含义如下。

- **必须开启** 表示生产 Zone 的默认基线。
- **必须关闭** 表示当前应用不应默认使用该功能。
- **按需开启** 表示只有完成范围、性能、隐私和回滚验证后才能使用。

| Cloudflare 功能 | 默认状态 | 配置要求 | 验证方法 |
| --- | --- | --- | --- |
| DNS 代理 | 必须开启 | storefront 和 admin 公网主机使用代理。源站地址不能直接暴露给公网。 | 公开请求出现 `Server: cloudflare` 和 `CF-RAY`，源站直连被防火墙拒绝。 |
| SSL/TLS 加密模式 | 必须开启 | 使用 **Full (strict)**。每个公开别名都必须有有效证书。 | 公开 HTTPS 返回成功，源站证书链有效，HTTP/HTTPS 跳转符合边缘策略。 |
| 托管 WAF 规则 | 必须开启 | 开启托管规则。自定义规则必须以真实安全事件为依据，并记录例外范围。 | 用 Ray ID 在 Security Events 中找到实际命中规则。 |
| 网络层 DDoS 防护 | 必须开启 | 保持提供商默认网络层防护。 | Security Events 和站点可用性检查没有异常阻断。 |
| 边缘速率限制 | 必须开启 | 优先覆盖登录、验证码、密码重置、注册、上传和高成本 API。不要对公开 SSR HTML 设置过低限制。 | 使用两个公网网络测试，确认客户端 IP 识别正确，重复请求返回预期的 `429` 或挑战。 |
| Brotli 和 HTTP/2 或 HTTP/3 | 必须开启 | 由 Cloudflare 为支持的客户端提供压缩和现代协议。 | 通过公开域名检查 `content-encoding`、协议和静态资源加载。 |
| Web Analytics RUM / Browser Insights | 必须关闭 | 当前系统已有 Lighthouse 合成检测。Cloudflare RUM 会注入 Beacon JS 并上报真实用户数据。只有明确需要现场数据时才重新评估。 | HTML 不包含 `static.cloudflareinsights.com/beacon.min.js`，Network 中没有 `/cdn-cgi/rum`。 |
| “启用，排除欧盟的访问者数据” | 必须关闭 | 该选项仍会对非欧盟用户注入 Beacon JS。它不能消除前台下载、解析和执行开销。 | Cloudflare Web Analytics 的 Manage site 中确认选中 **Disable**。 |
| Cloudflare JavaScript Detections | 前台建议关闭 | 有独立开关时关闭。Cloudflare 普通 Bot Fight Mode 自动开启此项。应用用 `no-transform` 防止 HTML 注入，并保留 CSP 和 Trusted Types。 | 页面无 Cloudflare Detection 注入，CSP 控制台没有新增违规。 |
| Rocket Loader | 必须关闭 | Nuxt 已管理模块执行顺序、延迟加载和 CSP。Rocket Loader 可能改变脚本时序。 | 生产构建和公开页面的脚本顺序没有被边缘改写。 |
| Auto Minify | 已弃用 | 生产构建已经压缩资源。若历史 Zone 仍有启用项，按 [Cloudflare 的旧配置关闭指南](https://developers.cloudflare.com/speed/optimization/content/troubleshooting/disable-auto-minify/) 检查和关闭。 | 历史配置中的 `css`、`html`、`js` 为 `off`。 |
| Mirage 或 Polish | 按需开启 | 当前图片由 Nuxt IPX、Sharp 和 `/_ipx/**` 缓存策略负责。启用前必须验证图片尺寸、格式、缓存键和首屏图像。 | 对首屏图片、响应头、缓存命中和 LCP 做前后对比。 |
| Zaraz 或第三方脚本自动注入 | 必须关闭 | 第三方脚本必须经过应用、隐私、CSP 和性能审查。 | HTML、CSP 和 Network 中没有未登记的第三方脚本。 |
| Turnstile | 按需开启 | 只在明确的注册、登录、上传或高风险操作中使用。不要把 Turnstile 全站注入。 | 受保护操作能完成验证，普通页面没有 Turnstile 脚本请求。 |
| Bot 管理和挑战 | 按需开启 | admin 和明显滥用路径可以使用挑战。storefront 必须保持搜索引擎和公开指南可达。 | Googlebot、Bingbot、GPTBot 等公开探针返回 `200`，真实用户登录和支付可用。 |

## Dashboard 标签页对应关系

后台 **服务中心 → Cloudflare** 顶部提供配置快捷入口。选择 Zone 后，站点级链接打开对应站点，账户级链接打开该 Zone 所在账户。Web Analytics 和 Zaraz 页面内还需确认所操作的站点。

| Cloudflare 标签页 | 本系统处理方式 | 关键检查 |
| --- | --- | --- |
| **DNS** | storefront 和 admin 主机保持代理。源站地址只允许来自 Cloudflare 或受信任边缘。 | 记录类型、代理状态、目标地址和源站防火墙。 |
| **SSL/TLS** | 使用 Full (strict)。保持证书有效。 | 加密模式、证书覆盖范围、HTTPS 响应和 HTTP 跳转。 |
| **Security / WAF** | 开启托管规则。自定义规则以事件证据为依据。 | Ray ID、命中规则、动作、例外范围和误伤路径。 |
| **Security / DDoS** | 保持网络层防护。 | 可用性、事件记录和源站连接数。 |
| **Security / Bots** | storefront 不做全站挑战。admin 和高风险路径按需使用。 | 搜索探针、登录、结账和上传。 |
| **Security / JavaScript Detections** | 在安全设置筛选 Bot traffic。有独立开关时建议关闭前台注入。 | HTML 是否出现 Detection 注入，CSP 是否产生新错误。 |
| **Caching / Cache Rules** | 动态、认证和上传路径绕过。静态资源和成功的 IPX 衍生资源缓存。 | `CF-Cache-Status`、`Age`、`Cache-Control`、Cookie 和完整查询字符串。 |
| **Speed / Settings → Content Optimization** | Rocket Loader 建议关闭。Auto Minify 的历史设置按官方 API 指南处理。 | 脚本顺序、资源内容、协议、压缩和性能采样。 |
| **Analytics / Web Analytics** | Web Analytics RUM 默认选择 Disable。 | HTML、Network、`/cdn-cgi/rum` 和前后台提示。 |
| **Tag Management / Settings** | 没有使用 Zaraz 管理脚本时关闭 Auto-inject script。 | HTML、CSP、脚本来源和数据流向。 |

## 缓存规则基线

### 必须绕过边缘缓存的路径

以下路径和响应必须保持动态或私有状态。

- `/api/**`
- `/r/**`
- `/health` 和内部健康检查
- `/_internal/**`
- admin 页面、登录、账户、购物车、结账和订单页面
- 所有上传入口和带认证头或账户 Cookie 的响应
- 商品详情 HTML `/products/**` 以及对应语言前缀
- 首页 `/`，因为它可能根据 i18n Cookie 做语言选择

Cloudflare Cache Rule 不得覆盖源站的 `private`、`no-store` 或认证响应策略。不要通过忽略 Cookie 的方式缓存用户专属内容。

### 可以缓存的资源

- `/_nuxt/**`
- `/fonts/**`
- 内容寻址的静态图片、图标、公开媒体和测试报告资源
- 成功的 `/_ipx/**` 图片衍生资源

`/_ipx/**` 的缓存键必须包含完整路径和查询字符串。不要缓存 `429`、`4xx` 或 `5xx` 响应。图片源站、IPX、Sharp 和 CDN 规则必须一起验收。

### `no-transform` 约束

应用会在 HTML 响应中保留 `Cache-Control: no-transform`。这条策略用于避免 Cloudflare JavaScript Detection 等功能改写 HTML，也用于保持 CSP 和 Trusted Types 的一致性。

不要为了让 Web Analytics 或 JavaScript Detection 自动注入而删除这条策略。需要使用这些功能时，必须先完成独立的 CSP、性能、缓存和回滚评估。

## Web Analytics RUM 处理规则

Cloudflare Web Analytics RUM 与 Lighthouse 的职责不同。

- Lighthouse 在受控环境中执行合成测试，适合发布前比较和回归。
- Cloudflare RUM 在真实用户浏览器中采集 LCP、CLS、INP 和页面加载数据。
- 当前前端的 LCP `PerformanceObserver` 只用于安排首屏后的导航资源预热，不是 RUM 上报器。
- 当前仓库没有发现独立的 `web-vitals` 上报实现。

如果系统只需要现有的 Lighthouse 检测，Cloudflare Web Analytics 应保持 **Disable**。如果业务确实需要真实用户数据，应先完成以下工作。

1. 明确需要的指标、保留期限、地区范围和隐私说明。
2. 评估 Beacon JS 下载、解析、执行和 `/cdn-cgi/rum` 请求的性能成本。
3. 确认 CSP 允许的脚本源和连接源，并检查 `no-transform` 对自动注入的影响。
4. 在测试 Zone 做启用前后对比，至少记录移动端 LCP、INP、CLS、HTML 字节数和脚本请求数。
5. 记录启用方式和回滚步骤。生产环境不要同时使用自动注入和手动 Beacon 片段。

## 故障排查顺序

```mermaid
flowchart TD
  A[页面或接口异常] --> B{DNS 或 TLS 是否失败}
  B -->|是| C[检查 DNS 代理、证书、SSL/TLS Full strict]
  B -->|否| D{Cloudflare 是否返回 403 或挑战}
  D -->|是| E[用 Ray ID 查 Security Events 和命中规则]
  D -->|否| F{响应是否来自错误缓存}
  F -->|是| G[检查 Cache Rules、Cache-Control、Cookie 和 purge]
  F -->|否| H{HTML 是否被改写或多了脚本}
  H -->|是| I[检查 Web Analytics、JS Detection、Rocket Loader 和 no-transform]
  H -->|否| J{源站是否返回错误或超时}
  J -->|是| K[检查 Caddy、Nginx、Nuxt、Go API 和源站日志]
  J -->|否| L[检查浏览器 CSP、Network、LCP、INP 和业务流程]
```

### DNS、TLS 和代理

1. 查询公开 DNS，确认记录指向 Cloudflare 代理而不是直接公开源站。
2. 请求 HTTPS，记录状态、`CF-RAY`、`Server`、`Location`、证书和 `Server-Timing`。
3. 使用正确的 Host 访问源站验证防火墙边界。源站不应接受来自任意公网地址的业务请求。
4. 检查每个别名的证书和 SSL/TLS 模式。不要用 Flexible 修复源站证书问题。

### WAF、挑战和 403

1. 保存 Ray ID、UTC 时间、请求方法、主机名、路径和 User-Agent。
2. 在 Security Events 中找到实际命中的规则和动作。
3. 区分 WAF 阻断、Bot 挑战、JavaScript Detection 和源站返回的应用级 `403`。
4. 对公开 storefront 和 SEO 路径不要按 User-Agent 做全面放行。User-Agent 可以伪造。
5. 只对已经确认的路径、方法、国家或会话范围设置例外，并在验证后记录回滚条件。

### 缓存错误

1. 先请求公开页面并记录 `CF-Cache-Status`、`Age`、`Cache-Control`、`ETag`、`Vary` 和 `Set-Cookie`。
2. 检查该 URL 是否命中 `/api/**`、`/products/**`、`/_internal/**` 或认证响应的绕过策略。
3. 检查 Cache Rule 是否覆盖源站的 `no-store`、`private` 或 `no-transform`。
4. 修改缓存规则后按完整 URL 和语言前缀分别 purge，再重新请求冷缓存和热缓存。
5. 对图片同时检查完整查询字符串、内容类型、尺寸、IPX 响应和 4xx/5xx 是否被缓存。

### 前台性能或额外脚本

1. 查看 HTML 是否出现 `static.cloudflareinsights.com/beacon.min.js`、`beacon.min.js`、`/cdn-cgi/rum` 或未登记的第三方脚本。
2. 在浏览器 Network 中确认脚本的启动时间、传输大小、执行时间和是否处于 LCP 前关键链路。
3. 检查 CSP 控制台，确认是否有 Cloudflare 注入脚本、Trusted Types 或连接请求被阻止。
4. 检查 Cloudflare Web Analytics、JavaScript Detection、Rocket Loader 和 Zaraz 是否被意外打开。
5. 用相同设备、网络和页面重复 Lighthouse 或浏览器性能采样，比较 LCP、INP、CLS、HTML 字节数和脚本数量。

### 快速公开验证

下面的 PowerShell 检查只访问公开 CDN 域名。它适合在每次 Cloudflare 变更后保存输出，不替代浏览器 Network 和 Cloudflare Security Events。

```powershell
$publicUrl = 'https://learn.gripe/'
$response = Invoke-WebRequest -Uri $publicUrl -UseBasicParsing

[PSCustomObject]@{
  Status = $response.StatusCode
  Server = $response.Headers['Server']
  Ray = $response.Headers['CF-RAY']
  CacheStatus = $response.Headers['CF-Cache-Status']
  CacheControl = $response.Headers['Cache-Control']
  HasCloudflareBeacon = $response.Content -match 'static\.cloudflareinsights\.com|beacon\.min\.js|/cdn-cgi/rum'
}
```

预期结果取决于是否批准了 Web Analytics。默认基线是 `HasCloudflareBeacon = False`，公开 HTML 不出现 Cloudflare Beacon，动态页面保留应用定义的缓存策略。

### 公开 SEO 和业务流程

通过真实公开 CDN 域名验证以下请求。

```text
GET /robots.txt       User-Agent: Googlebot
GET /robots.txt       User-Agent: GPTBot
GET /sitemap.xml      User-Agent: Bingbot
GET /guides/...       User-Agent: PerplexityBot
GET /                  普通浏览器，无 Cookie
GET /products/...     普通浏览器，无 Cookie
```

要求公开 robots、sitemap、指南和商品路由返回预期状态，并且首页、登录、购物车、结账和上传流程可以完成。公开路径被挑战时，优先检查 Security Events 和 Bot 规则。页面加载后的提示无法修复 DNS、TLS、WAF 或源站不可达问题。

## 变更和回滚

### 变更前

- 导出或截图当前 Zone、DNS、SSL/TLS、WAF、Cache Rules、Web Analytics 和 Bot 设置。
- 记录当前公开首页和一个商品页的响应头、HTML 脚本列表、LCP、INP 和 CLS。
- 明确变更范围、预计影响、验证 URL 和回滚动作。

### 变更后

- 先验证 DNS、TLS 和公开首页，再验证 API、登录、购物车、结账和上传。
- 检查 HTML 改写、Beacon JS、CSP、Cache-Control、CF-Cache-Status 和 `Set-Cookie`。
- 用至少一个桌面环境和一个移动网络重复性能采样。
- 在后台 Cloudflare 页面刷新实时读取结果，并把 Cloudflare 控制台状态与公开请求结果放在同一条变更记录中。

### 回滚条件

出现以下任一情况时，优先恢复上一个已验证配置。

- 公开页面出现未登记脚本或 Beacon 请求。
- LCP、INP、CLS 或首屏 HTML 大小出现无法解释的回归。
- 认证、购物车、结账、订单或上传响应进入共享缓存。
- SEO 探针返回 `403`、挑战、错误缓存或错误重定向。
- CSP、Trusted Types、支付、OAuth 或 Turnstile 出现新增错误。

## 官方文档

- [Cloudflare Web Analytics 启用方式](https://developers.cloudflare.com/web-analytics/get-started/)
- [Cloudflare Web Analytics 常见问题](https://developers.cloudflare.com/web-analytics/faq/)
- [Cloudflare Cache-Control 说明](https://developers.cloudflare.com/cache/concepts/cache-control/)
- [本项目 Edge Security Runbook](EDGE_SECURITY_RUNBOOK.md)
