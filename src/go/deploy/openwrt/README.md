# OpenWrt 部署

[Go 总览](../../README.md) · [HomeKit 配置](../../docs/homekit.md)

每个应用使用独立二进制和 procd 服务。构建脚本默认输出 Linux ARM64 程序并 UPX 压缩；用 `uname -m` 确认路由器为 `aarch64`，其他架构可向构建脚本传入 `amd64` 或 `arm64`。温度服务需要可读的 thermal sysfs。

| 应用 | 配置准备与验收 | 示例 TCP 端口 | 持久目录 |
| --- | --- | --- | --- |
| WOL / PVE | [WOL 部署](wol/README.md) | 32042 | `/etc/homekit-wol/` |
| 温度 | [温度部署](temperature/README.md) | 32043 | `/etc/homekit-temperature/` |
| Chromecast | [Chromecast 部署](chromecast/README.md) | 32044 | `/etc/homekit-chromecast/` |
| Tapo C260 | [C260 部署](../../docs/c260.md) | 32045 | `/etc/homekit-c260/` |

## 构建与准备

以下命令从 `src/go/` 执行。将 `ROUTER_HOST` 替换为路由器地址，`app` 设置为 `wol`、`temperature`、`chromecast` 或 `c260`。构建需要 `upx` 和对应脚本依赖。

```sh
set -eu
router='root@ROUTER_HOST'
app='wol'
service="homekit-$app"
if [ "$app" = c260 ]; then ./scripts/build-c260.sh; else ./scripts/build-openwrt.sh; fi
cp -n "deploy/openwrt/$app/config.example.yaml" "deploy/openwrt/$app/config.yaml"
chmod 600 "deploy/openwrt/$app/config.yaml"
```

按对应指南填写配置。多个服务使用不同端口和独立配对目录；客户端需要访问路由器 LAN 的 mDNS UDP 5353 和各服务 TCP 端口。

## 首次安装

用于尚未部署的应用。上传选定应用的文件：

```sh
test -f "deploy/openwrt/$app/config.yaml"
scp -O "bin/$service-linux-arm64" "$router:/tmp/$service.new"
scp -O "deploy/openwrt/$app/$service.init" "$router:/tmp/$service.init"
scp -O "deploy/openwrt/$app/config.yaml" "$router:/tmp/$service.config.yaml"
ssh "$router"
```

在路由器 shell 中设置相同的 `app` 后安装：

```sh
set -eu
app='wol'
service="homekit-$app"
mkdir -p "/etc/$service"
chmod 700 "/etc/$service"
cp "/tmp/$service.new" "/usr/bin/$service"
cp "/tmp/$service.init" "/etc/init.d/$service"
cp "/tmp/$service.config.yaml" "/etc/$service/config.yaml"
chmod 755 "/usr/bin/$service" "/etc/init.d/$service"
chmod 600 "/etc/$service/config.yaml"
rm "/tmp/$service.new" "/tmp/$service.init" "/tmp/$service.config.yaml"
```

启动前完成应用指南中的步骤，然后启用并启动服务：

```sh
"/etc/init.d/$service" enable
"/etc/init.d/$service" start
logread -e "$service"
```

在 Apple Home 使用配置 PIN 添加服务。配置、配对数据库和凭据保存在持久目录。

## 管理

服务支持 `start`、`stop`、`restart`、`reload`、`enable`、`disable`，通过 `/etc/init.d/homekit-<应用> <操作>` 管理；修改配置后可执行 `reload`。日志通过 `logread -e homekit-<应用>` 查看。

## 升级与卸载

升级前备份二进制、init 脚本和 `/etc/homekit-<应用>/`。替换二进制后重启服务；需要更新 init 脚本或配置时恢复对应权限后重启。失败时停止服务、恢复备份并启动。保留配对数据库和 Chromecast 凭据。

卸载时执行 `stop`、`disable`，再移除二进制和 init 脚本，默认保留配置与配对数据。固件升级前备份持久目录。
