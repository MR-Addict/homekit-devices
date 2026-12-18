# HomeSpan 设备

[项目首页](../../README.md)

基于 [HomeSpan](https://github.com/HomeSpan/HomeSpan) 的 ESP32 固件，通过局域网接入 Apple HomeKit。

| 设备 | 功能 | 文档 |
| --- | --- | --- |
| 风扇 | HomeKit 开关、实体按键、恢复上次状态 | [接线与配置](fan/README.md) |
| 台灯 | HomeKit 开关、实体按键 | [接线与配置](lamp/README.md) |
| 网络唤醒 | 向局域网电脑发送 Magic Packet | [目标设备配置](wol/README.md) |
| 小米电视 | 红外电视遥控 | [使用说明](television/README.md) |

每个设备子目录为独立 Arduino sketch。设备共用 `common/` 中的 BLE 配网服务和 OTA 密码；页面说明见 [BLE 配网页面](../web/ble-provision/README.md)。

## 依赖库

| 库 | 版本 | 用途 |
| --- | --- | --- |
| [HomeSpan](https://github.com/HomeSpan/HomeSpan) | 2.0.0+ | HomeKit 接入（需要 Arduino-ESP32 v3.x） |
| [WakeOnLan](https://github.com/a7md0/WakeOnLan) | 1.1.7 | `wol` 发送唤醒包 |
| [NimBLE-Arduino](https://github.com/h2zero/NimBLE-Arduino) | 2.5.1 | BLE 配网服务 |

## Flash 与分区方案

ESP32 至少需要 4MB flash。程序空间由分区方案决定，默认分区方案会导致 *Sketch Too Big* 错误。

在 Arduino IDE `工具 → 分区方案` 中选择 **Minimal SPIFFS**：每个 OTA 分区 1.9MB，SPIFFS 占 128KB（未使用）。

- 项目启用 OTA，不能使用 `Huge App`。
- 分区方案不能通过 OTA 修改，首次切换需要使用 USB 烧录。

## 烧录流程

1. 安装 Arduino IDE 与 Arduino-ESP32 v3.x，选择匹配硬件的开发板。
2. 安装 HomeSpan、NimBLE-Arduino；`wol` 还需要 WakeOnLan。
3. 选择 `工具 → 分区方案 → Minimal SPIFFS`。
4. 使用 ESP32-C3 原生 USB 查看串口时，将 `工具 → USB CDC On Boot` 设为 **Enabled**；使用 CH340、CP210x 等 USB 转串口芯片时设为 **Disabled** 并选择对应串口。
5. 打开 `src/homespan/<设备>/<设备>.ino`，编译并上传。
6. 选择开发板串口，以 `115200` 波特率打开串口监视器，按 **RESET/EN** 查看启动日志。
7. 完成配网与配对。

## 配网与配对

1. 按 [BLE 配网页面指南](../web/ble-provision/README.md) 设置 Wi-Fi，或在串口监视器输入 Wi-Fi 名称和密码。
2. 在 Apple Home 添加配件，扫描串口输出的配对二维码。
3. 默认配对码 **466-37-726**，与 Go 服务默认值一致。

参考：[HomeSpan QRCodes](https://github.com/HomeSpan/HomeSpan/blob/master/docs/QRCodes.md)

## OTA

所有 sketch 启用 OTA，默认密码 `ota`。联网后可在 Arduino IDE 选择网络端口更新。
