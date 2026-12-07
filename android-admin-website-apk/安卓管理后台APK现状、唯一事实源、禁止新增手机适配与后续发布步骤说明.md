# 安卓管理后台 APK 现状、唯一事实源、禁止新增手机适配与后续发布步骤

**本文件规定安卓后台 APK 的项目边界。后续实现、维护和交付均须遵守本文件。** APK 负责打开现有管理后台。项目目标是复用后台的同一套页面、接口、权限和业务数据，避免产生第二套手机页面或第二条数据路径。

## 架构决定

- **唯一业务事实源**是现有后台 Go API 及其读写的业务数据库。账号、权限、订单、商品、客服和设置都继续由这套服务负责。
- **唯一后台界面**是 `go-backend/web/admin/` 内现有的 Vue 3 管理后台。APK 通过 Android Trusted Web Activity 打开 `https://admin.learn.gripe`，由 Chrome 渲染线上已经部署的这个后台。
- **共享页面更新**沿用现有网站部署。后台 Vue 页面上线后，安卓入口加载同一网站的当前页面。APK 工程不复制后台网页、组件、表单、业务逻辑、翻译或页面数据。
- **不新增业务数据流。** APK 不增加业务数据库、数据副本、移动端缓存、离线写入队列、同步服务或数据导入导出路径。业务变更仍由现有后台发给现有 Go API。
- **现有手机布局**是后台已有移动侧栏、共享弹窗和响应式页面的一部分。这个 APK 项目不以“针对 APK 做 UI 适配”为由另开移动页面。

## 当前实现状态

截至 2026-12-07，仓库内 `android-admin-website-apk/` 已有 Android 工程、TWA 启动入口、应用图标、可重复运行的 Gradle Wrapper 和发布说明。

- 入口网址为 `https://admin.learn.gripe`。
- 应用显示名称为“H-GRIPE 管理后台”。正式应用包名为 `gripe.learn.admin`，本机试装调试包包名为 `gripe.learn.admin.preview`。
- 最低系统版本为 Android 7.0（API 24）。需要支持 Trusted Web Activity 的 Android 浏览器，试装验证使用 Chrome。
- Android 调试版和正式版均已在 JDK 21 与 Android SDK Platform 36 环境下构建成功。正式 APK 使用包名 `gripe.learn.admin` 和正式发布签名密钥。
- 调试 APK 已安装到 Android 模拟器，并确认启动后进入现有后台登录页面。没有使用员工账号执行真实登录，也没有逐项验证后台业务操作。
- 已生成供本机试装的 APK：`build/outputs/apk/debug/learn-gripe-admin-website-apk-debug.apk`。此 APK 使用 `gripe.learn.admin.preview` 包名和本机构建的调试签名，不能替代或升级正式版。
- Android APK 工程、发布边界和 GitHub Actions 发布工作流已提交并推送到 GitHub `master` 分支。
- 调试 APK 已作为公开预发布版本上传到 [GitHub Android 预览版 0.1.0](https://github.com/tanzanite2025/H-gripe-theme/releases/tag/android-admin-preview-v0.1.0)，并附有 SHA-256 文件。该预览包只能使用预览包名安装。
- 正式签名密钥已创建并保存在仓库外的本机私有目录，四项签名配置已写入 GitHub Actions secrets。当前 Windows 用户文档目录保留有 keystore 和 DPAPI 密码恢复文件。
- 正式签名 APK 已由 GitHub Actions 构建、验签并上传到 [Android 0.1.0 Draft Release](https://github.com/tanzanite2025/H-gripe-theme/releases/tag/untagged-0d1ce292ff30f21b3736)，并附带 APK、SHA-256 校验文件及签名证书指纹文件。此 Draft Release 仍待正式发布。
- 当前正式签名证书 SHA-256 指纹为 `08:46:2F:CC:13:8F:5C:A2:69:AB:94:F0:84:14:95:08:76:78:17:AF:F8:7E:0F:CA:16:70:FA:A9:38:67:8B:7E`。该指纹已配置在后台静态资源 `go-backend/web/admin/public/.well-known/assetlinks.json`。
- 检查 `https://admin.learn.gripe/.well-known/assetlinks.json` 得到 HTTP 200，但响应类型仍为 `text/html`。当前 APK 因此通过 Chrome 自定义标签页打开，并显示网站地址栏。
- 当前没有为正式包配置或交付正式签名密钥，也没有发布正式的 Android 应用关联文件。构建任务没有部署服务器配置。

## 明确禁止新增手机适配

除非用户以后明确修改本项目边界，**不得为这个 APK 新做一套手机后台 UI，也不得借 APK 名义启动全后台移动端改造**。这条约束包括：

- 不创建第二套 Android 原生业务页面或 Android 专属后台前端。
- 不复制现有管理后台的路由、表单、商品、订单、客服和设置模块来维护手机版。
- 不新增按手机和桌面分别维护的同一业务页面、组件、流程或接口。
- 不新增只为了移动端 APK 服务的 API、业务数据库、持久化副本、离线缓存写入、队列或数据同步链路。
- 不以构建 APK 为理由逐个模块重排、重写或重做现有后台 UI。

如日后用户明确要求改进某项交互，只能先修改其所属的**现有共享后台页面或共享组件**，使其继续服务同一后台和同一 API。范围仅限那项具体交互；未经用户重新明确授权，不延伸成全后台手机适配，也不创建重复 UI。

## 后续步骤

### 本机试装

在 `android-admin-website-apk/` 下运行 `./gradlew.bat assembleDebug`，将生成的 APK 安装到 Android 设备。该步骤用于核对 TWA 能否打开登录页和呈现现有后台。真实账号权限、登录、上传下载和具体业务操作仍需在具备相应测试账号和环境时验证。

### 正式分发准备

如需发布正式 APK，应使用稳定保管的正式 Android 签名密钥，以包名 `gripe.learn.admin` 构建并签名。仓库内的 GitHub Actions 发布流程会把签名后的 APK、SHA-256 校验文件和签名证书指纹打包上传为 GitHub Draft Release。版本号取自 `build.gradle`。升级版必须继续使用相同的包名和签名，调试密钥不能用于正式发布。

正式 APK 已上传到 GitHub Draft Release。下一步将包含 `assetlinks.json` 的现有后台构建部署至线上，确认 `https://admin.learn.gripe/.well-known/assetlinks.json` 从公网返回包名 `gripe.learn.admin`、该签名指纹和 `Content-Type: application/json`。应用关联通过之后再发布 GitHub Release。

Android 关联生效后，TWA 才能将该网站认定为对应 App 的可信全屏内容。关联之前应按当前 Chrome 自定义标签页带地址栏的实际效果交付和验证。

### 发布范围

正式签名密钥的选择和保管、服务器应用关联文件的部署、APK 的正式对外分发和正式版本升级，均属于新的正式交付动作。实施这些步骤时只处理签名、网站关联、构建和分发，不顺带扩展成手机 UI 工程。

## 构建说明

构建与 GitHub Draft Release 发布步骤见 [`build-and-distribute-the-learn-gripe-admin-android-apk.md`](build-and-distribute-the-learn-gripe-admin-android-apk.md)。Android APK 发布工作流为 [build-and-upload-signed-android-admin-apk-to-github-release.yml](../../.github/workflows/build-and-upload-signed-android-admin-apk-to-github-release.yml)。本文件规定产品架构、唯一事实源和禁止新做全后台手机适配的边界。构建文档与本文件不一致时，以本文件规定的项目边界为准。
