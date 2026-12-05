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

## Series batch near-cap parser benchmark

The 10-ID parser fixture is available as
`BenchmarkV103SeriesBatchNearResponseLimit`. It builds a deterministic
synthetic response just below the default 8 MiB response-body cap. Each row
contains valid, bounded series detail metadata plus a large ignored wire
extension field, so the benchmark isolates the cost of parsing and per-row
RawMessage/wrapper materialization without inventing oversized public model
fields.

Run on the target Go toolchain:

```sh
go test -run '^$' -bench '^BenchmarkV103SeriesBatchNearResponseLimit$' -benchmem -count=5 .
go test -run '^$' -bench '^BenchmarkV103SeriesBatchNearResponseLimit$' -benchmem -memprofile=/tmp/series-batch-heap.out .
go tool pprof -top -sample_index=inuse_space /tmp/series-batch-heap.out
go tool pprof -top -sample_index=alloc_space /tmp/series-batch-heap.out
```

Record the actual response byte count (reported as throughput denominator via
`B/op`/benchmark fixture source), Go version and machine details. The
`alloc_space` profile describes cumulative allocation volume; the
`inuse_space` profile describes sampled live heap at profile collection, not
the peak heap during parsing. Do not label either as a measured peak RSS.
Compare results before adding another aggregate preflight: a parser-side
aggregate limit must prevent a demonstrated amplification and preserve
existing wire compatibility, not merely duplicate the 10-ID and 8 MiB caps.


## Automated CI capture

The Go CI matrix now runs the near-limit benchmark five times on both Go 1.26.x and 1.27.x and captures a separate one-iteration heap profile. Each matrix job uploads the raw benchmark output, heap profile, and pprof top reports for both `inuse_space` and `alloc_space` as a 14-day Actions artifact. The artifact is measurement evidence for that exact workflow SHA; it is not a low-end Android measurement or peak RSS. A queued/running job or missing artifact is not a completed benchmark result.
