project: Beixiaoguo Core
cycle_id: CORE-001

role: DEVELOPER
dev_mode: FEATURE
handoff_status: NEEDS_HUMAN
work_item_id: RECOVERY-OPAQUE-ACTIVATION-7345D2F4
turn_id: null
claimed_at: null
attempt_count: 3

code_sha: "ae546f038dd728f101573b02f1f96a2fb6e6dfae"
audit_sha: "7345d2f4edd4ffd40d34320859d6cc44b4854350"
patch_sha: null

active_report: "docs/reviews/2026-12-06-m2-m3-m4-review.md"
open_findings:
  - "M2-M4-P2-01"

handoff_note: >
  DEVELOPER 的 opaque activation body 修补与回归测试已提交 main；
  固定 code_sha 仍为 ae546f038dd728f101573b02f1f96a2fb6e6dfae。
  最新 main HEAD 为 9fc9b61cb556479f18192b35ba6627795e1d9926，
  本次 HEAD 变化仅为 docs/HANDOFF.md 的真实 CI 状态交接，不改变 code/test SHA。
  对固定 SHA 查询到 Go CI #47626548889 completed/failure：Go 1.26 job
  #146009203512 与 Go 1.27 job #146009203680 均在 package tests 运行 10 分钟后超时；
  两份 stack trace 均指向 TestReplaceDeviceProfileCancellationDuringRegistrationPreservesPreviousProfile.func1
  （device_profile_replace_test.go:330）等待 r.Context().Done()，httptest.Server.Close
  随后等待 handler 退出。Race、build、benchmark/heap-profile 阶段均 skipped，
  不得声称 Go tests 或 Go CI 通过。
  同一 SHA 的 Mobile bindings CI #47626548899 completed/success：
  Android AAR #146009299525、iOS device+simulator XCFramework #146009299952、
  paired artifact verifier #146009856441 均 completed/success。
  本 work_item_id 的 attempt_count 此前为 2：#47626389311 与 #47626459507
  均因 fmt-check 失败；当前 Go test timeout 是第三次连续失败。
  按 docs/ROTATOR_PROMPT.md 的三次重试上限，状态转为 NEEDS_HUMAN。
  自动轮换必须停止；不得自动 rerun CI 或在本 work item 继续 patch。
  需要维护者检查 cancellation test 的 request-context/handler-cleanup 行为，
  并明确授权或重设后续工作项后再恢复。
  active report 的 M2-M4-P2-01 保持 open；本次尚未进入 AUDITOR/REVIEWER，
  也未关闭 Finding。未声称本地测试、真实上游、DRM、消费者 App 或实机验收通过。
