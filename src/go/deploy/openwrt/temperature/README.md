# 温度传感器 OpenWrt 部署

[通用安装与维护](../README.md) · [应用使用与配置](../../../docs/temperature.md)

## 配置准备

选择 `app='temperature'`，复制 `config.example.yaml` 为 `config.yaml`。示例监听端口为 `32043`，配对目录为 `/etc/homekit-temperature/db`。

安装二进制后、启动前执行：

```sh
/usr/bin/homekit-temperature -list-sensors
```

根据输出的传感器 `type` 选择实际 `temp` 路径，更新 `temperature.path`。示例 `thermal_zone0` 为占位路径。

## 验收

- 传感器文件可读，Apple Home 温度与原始读数一致。
- 温度按配置间隔更新，日志无读取或范围错误。
- 重启服务后配对保留。
