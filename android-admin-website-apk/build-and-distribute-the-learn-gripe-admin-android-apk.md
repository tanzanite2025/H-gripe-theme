# H-GRIPE 管理后台 Android APK

APK 通过支持 Trusted Web Activity 的 Android 浏览器打开 `https://admin.learn.gripe`。登录、权限、上传下载和业务读写由线上后台和浏览器处理。后台页面随 Web 部署更新。

项目架构、单一业务事实源和禁止新增独立手机后台的约束见 [安卓 APK 项目现状与范围说明](安卓管理后台APK现状、唯一事实源、禁止新增手机适配与后续发布步骤说明.md)。

GitHub 已发布可下载的 [Android 预览版 0.1.0](https://github.com/tanzanite2025/H-gripe-theme/releases/tag/android-admin-preview-v0.1.0)。正式签名 APK 已通过 GitHub Actions 上传到 [Android 0.1.0 Draft Release](https://github.com/tanzanite2025/H-gripe-theme/releases/tag/untagged-0d1ce292ff30f21b3736)。预览版使用预览包名和调试签名，正式版使用 `gripe.learn.admin` 和固定的正式签名密钥。

## 构建和安装试装包

使用 JDK 17 或 21、Android SDK Platform 36 和 Android SDK Build Tools 35.0.0 或 36.1.0。将 `ANDROID_HOME` 指向 Android SDK，然后在本目录运行以下命令。

```powershell
.\gradlew.bat assembleDebug
```

APK 位于 `build/outputs/apk/debug/learn-gripe-admin-website-apk-debug.apk`。试装包包名为 `gripe.learn.admin.preview`，支持 Android 7.0 及以上。建议使用较新的 Chrome。网站关联通过时可隐藏网址栏，当前线上入口会显示浏览器网址栏。

## 正式签名与全屏

正式发布须使用包名 `gripe.learn.admin` 和长期保管的同一把 Android 签名密钥。APK 通过仓库内的 GitHub Actions 发布流程构建并上传为 GitHub Draft Release。工作流构建的正式 APK 使用仓库签名密钥生成并验证签名，同时将 APK、SHA-256 校验文件和签名证书指纹上传到该 Draft Release。

上述正式密钥已生成，四项签名配置已写入仓库 Actions secrets。正式 keystore 保存在当前 Windows 用户文档目录 `H-GRIPE-Admin-Android-Signing`。同目录的 `h-gripe-admin-release-signing-credentials.dpapi.xml` 使用当前 Windows 账户加密密钥库密码和密钥密码。应将 keystore 与恢复文件一起另行备份。该恢复文件由生成它的 Windows 账户解密。

新环境配置时，需要将以下四项值写入 GitHub 仓库 **Settings → Secrets and variables → Actions**。`ANDROID_RELEASE_KEYSTORE_BASE64` 是 keystore 文件字节的标准 Base64 编码，其他三项是密钥库密码、密钥别名和该密钥的密码。

```text
ANDROID_RELEASE_KEYSTORE_BASE64
ANDROID_RELEASE_KEYSTORE_PASSWORD
ANDROID_RELEASE_KEY_ALIAS
ANDROID_RELEASE_KEY_PASSWORD
```

配置完成后，在 GitHub Actions 中手动运行 **Build and upload signed H-GRIPE admin Android APK**，并从 `master` 分支运行。版本号和 Release tag `android-admin-v<versionName>` 取自 `build.gradle`。同一版本只能发布一次，升级时先提高 `versionCode` 和 `versionName`。

当前正式签名证书 SHA-256 指纹为 `08:46:2F:CC:13:8F:5C:A2:69:AB:94:F0:84:14:95:08:76:78:17:AF:F8:7E:0F:CA:16:70:FA:A9:38:67:8B:7E`。相同指纹已经写入管理后台静态资源 `go-backend/web/admin/public/.well-known/assetlinks.json`。GitHub Actions 打包产生的 Draft Release 附有 `*-certificate-sha256.txt` 指纹文件。需将此后台构建部署到线上后，从公网确认该路径返回 HTTP 200、对应应用关联 JSON 和 `Content-Type: application/json`，再发布 GitHub Draft Release。

正式升级继续沿用完全相同的应用包名和签名证书。签名密钥丢失会导致现有安装版无法由新版本原位升级，因此必须保留多份密钥备份及可恢复的密码记录。

本机未配置正式签名密钥时，可以用 `./gradlew.bat assembleRelease` 构建本机待签名包。该包仅用于检查 Android 构建，不得上传成用户可安装的正式 APK。

管理后台的 `/.well-known/assetlinks.json` 由 Vite 的 `public` 目录发布。当前签名证书、包名和指纹已写入该 JSON。新签名密钥或新应用包名发布前，必须更新 JSON，并在公网核验该路径的 HTTP 200 响应、JSON 内容和 `Content-Type: application/json`。

```json
[
  {
    "relation": ["delegate_permission/common.handle_all_urls"],
    "target": {
      "namespace": "android_app",
      "package_name": "gripe.learn.admin",
      "sha256_cert_fingerprints": [
        "08:46:2F:CC:13:8F:5C:A2:69:AB:94:F0:84:14:95:08:76:78:17:AF:F8:7E:0F:CA:16:70:FA:A9:38:67:8B:7E"
      ]
    }
  }
]
```
