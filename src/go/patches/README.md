# 依赖补丁维护

[Go 总览](../README.md)

仓库维护补丁和准备脚本，依赖源码生成到被 Git 忽略的 `third_party/`。需要 Go 和 `patch`。脚本从模块缓存复制固定版本源码，应用补丁并保留上游许可证；成功后替换生成目录，失败时保留原目录。版本、补丁和脚本校验值未变时复用生成目录。不要手动编辑生成源码。

以下命令从 `src/go/` 执行。准备完成后运行 `go test -race ./...`、`go vet ./...`、`./scripts/build-openwrt.sh`。

## HAP

固定 `github.com/brutella/hap v0.0.35`，补丁为 `hap-v0.0.35.patch`：远程写入不修改缓存值；TCP 端口占用时可取消重试约 65 秒；配对数据先写入临时文件再原子替换。

```sh
./scripts/prepare-hap.sh
./scripts/test-prepare-hap.sh
```

升级上游时更新 `go.mod`、准备脚本中的版本和补丁，更新 `go.sum` 后重新生成并测试。

## C260 的 mDNS 配对修复

`scripts/build-c260.sh` 通过临时模块副本应用 `dnssd-v1.2.14.patch`，修复配对时更新 TXT 记录的问题。其他程序和常规测试使用原版 dnssd。

## Android TV Remote v2

固定 `github.com/jkiddo/atvremote v0.0.0-20260806215925-ab5a73b3c68d`，补丁为 `atvremote.patch`，增加功能协商、输入字段就绪、连接关闭通知和写入超时处理。

```sh
./scripts/prepare-atvremote.sh
./scripts/test-prepare-atvremote.sh
```

升级上游时更新 `go.mod`、准备脚本中的版本和补丁，更新 `go.sum` 后重新生成并测试。
