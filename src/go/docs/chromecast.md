# Chromecast 控制

[Go 总览](../README.md) · [HomeKit 配置](homekit.md) · [OpenWrt 部署](../deploy/openwrt/chromecast/README.md)

`homekit-chromecast` 通过 Android TV Remote v2 控制 Chromecast with Google TV。HomeKit 提供电视配件、遥控按键和应用输入源，CLI 提供遥控命令。开启为唤醒，关闭为待机；状态来自 Chromecast，不代表电视屏幕状态。

## 本地运行与配对

以下命令从 `src/go/` 执行：

```sh
cp -n deploy/openwrt/chromecast/config.example.yaml deploy/openwrt/chromecast/config.yaml
go run ./cmd/homekit-chromecast -config deploy/openwrt/chromecast/config.yaml pair
go run ./cmd/homekit-chromecast -config deploy/openwrt/chromecast/config.yaml status
go run ./cmd/homekit-chromecast -config deploy/openwrt/chromecast/config.yaml serve
```

`pair` 输入设备显示的六位配对码，最多等待两分钟。只有 `pair` 创建 Remote v2 身份，启动和升级不生成或轮换凭据。已有身份可复制 `cert.pem` 和 `key.pem` 到配置路径，私钥权限 `0600`，目录权限 `0700`。Remote v2 配对与 Apple Home 配对独立；服务启动后在 Apple Home 使用配置 PIN 添加配件。

## HomeKit 电视遥控器

电视配件支持开关 Chromecast、方向、确认、返回、退出（Android HOME）、播放/暂停、快进/快退、上一项/下一项；遥控器右下角 `i` 对应 Android HOME。扬声器服务提供相对音量增减和静音。普通按键不主动唤醒设备。选择应用输入源时先唤醒 Chromecast 再启动应用，当前输入源根据设备上报的前台包名匹配。应用名称由 YAML 管理，在 Apple Home 中只读。HomeKit 不提供文本输入、语音或长按操作，这些操作使用 CLI。

从旧开关版本升级时保留 Remote v2 凭据和 HomeKit 存储目录。Apple Home 仍显示开关时，移除旧配件后使用原 PIN 重新添加。

## 配置

配置使用严格 YAML，只包含一个文档。`discover`、`keys` 不需要配置；其他命令读取配置。`-config` 位于命令前，省略命令时运行 `serve`。

| 字段 | 说明与默认值 |
| --- | --- |
| `chromecast.host` | 必填，设备 IP 或主机名，不含端口 |
| `chromecast.api_port` | 可选 Remote v2 端口，省略或 `0` 使用默认端口 |
| `chromecast.cert_path` | 默认 `./chromecast-credentials/cert.pem` |
| `chromecast.key_path` | 默认 `./chromecast-credentials/key.pem`，不能与证书路径相同 |
| `chromecast.power_mode` | 默认 `toggle`，支持 `toggle` 和 `discrete` |
| `control.interval` | 状态快照间隔，默认 `5s` |
| `control.timeout` | 普通操作和握手超时，默认 `5s` |
| `control.transition_timeout` | 电源转换超时，默认 `15s` |

三个时长必须为正数。相对凭据和存储路径以配置文件所在目录为基准，见 [HomeKit 配置](homekit.md)。

可选顶层 `apps` 定义应用输入源。每项 `id` 为稳定正整数，`name` 为显示名称，`launch` 为应用 ID 或链接，`package` 为设备上报的前台应用包名；字段不能为空，`id` 和 `package` 不能重复。修改配置后重启服务。

```yaml
apps:
  - id: 1
    name: "YouTube"
    launch: "https://www.youtube.com"
    package: "com.google.android.youtube.tv"
  - id: 2
    name: "哔哩哔哩"
    launch: "yst://com.xiaodianshi.tv.yst"
    package: "com.xiaodianshi.tv.yst"
```

部分 Google TV 版本不支持按包名启动，上述入口使用应用链接。包名和链接按实际安装应用填写，可用 `status` 或 `watch` 的 `app` 字段确认前台包名。

## 控制与状态

```sh
homekit-chromecast -config config.yaml on
homekit-chromecast -config config.yaml off
homekit-chromecast -config config.yaml status
homekit-chromecast -config config.yaml watch
homekit-chromecast discover
homekit-chromecast keys
homekit-chromecast -config config.yaml key DPAD_CENTER
homekit-chromecast -config config.yaml key -hold 2s DPAD_DOWN
homekit-chromecast -config config.yaml text '搜索文本'
homekit-chromecast -config config.yaml launch com.google.android.youtube.tv
homekit-chromecast -config config.yaml volume up 2
homekit-chromecast -config config.yaml mute
homekit-chromecast -config config.yaml voice audio.pcm
```

`key -hold` 位于按键名之前，最大 30 秒。`text` 需要先在 Chromecast 打开输入框。`launch` 支持应用 ID 和链接。`voice` 读取原始 8 kHz、单声道、16 位小端 PCM，最长 60 秒，文件名 `-` 表示 stdin，不接受 WAV。CLI 不是 Cast 媒体发送器，播放/暂停使用遥控按键。

`power_mode: toggle` 在状态与目标不同时发送 POWER，未知状态拒绝切换；`discrete` 使用 WAKEUP/SLEEP。断线时返回通信错误，重连不自动开关设备或重放命令。服务运行时 CLI 命令转发给运行中的服务，未运行时使用独立连接；`pair` 需要先停止服务。`status` 中未知状态为 null；命令发送成功不代表应用或音量已生效。

升级保留 Remote v2 凭据和 HomeKit 存储目录，重新构建并重启服务即可，无需重新配对。`HOMEKIT_CHROMECAST_DEBUG=1` 输出连接和命令耗时日志。
