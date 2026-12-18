# 依赖补丁维护

[Go 总览](../README.md)

仓库只维护补丁、准备脚本和模块元数据，完整依赖生成到被 Git 忽略的 `third_party/`。新克隆或补丁更新后先准备依赖；OpenWrt 构建脚本自动执行准备。

## 共用规则

需要 Go 和 `patch`。准备脚本从经 Go 校验的固定版本模块缓存复制源码到临时目录，只修改副本并保留上游许可证，不修改共享模块缓存或全局 Go 配置。

应用补丁成功后才替换生成目录；下载或补丁失败时退出并保留原目录，不回退到未经修改的上游版本。版本、补丁和脚本校验值未变时复用生成目录。不要手动编辑生成源码，`go.mod` 的本地 replacement 依赖这些目录。

以下命令均从 `src/go/` 执行。两份依赖准备完成后，统一运行 `go test -race ./...`、`go vet ./...` 和 `./scripts/build-openwrt.sh`。

## HAP

### 版本与补丁目的

固定 `github.com/brutella/hap v0.0.35`，通过 `hap-v0.0.35.patch` 生成 `third_party/hap/`，保留 Apache-2.0 许可证与版权声明。

- `characteristic.C.RemoteWriteFunc` 接受远程命令但不改变缓存值，也处理同值写入；本地 `SetValue` 发布检测状态，普通配件不受影响。应用回归测试位于 `internal/wol/`。
- TCP 地址占用时可取消地重试约 65 秒，处理 OpenWrt 上的 TIME_WAIT；其他错误立即返回，不共享端口。补充测试随补丁生成。
- HomeKit 数据先写入同目录临时文件并同步，再原子替换并同步目录。删除配对也同步目录。首次配对保存成功后才回复成功，读取损坏记录时输出日志。已有空文件无法还原，需从有效备份恢复或重新配对。

### 准备与检查

```sh
./scripts/prepare-hap.sh
./scripts/test-prepare-hap.sh
(cd third_party/hap && go test -race ./characteristic && go test -race -run '^Test(ListenTCP|Durable)' .)
```

### 升级上游

1. 同步更新 `go.mod` 的 HAP 版本、准备脚本的 `hap_version` 和补丁文件名。
2. 对照新版本重新生成补丁，确认写入钩子与监听重试仍需要且兼容。
3. 更新 `go.sum`，删除生成目录后重新准备，运行本节与共用检查。
4. 只提交补丁、脚本、说明及模块元数据，不提交生成源码。

## C260 的 mDNS 配对修复

`scripts/build-c260.sh` 通过临时 `-modfile` 和源码副本应用 `dnssd-v1.2.14.patch`。该补丁沿用 `pi-cam` 的做法，在配对时加锁更新 TXT 记录，并为正在注册的服务保留旧快照。构建结束后删除临时副本。其他程序及本机常规 `go test` 仍使用原版 dnssd。

## Android TV Remote v2

### 版本与补丁目的

固定 `github.com/jkiddo/atvremote v0.0.0-20260806215925-ab5a73b3c68d`，通过 `atvremote.patch` 生成 `third_party/atvremote/`，保留上游许可证。

补丁公开当前连接协商的 features、输入字段就绪与连接关闭通知，供长连接管理器检查功能、等待 IME 和重连。关闭连接不再返回旧的电源/应用/音量状态；TLS 超时与传输错误可重试，认证拒绝仍要求重新配对。所有帧（含心跳回复）设 5 秒写入超时，只有入站消息刷新存活计时，附带阻塞写入与存活检查回归测试。不记录配对码或文本。

### 准备与检查

```sh
./scripts/prepare-atvremote.sh
./scripts/test-prepare-atvremote.sh
```

准备脚本测试覆盖干净生成、复用、补丁更新、失败保留和模块缓存未被修改。

### 升级上游

1. 同步更新 `go.mod` 的版本与准备脚本的 `atvremote_version`。
2. 对照新版本重新生成 `atvremote.patch`，核对功能协商、IME 就绪、连接生命周期和超时行为。
3. 更新 `go.sum`，删除生成目录后重新准备，运行本节与共用检查。
4. 只提交补丁、脚本、说明及模块元数据，不提交生成源码。
