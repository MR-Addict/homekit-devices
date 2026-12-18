# HomeKit 通用配置

[Go 总览](../README.md) · [OpenWrt 部署](../deploy/openwrt/README.md)

四个 HomeKit 程序通过 `-config FILE` 指定 YAML 文件，默认读取当前目录的 `config.yaml`。配置缺失时报错，不回退到示例。

## 共享字段

| `homekit` 字段 | 说明 |
| --- | --- |
| `name` | Apple Home 中的名称 |
| `pin` | 八位数字或 `3-2-3` 格式，不能使用 HomeKit 保留 PIN |
| `storage_path` | 配对数据目录，升级时保留 |
| `listen_address` | TCP 监听地址，格式为 `host:port` |
| `interfaces` | HomeKit 服务使用的网络接口，如 `["br-lan"]` |
| `serial_number` | 配件序列号，多实例分别设置 |
| `manufacturer`、`model`、`firmware` | 配件元数据；`manufacturer` 默认 `homekit-devices`，`firmware` 默认 `1.0.0` |

多个服务使用不同监听端口和独立配对目录，并分别添加到 Apple Home。客户端需要访问所选 LAN 接口的 mDNS UDP 5353 和各服务 TCP 端口。

## 默认值与示例配置

| 程序 | 名称 | PIN | 存储目录 | 监听地址 |
| --- | --- | --- | --- | --- |
| WOL | `Wake Targets` | `466-37-726` | `./db` | HAP 默认地址 |
| 温度 | `路由器温度` | `466-37-726` | `./temperature-db` | HAP 默认地址 |
| Chromecast | `Chromecast` | `466-37-726` | `./chromecast-db` | `:32044` |
| Tapo C260 | `C260` | 必填 | 必填 | `:32045` |

所有 `config.example.yaml` 显式设置 `pin: "466-37-726"`、端口 `32042`–`32045` 和 `/etc/homekit-<应用>/db`。示例中的名称、接口、地址和传感器路径按实际环境填写。

## 相对路径

- WOL、温度的相对 `homekit.storage_path` 以进程工作目录为基准。
- Chromecast 的相对存储、证书和私钥路径以配置文件所在目录为基准。

部署使用绝对路径。实际配置由 Git 忽略；含 Token 的配置和私钥使用 `0600` 权限。升级和回滚保留配置、配对目录及凭据。
