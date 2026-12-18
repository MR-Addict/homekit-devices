# 台灯（lamp）

[HomeSpan 设备](../README.md) · [BLE 配网页面](../../web/ble-provision/README.md)

ESP32 台灯控制，接入 Apple HomeKit，支持 Apple Home 开关和实体按键本地切换。

BLE 配网服务名为 `HS-Lamp-xxxx`，操作方法见 [BLE 配网页面](../../web/ble-provision/README.md)。

## 接线与配置

| 功能 | GPIO |
| --- | --- |
| 驱动引脚 A | 25 |
| 驱动引脚 B | 26 |
| 驱动引脚 C | 27 |
| 按键 | 15 |

修改 `lamp.ino` 中 `new HSTableLamp(25, 26, 27, 15)` 的参数适配接线。

## 烧录与使用

按 [HomeSpan 共用指南](../README.md) 安装依赖、选择分区、烧录及配对。
