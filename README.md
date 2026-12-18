# homekit-devices

HomeKit 设备与服务集合。

| 项目 | 功能 | 运行环境 | 文档 |
| --- | --- | --- | --- |
| HomeSpan | 风扇、台灯、网络唤醒、红外电视遥控 | ESP32 / Arduino | [固件与烧录](src/homespan/README.md) |
| Go | 网络唤醒与电源控制、温度传感器、Chromecast 遥控、Tapo C260 摄像头 | Linux / OpenWrt；WOL 支持其他 Go 平台 | [服务与开发](src/go/README.md) · [OpenWrt 部署](src/go/deploy/openwrt/README.md) |
| BLE 配网页面 | HomeSpan 设备 Wi-Fi 配置 | 支持 Web Bluetooth 的桌面浏览器 | [使用与开发](src/web/ble-provision/README.md) · [在线页面](https://MR-Addict.github.io/homekit-devices/) |

HomeSpan 设备目录为独立 Arduino sketch。Go 程序包含四个 HomeKit 服务和一个独立 Linux power-agent；HomeKit 服务分别运行、配对和保存数据，使用 YAML 配置。
