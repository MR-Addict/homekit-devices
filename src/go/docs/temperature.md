# 温度传感器

[Go 总览](../README.md) · [HomeKit 配置](homekit.md) · [OpenWrt 部署](../deploy/openwrt/temperature/README.md)

`homekit-temperature` 提供 HomeKit 温度配件，读取 Linux thermal sysfs，默认每 30 秒更新。

## 本地运行

以下命令从 `src/go/` 执行：

```sh
go run ./cmd/homekit-temperature -list-sensors
cp -n deploy/openwrt/temperature/config.example.yaml deploy/openwrt/temperature/config.yaml
go run ./cmd/homekit-temperature -config deploy/openwrt/temperature/config.yaml
```

`-list-sensors` 不需要配置，不启动 HomeKit。传感器通过 thermal zone 的 `type` 识别，`thermal_zone0` 不一定是 CPU。

## 配置

| `temperature` 字段 | 说明 |
| --- | --- |
| `name` | 传感器名称，默认“路由器温度” |
| `path` | 必填，thermal zone 的 `temp` 文件路径 |
| `interval` | 正数时长，默认 `30s` |

读数为整数千分之一摄氏度，转换为 HomeKit 默认范围 0–100°C。读数无效或超范围时返回错误；运行中读取失败保留最后有效值并设置 `StatusFault`，恢复后清除故障。名称不影响默认序列号和配件 ID。
