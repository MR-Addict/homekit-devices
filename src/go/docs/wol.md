# WOL 与 PVE 电源控制

[Go 总览](../README.md) · [HomeKit 配置](homekit.md) · [OpenWrt 部署](../deploy/openwrt/wol/README.md)

`homekit-wol` 将多个目标暴露为 HomeKit 桥接配件。普通设备打开开关时发送 Magic Packet，两秒后复位。配置 PVE 或 Linux Agent 后，开关显示电源状态，支持 WOL 开机和正常关机。

## 本地运行与配置

以下命令从 `src/go/` 执行：

```sh
cp -n deploy/openwrt/wol/config.example.yaml deploy/openwrt/wol/config.yaml
go run ./cmd/homekit-wol -config deploy/openwrt/wol/config.yaml
```

`devices` 至少包含一个条目，目标电脑需要启用 BIOS 和网卡 WOL。`wol.broadcast_ip` 默认 `255.255.255.255`，`wol.port` 默认 `9`，设备可覆盖。MAC 为六字节地址，名称和 MAC 不可重复。

旧版单设备 `device:` 配置需要改为 `devices:`，从单设备升级为桥接可能需要重新配对。已有部署沿用原配置和配对目录。启用 PVE 或 Agent 不改变配件身份和配对数据。

## PVE 配置

在设备条目下配置：

```yaml
options:
  type: "pve"
  host: "192.0.2.10"
  token: "<user>@pve!<token>=<secret>"
```

`host` 为宿主机固定 IPv4 地址，使用 HTTPS 8006。程序自动发现唯一节点并缓存，多节点或发现失败时报错。Token 需要目标节点的 `Sys.Audit` 和 `Sys.PowerMgmt` 权限。在 PVE 上创建用户、角色和 Token：

```sh
pve_node='NODE_NAME'
pveum user add homekit@pve --comment 'HomeKit host power control'
pveum role add HomeKitPower --privs 'Sys.Audit Sys.PowerMgmt'
pveum acl modify "/nodes/$pve_node" --users homekit@pve --roles HomeKitPower --propagate 0
pveum user token add homekit@pve power --privsep 1 --output-format json
pveum acl modify "/nodes/$pve_node" --tokens 'homekit@pve!power' --roles HomeKitPower --propagate 0
```

将创建时返回一次的密钥写入 `token: "homekit@pve!power=<secret>"`，仅保存在被忽略的实际配置中，权限为 `0600`。已有用户、角色或 Token 时复用。

## PVE 状态与故障

每 5 秒查询状态。API 成功表示运行；API 错误或 ICMP 可达表示管理异常，HomeKit 读取返回通信错误；API 无响应且连续三轮 ICMP 无响应时判定离线。

开机后 API 恢复显示开启，关机后检测离线显示关闭。关机使用 PVE 正常关机流程。状态转换最长等待 5 分钟，同方向重复请求合并，转换期间拒绝反向请求。

## Linux Agent 配置

```yaml
options:
  type: "agent"
  host: "192.0.2.10"
  token: "<token>"
  port: 32045
```

`port` 可省略，默认 `32045`。Agent 安装与协议见 [Linux power-agent](../deploy/linux/power-agent/README.md)。Agent 不参与 HomeKit 配对；开机使用 WOL，关机使用 HTTP API。状态检测、离线确认和转换规则与 PVE 相同。
