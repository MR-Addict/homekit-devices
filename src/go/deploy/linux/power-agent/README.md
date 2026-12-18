# Linux power-agent

[Go 总览](../../../README.md) · [WOL 配置](../../../docs/wol.md)

power-agent 提供独立 HTTP 电源接口，不参与 HomeKit 配对。后端支持 systemd Linux，需要 systemd-logind、polkit 和支持 `LoadCredential` 的 systemd（247+）。

## 构建与安装

从 `src/go/` 构建，默认输出 `amd64`；ARM64 传入 `arm64`：

```sh
./scripts/build-power-agent.sh amd64
```

脚本生成并压缩 `bin/power-agent-linux-amd64`。

在目标主机创建系统用户 `power-agent`，安装二进制到 `/usr/local/bin/power-agent`（`0755`），服务文件到 `/etc/systemd/system/power-agent.service`，规则文件到 `/etc/polkit-1/rules.d/50-power-agent.rules`（root 所有、`0644`）。首次配置：

```sh
sudo useradd --system --no-create-home --shell /usr/sbin/nologin power-agent
sudo install -d -m 700 /etc/power-agent
sudo sh -c 'umask 077; printf "token: \"%s\"\n" "$(openssl rand -hex 32)" > /etc/power-agent/config.yaml'
sudo systemctl daemon-reload
sudo systemctl enable --now power-agent
```

已有用户或配置时复用。配置示例见 `config.example.yaml`；省略 `listen_address` 默认 `:32045`。配置权限为 `0600`，systemd 通过 `LoadCredential` 提供给专用用户。共享 Token 写入桥接配置，不提交版本库或记录到日志。

Agent 使用非 root 用户，通过 logind 正常关机，polkit 规则仅授权 `power-off` 和 `power-off-multiple-sessions`。关机被阻止或权限失败时返回 503。

## HTTP 协议

接口要求 `Authorization: Bearer <token>`，缺失或错误返回 401。服务用于可信内网，HTTP 明文传输 Token。接口没有版本前缀。

- `GET /api/status` → 200 JSON：`{"hostname":"pc","boot_id":"...","state":"running"}`。接受关机后 `state` 为 `shutting_down`。
- `POST /api/shutdown` → 接受正常关机后返回 202。并发和重复请求合并；失败返回 503，可重试。实际关机可能先于客户端收到响应。
- 方法不符返回 405，未知路径返回 404。

## 运维

```sh
sudo systemctl status power-agent
sudo journalctl -u power-agent
```

升级前备份二进制、配置、unit 和规则，替换二进制后重启服务。卸载前停止、禁用服务，再移除二进制、unit 和规则，默认保留配置。

桥接通过配置的 IP 连接主机，地址变化后更新 `options.host`。有线网卡和 BIOS 需要开启 WOL。NetworkManager 可用 `nmcli connection modify '<有线连接>' 802-3-ethernet.wake-on-lan magic` 开启，用 `ethtool <网卡>` 验证 `Wake-on: g`。
