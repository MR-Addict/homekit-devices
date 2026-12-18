# Go HomeKit 服务

一个 Go 模块包含五个程序。四个 HomeKit 服务分别配对和保存数据，`power-agent` 运行于受控主机。

| 程序 | 功能 | 使用说明 | OpenWrt 部署 |
| --- | --- | --- | --- |
| `homekit-wol` | 多设备 WOL；可选 PVE / Linux Agent 状态检测与正常关机 | [WOL / PVE](docs/wol.md) | [WOL 部署](deploy/openwrt/wol/README.md) |
| `homekit-temperature` | 读取 Linux thermal 温度传感器 | [温度传感器](docs/temperature.md) | [温度部署](deploy/openwrt/temperature/README.md) |
| `homekit-chromecast` | Chromecast HomeKit 电视遥控器与 Remote v2 CLI | [Chromecast](docs/chromecast.md) | [Chromecast 部署](deploy/openwrt/chromecast/README.md) |
| `homekit-c260` | Tapo C260 实时视频、音频监听与快照 | [摄像头配置](docs/c260.md) | [C260 构建与部署](docs/c260.md#构建与部署) |
| `power-agent` | Linux 正常关机 HTTP 服务 | [Agent 安装与协议](deploy/linux/power-agent/README.md) | 运行于目标主机 |

共享字段和路径规则见 [HomeKit 配置](docs/homekit.md)，安装与维护见 [OpenWrt 部署](deploy/openwrt/README.md)。

## 依赖与准备

需要 Go 1.26.0+、`patch`；测试需要 C 编译器、`pkg-config` 和 libopus 开发包；构建脚本需要 `upx`。C260 构建还需要 Zig、`make`、`curl`、`shasum`。以下命令从 `src/go/` 执行：

```sh
./scripts/prepare-hap.sh
./scripts/prepare-atvremote.sh
```

依赖源码生成到被 Git 忽略的 `third_party/`，不手动编辑。补丁说明见 [补丁维护](patches/README.md)。

## 构建与检查

```sh
go test ./...
go vet ./...
./scripts/build-openwrt.sh
./scripts/build-c260.sh
./scripts/build-power-agent.sh amd64
```

| 脚本 | 输出 | 目标 |
| --- | --- | --- |
| `build-openwrt.sh [amd64\|arm64]` | `bin/homekit-{wol,temperature,chromecast}-linux-<arch>` | Linux，默认 `arm64` |
| `build-c260.sh [amd64\|arm64]` | `bin/homekit-c260-linux-<arch>` | Linux，默认 `arm64`，静态链接 libopus |
| `build-power-agent.sh [amd64\|arm64]` | `bin/power-agent-linux-<arch>` | Linux，默认 `amd64` |

脚本共用 `scripts/build-common.sh`，使用 `-trimpath -buildvcs=false`、`-ldflags='-s -w -buildid='`，构建后以 `upx --best --lzma` 压缩。UPX 压缩适用于 Linux 目标；其他 Go 平台可设置 `GOOS`、`GOARCH`。
