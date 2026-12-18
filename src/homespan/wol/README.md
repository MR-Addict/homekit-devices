# 网络唤醒（wol）

[HomeSpan 设备](../README.md) · [BLE 配网页面](../../web/ble-provision/README.md)

通过 Apple Home 开关向局域网发送 Wake-on-LAN Magic Packet，开关触发 3 秒后自动复位。

目标电脑需要在 BIOS 和网卡设置中启用 Wake-on-LAN，并与 ESP32 处于同一局域网。

BLE 配网服务名为 `HS-WOL-xxxx`，操作方法见 [BLE 配网页面](../../web/ble-provision/README.md)。

## 目标设备配置

编辑 `wol.ino`，每台电脑对应一个配件：

```cpp
new SpanAccessory();
new Service::AccessoryInformation();
new Characteristic::Identify();
new HSWOL("MAC地址");
```

修改或删除 `new HSWOL("...")` 中的 MAC 地址。

## 烧录与使用

按 [HomeSpan 共用指南](../README.md) 安装依赖、选择分区、烧录及配对。
