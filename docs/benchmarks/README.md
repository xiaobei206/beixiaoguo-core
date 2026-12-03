# 基准记录规范

M1 提供可重复的 Go benchmark 入口：

```sh
make bench
```

每次记录至少包含：

- Core commit、Go 版本、OS/架构；
- 设备/CPU/RAM（无法取得时明确写“未采集”）；
- 执行命令、迭代次数、`ns/op`、`B/op`、`allocs/op`；
- 测试是否使用本地 fake transport，是否包含真实网络；
- 温度/电源或其他会影响结果的条件（适用时）。

桌面 benchmark 只作为开发机基线，不代表 Android 低端设备表现。没有实机数据时不得填写估算值。
