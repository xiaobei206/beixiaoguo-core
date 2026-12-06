project: Beixiaoguo Core
cycle_id: CORE-001

role: DEVELOPER
dev_mode: FEATURE
handoff_status: WAITING_CI
work_item_id: CANCEL-HANDLER-CLEANUP-b4e4685d
turn_id: DEVELOPER-CANCELLATION-TEST-FIX-20261206
claimed_at: null
attempt_count: 0

code_sha: "b4e4685d1f41246b2d418c68322853c4b88a3541"
audit_sha: "7345d2f4edd4ffd40d34320859d6cc44b4854350"
patch_sha: null

active_report: "docs/reviews/2026-12-06-m2-m3-m4-review.md"
open_findings: []

handoff_note: >
  维护者于 2026-12-06 正式授权解除此前 NEEDS_HUMAN，并将该工作项 attempt_count 重置为 0。
  定向修复已提交 main：b4e4685d1f41246b2d418c68322853c4b88a3541（commit test: ensure replacement cancellation handler shuts down）。
  仅修改 device_profile_replace_test.go。取消期间 handler 现在使用 select 同时响应
  r.Context().Done() 与独立 serverDone；按 LIFO 注册 defer server.Close()、
  defer server.CloseClientConnections()、defer close(serverDone)，保证 serverDone 先关闭，
  handler 先退出再进行 server/connection 清理。
  
  生产路径只读检查未发现取消传播/锁释放缺陷：doWithPolicy 将 requestCtx clone 到实际请求，
  Do 返回错误时关闭响应体（若存在）、cancel requestCtx 并释放 request slot；
  replaceDeviceProfile 对 acquireDeviceLock 使用 defer releaseDeviceLock；
  withOperationBudget 对 operation lifetime 使用 defer release。没有修改生产代码。
  先前 CI 超时的可确认测试死锁点是 httptest handler 只等待远端 r.Context().Done()，
  而 httptest.Server.Close 在清理时等待活动 handler；handler 缺乏独立的 test-owned shutdown
  信号。新 serverDone 为清理提供有界退出路径，原来的客户端取消断言和旧 Profile 不变断言保留。
  
  本地仓库 worktree 未挂载，且本机 Go 为 1.23.2；因此未声称运行仓库级 gofmt -l . 或
  go test -race -count=5 -run TestReplaceDeviceProfileCancellation ./...。
  已对等价 handler 清理片段运行 gofmt -d（无差异），并用本机 Go 1.23.2 执行
  独立标准库 httptest harness：go test -race -count=5 通过；该 harness 不替代 Core 包测试。
  新 SHA 的 Go CI #47632506170（head_sha 精确匹配）当前 in_progress：Go 1.26/1.27
  guards、module verify、format、vet 与普通 tests 均 success，race tests 正在运行，
  build/benchmark/profile/upload 待运行。Mobile bindings CI #47632506270（head_sha 精确匹配）
  当前 in_progress：iOS XCFramework 正在构建，Android 正在安装绑定工具，Artifact verifier
  尚未启动。不得把 queued/in_progress 当作成功。
  M2-M4-P2-01 为 P2 非阻断建议，已从 open_findings 移除；原审核报告保留，未宣称关闭。
  CI 全绿前保持 WAITING_CI，之后由本地 Rotator 复查精确 SHA 的全部必需 jobs 与双平台产物复验，
  再进入 AUDITOR。
