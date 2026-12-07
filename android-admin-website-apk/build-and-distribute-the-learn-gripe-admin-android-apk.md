# H-GRIPE 管理后台 Android APK

APK 通过支持 Trusted Web Activity 的 Android 浏览器打开 `https://admin.learn.gripe`。登录、权限、上传下载和业务读写由线上后台和浏览器处理。后台页面随 Web 部署更新。

项目架构、单一业务事实源和禁止新增独立手机后台的约束见 [安卓 APK 项目现状与范围说明](安卓管理后台APK现状、唯一事实源、禁止新增手机适配与后续发布步骤说明.md)。

GitHub 已发布当前可下载的 [Android 预览版 0.1.0](https://github.com/tanzanite2025/H-gripe-theme/releases/tag/android-admin-preview-v0.1.0)。它使用预览包名和调试签名。正式签名 APK 需先配置本文件列出的 Actions secrets，再运行 GitHub Actions 发布流程。

## 构建和安装试装包

使用 JDK 17 或 21、Android SDK Platform 36 和 Android SDK Build Tools 35.0.0 或 36.1.0。将 `ANDROID_HOME` 指向 Android SDK，然后在本目录运行以下命令。

```powershell
.\gradlew.bat assembleDebug
```

APK 位于 `build/outputs/apk/debug/learn-gripe-admin-website-apk-debug.apk`。试装包包名为 `gripe.learn.admin.preview`，支持 Android 7.0 及以上。建议使用较新的 Chrome。网站关联通过时可隐藏网址栏，当前线上入口会显示浏览器网址栏。

## 正式签名与全屏

正式发布须使用包名 `gripe.learn.admin` 和长期保管的同一把 Android 签名密钥。APK 通过仓库内的 GitHub Actions 发布流程构建并上传为 GitHub Draft Release。工作流构建的正式 APK 使用仓库签名密钥生成并验证签名，同时将 APK、SHA-256 校验文件和签名证书指纹上传到该 Draft Release。

在 GitHub 仓库的 **Settings → Secrets and variables → Actions** 中配置以下 repository secrets。签名 keystore 必须事先生成并备份。`ANDROID_RELEASE_KEYSTORE_BASE64` 是 keystore 文件字节的标准 Base64 编码，其他三项是密钥库密码、密钥别名和该密钥的密码。

```text
ANDROID_RELEASE_KEYSTORE_BASE64
ANDROID_RELEASE_KEYSTORE_PASSWORD
ANDROID_RELEASE_KEY_ALIAS
ANDROID_RELEASE_KEY_PASSWORD
```

配置完成后，在 GitHub Actions 中手动运行 **Build and upload signed H-GRIPE admin Android APK**，并从 `master` 分支运行。版本号和 Release tag `android-admin-v<versionName>` 取自 `build.gradle`。同一版本只能发布一次，升级时先提高 `versionCode` 和 `versionName`。

工作流创建 Draft Release 后，取得附上的 `*-certificate-sha256.txt` 内容，在服务器为同一包名 `gripe.learn.admin` 发布 Android 应用关联文件，并从公网核对 HTTP 状态、JSON 内容和 `Content-Type: application/json`。应用关联配置并验证成功后，再到 GitHub 将 Draft Release 发布。正式升级继续沿用完全相同的应用包名和签名证书。签名 key 丢失会导致现有安装版无法由新版本原位升级，因此应保留多份离线备份。

本机未配置正式签名密钥时，可以用 `./gradlew.bat assembleRelease` 构建本机待签名包。该包仅用于检查 Android 构建，不得上传成用户可安装的正式 APK。

在后台域名的 `/.well-known/assetlinks.json` 发布以下内容，将示例指纹替换成正式 APK 的证书指纹。该路径需要直接返回 HTTP 200 和 `Content-Type: application/json`。

```json
[
  {
    "relation": ["delegate_permission/common.handle_all_urls"],
    "target": {
      "namespace": "android_app",
      "package_name": "gripe.learn.admin",
      "sha256_cert_fingerprints": ["替换为正式 APK 的 SHA-256 签名证书指纹"]
    }
  }
]
```
