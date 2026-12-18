# 风扇（fan）

[HomeSpan 设备](../README.md) · [BLE 配网页面](../../web/ble-provision/README.md)

ESP32 风扇开关，接入 Apple HomeKit，支持 Apple Home 开关、实体按键切换和恢复上次状态。

BLE 配网服务名为 `HS-Fan-xxxx`，操作方法见 [BLE 配网页面](../../web/ble-provision/README.md)。

## 接线与配置

| 功能 | GPIO | 说明 |
| --- | --- | --- |
| 风扇开关信号 | 4 | 高电平开启，低电平关闭；连接风扇驱动电路控制输入 |
| 手动按键 | 3 | 按键另一端接 GND；使用内部上拉，短按切换开关 |

修改 `fan.ino` 中 `new HSFan(4, 3)` 的输出和按键引脚参数。

## 烧录与使用

按 [HomeSpan 共用指南](../README.md) 安装依赖、选择分区、烧录及配对。
