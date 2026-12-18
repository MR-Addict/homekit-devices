# Chromecast OpenWrt 部署

[通用安装与维护](../README.md) · [应用使用与配置](../../../docs/chromecast.md)

## 配置准备

选择 `app='chromecast'`，复制 `config.example.yaml` 为 `config.yaml`，填写 Chromecast 地址和 LAN 接口。示例监听端口为 `32044`，配对数据库为 `/etc/homekit-chromecast/db`，Remote v2 凭据位于 `/etc/homekit-chromecast/credentials/`。

## Remote v2 配对与启动

按通用流程安装文件后，创建凭据目录并执行交互式配对：

```sh
ssh "$router" '/etc/init.d/homekit-chromecast stop'
ssh "$router" 'mkdir -p /etc/homekit-chromecast/credentials; chmod 700 /etc/homekit-chromecast/credentials'
ssh -t "$router" '/usr/bin/homekit-chromecast -config /etc/homekit-chromecast/config.yaml pair'
ssh "$router" '/usr/bin/homekit-chromecast -config /etc/homekit-chromecast/config.yaml status'
```

`pair` 输入 Chromecast 显示的六位配对码。已有身份可复制证书和私钥，无需重新配对。`status` 成功后启动服务并在 Apple Home 添加配件。升级保留数据库和 credentials 目录。

## 验收

- 待机与唤醒状态正确，实体遥控器操作后状态同步。
- Apple TV 遥控器按键、应用输入源和音量操作有效。
- 服务重启后配对保留，网络断开时报告通信故障，恢复后状态同步。
