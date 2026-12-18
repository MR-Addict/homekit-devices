# WOL / PVE OpenWrt 部署

[通用安装与维护](../README.md) · [应用使用与配置](../../../docs/wol.md)

## 配置准备

选择 `app='wol'`，复制 `config.example.yaml` 为 `config.yaml`，填写目标 MAC、子网广播地址和 LAN 接口。示例监听端口为 `32042`，配对目录为 `/etc/homekit-wol/db`。

普通设备不配置 `options`。PVE 目标添加 `type: "pve"`、固定 IPv4 `host` 和 `token`；Linux Agent 目标添加 `type: "agent"`、固定 IPv4 `host` 和 `token`，`port` 默认 `32045`。Agent 先按 [Agent 安装说明](../../linux/power-agent/README.md) 部署。含 Token 的配置保持 `0600` 权限。

## 验收

- 普通 WOL：触发后目标唤醒，开关两秒后复位。
- PVE / Agent：状态读取正确；正常关机后检测离线，WOL 开机后恢复运行。
- 服务重启后配对保留，Apple Home 控制和通知正常。
