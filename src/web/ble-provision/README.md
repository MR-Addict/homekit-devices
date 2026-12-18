# BLE 配网页面

[项目首页](../../../README.md) · [HomeSpan 设备](../../homespan/README.md)

为 [HomeSpan 设备](../../homespan/README.md) 配置 Wi-Fi，支持设备失去 Wi-Fi 后重新配置。

## 使用

使用支持 Web Bluetooth 的桌面 Chrome 或 Edge，在 HTTPS 或 localhost 环境打开页面。Safari 不原生支持 Web Bluetooth。

打开 [在线配网页面](https://MR-Addict.github.io/homekit-devices/)，或启动本地开发服务器。

1. 搜索并连接设备。设备名以 `HS-Fan-`、`HS-Lamp-`、`HS-WOL-` 或 `HS-IRTV-` 开头，后四位用于区分设备。
2. 首次连接验证 OTA 密码，默认 `ota`。
3. 填写 Wi-Fi 名称和密码并保存。新版固件验证后回填已保存凭据，旧固件需要手动填写。
4. 设备确认保存后页面显示设置完成，随后设备重启并连接 Wi-Fi。完成提示不表示已联网，输入错误时可重新连接修改。

SSID 最多 32 个 UTF-8 字节，密码最多 64 个 UTF-8 字节；开放网络密码留空。联网后按 HomeSpan 指南完成 HomeKit 配对。

## 凭据处理

验证成功的 OTA 密码保存在当前浏览器 localStorage；Wi-Fi 凭据只在当前页面会话中回填，不保存到浏览器持久存储，不上传服务器。

BLE 服务通过应用层 OTA 密码验证操作，当前特征值不要求 BLE 配对或加密连接。密码 `ota` 已公开，仅避免误操作。

## 开发与测试

需要 Node.js 26 和 pnpm 12。以下命令从 `src/web/ble-provision/` 执行：

```sh
pnpm install --frozen-lockfile
pnpm dev
pnpm test
pnpm build
```

## 发布

推送到 `main` 或手动触发 `Deploy GitHub Pages` 工作流，构建 `dist/` 并发布到 `gh-pages` 分支。
