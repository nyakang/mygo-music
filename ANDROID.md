# Android 开发与测试

应用包名为 dev.egoist.music，最低 Android 8.0。项目使用 Go 版本见 go.mod，另需 Bun、JDK 21、Android SDK 36、Build Tools 36 和 NDK r27d。使用 go tool mygo doctor 确认环境。

## Windows 构建

已配置 JAVA_HOME、ANDROID_HOME、ANDROID_NDK_HOME 及 Bun 的环境可直接运行以下命令。

~~~powershell
./scripts/android.ps1
./scripts/android.ps1 -Arch amd64
~~~

当前开发机的独立工具目录可用以下命令指定。

~~~powershell
./scripts/android.ps1 -ToolsRoot E:/cache/mygo-android
~~~

产物位于 build/android，arm64 对应手机，amd64 对应 x86_64 模拟器。安装 APK 后，在右上角插件页点加号即可从 ZIP 导入。将 examples/demo-plugin 中的文件压缩为 ZIP 可测试，根目录应含 plugin.json。切换顶部音源到 Demo 后点播放。示例曲目使用同一个本地音频文件。

当前 APK 和 AAB 均使用调试密钥。正式发行前在 mygo.config.ts 的 android 下指定 keystore 和 keyAlias，使用 MYGO_ANDROID_KEYSTORE_PASSWORD 和 MYGO_ANDROID_KEY_PASSWORD 提供密码，勿提交密钥。调试版与正式版签名不同，卸载会清除私有数据。

## 验收记录

- Android 15 x86_64 模拟器已验证安装、打开、ZIP 安装 Demo、切换音源、发起播放及系统媒体暂停。模拟器禁用了音频输出，仅验证媒体状态。模拟器进程退出后未验证恢复。后续间距和导入调整仅通过编译和 Go 测试检查。
- ARM64 构建和签名校验通过。尚无真机测试结果。需要实测音频、通知、焦点、蓝牙、后台切歌和连续锁屏 60 分钟。
- 导入目录会复制到应用私有数据，不会同步原始目录变化。下载写入私有 downloads 并加入本地库。
- 真实登录、网络串流和离线下载、插件自定义界面、播客和电台仍需端到端验证。MediaStore 同步、持久化下载队列、导出、Android 离线语音转写及通知封面待实现。
