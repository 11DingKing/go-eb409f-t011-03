# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

演练批准遇到舱区抢锁冲突时返回 500，帮我修一下。

现象：

1. 同一个储能舱区，A 班组的演练已经批准并持有作业锁。这时批准 B 班组在同一舱区的演练，接口返回 500，body 里写的却是「cabin work lock held by another team: cabin cabin-1 held by team crew-A」——状态码和内容自相矛盾。按错误码约定，锁冲突应该是 409。
2. 监控把 500 当成服务内部故障告警，值班被反复叫起来；而调度台按 409 才会提示「舱区被占用，请改约窗口」，现在这个提示也出不来。反复重试同一个批准，每次都是 500。
3. 内部批处理脚本原来用哨兵错误判断「锁被占用、稍后重试」，现在判不出来了，只能去比错误字符串。
4. 其他失败仍然正常：重复批准同一张演练返回 409，批准不存在的演练返回 404；A 班组的演练取消后 B 班组再批准返回 200。

复现：同一舱区先批准 A 班组的演练，再批准 B 班组的演练，看返回的状态码。

期望行为：
- 舱区被别的班组持锁导致批准失败时，要返回 409 冲突，并且这个失败能被调用方用「作业锁被占用」的哨兵错误识别出来，不需要比字符串；
- 失败的批准要回滚：落败的演练保持在申请状态，舱区仍归原持锁班组；
- 其余失败的语义保持不变（重复批准 409、演练不存在 404、舱区释放后批准 200）。

仓库里已有的测试能覆盖到这个行为。修完请保证 go test -timeout=120s -count=1 ./... 全绿。

## 含 Bug 版本

- 仓库：11DingKing/go-eb409f-t011-03
- 仓库地址：https://github.com/11DingKing/go-eb409f-t011-03.git
- parent SHA：8bd4ea4fdec48f4df029c9a163014153387bf500

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-eb409f-t011-03.git bug-repro
cd bug-repro
git checkout --detach 8bd4ea4fdec48f4df029c9a163014153387bf500
go test -timeout=120s ./internal/app/ ./internal/httpsrv/ -run "TestApproveDrillLockConflictIsIdentifiable|TestApproveDrillLockConflictLeavesLoserRequestable|TestApproveDrillOtherFailuresStayIdentifiable|TestApproveDrillSucceedsAfterTheCabinIsReleased|TestHTTPApproveDrillStatusMapping|TestHTTPApproveDrillConflictRepeatsConsistently" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/app/ ./internal/httpsrv/ -run "TestApproveDrillLockConflictIsIdentifiable|TestApproveDrillLockConflictLeavesLoserRequestable|TestApproveDrillOtherFailuresStayIdentifiable|TestApproveDrillSucceedsAfterTheCabinIsReleased|TestHTTPApproveDrillStatusMapping|TestHTTPApproveDrillConflictRepeatsConsistently" -count=1 -v
=== RUN   TestApproveDrillLockConflictIsIdentifiable
    approve_conflict_test.go:45: errors.Is(err, cabin.ErrLockHeld) = false for &errors.errorString{s:"acquire work lock: cabin work lock held by another team: cabin cabin-1 held by team crew-A"}; a lock conflict must stay identifiable
--- FAIL: TestApproveDrillLockConflictIsIdentifiable (0.04s)
=== RUN   TestApproveDrillLockConflictLeavesLoserRequestable
--- PASS: TestApproveDrillLockConflictLeavesLoserRequestable (0.00s)
=== RUN   TestApproveDrillOtherFailuresStayIdentifiable
--- PASS: TestApproveDrillOtherFailuresStayIdentifiable (0.00s)
=== RUN   TestApproveDrillSucceedsAfterTheCabinIsReleased
--- PASS: TestApproveDrillSucceedsAfterTheCabinIsReleased (0.01s)
FAIL
FAIL	microgrid-dispatch/internal/app	0.397s
=== RUN   TestHTTPApproveDrillStatusMapping
=== RUN   TestHTTPApproveDrillStatusMapping/another_crew_holding_the_cabin_is_a_conflict
    approve_status_test.go:41: code = 500 want 409 (body map[error:acquire work lock: cabin work lock held by another team: cabin cabin-1 held by team crew-A])
=== RUN   TestHTTPApproveDrillStatusMapping/re-approving_the_same_drill_is_a_conflict
=== RUN   TestHTTPApproveDrillStatusMapping/an_unknown_drill_is_not_found
--- FAIL: TestHTTPApproveDrillStatusMapping (0.02s)
    --- FAIL: TestHTTPApproveDrillStatusMapping/another_crew_holding_the_cabin_is_a_conflict (0.00s)
    --- PASS: TestHTTPApproveDrillStatusMapping/re-approving_the_same_drill_is_a_conflict (0.00s)
    --- PASS: TestHTTPApproveDrillStatusMapping/an_unknown_drill_is_not_found (0.00s)
=== RUN   TestHTTPApproveDrillConflictRepeatsConsistently
    approve_status_test.go:75: attempt 1: code = 500 want 409 (body map[error:acquire work lock: cabin work lock held by another team: cabin cabin-1 held by team crew-A])
--- FAIL: TestHTTPApproveDrillConflictRepeatsConsistently (0.00s)
FAIL
FAIL	microgrid-dispatch/internal/httpsrv	0.057s
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test -timeout=120s ./internal/app/ ./internal/httpsrv/ -run "TestApproveDrillLockConflictIsIdentifiable|TestApproveDrillLockConflictLeavesLoserRequestable|TestApproveDrillOtherFailuresStayIdentifiable|TestApproveDrillSucceedsAfterTheCabinIsReleased|TestHTTPApproveDrillStatusMapping|TestHTTPApproveDrillConflictRepeatsConsistently" -count=1 -v
=== RUN   TestApproveDrillLockConflictIsIdentifiable
    approve_conflict_test.go:45: errors.Is(err, cabin.ErrLockHeld) = false for &errors.errorString{s:"acquire work lock: cabin work lock held by another team: cabin cabin-1 held by team crew-A"}; a lock conflict must stay identifiable
--- FAIL: TestApproveDrillLockConflictIsIdentifiable (0.00s)
=== RUN   TestApproveDrillLockConflictLeavesLoserRequestable
--- PASS: TestApproveDrillLockConflictLeavesLoserRequestable (0.00s)
=== RUN   TestApproveDrillOtherFailuresStayIdentifiable
--- PASS: TestApproveDrillOtherFailuresStayIdentifiable (0.00s)
=== RUN   TestApproveDrillSucceedsAfterTheCabinIsReleased
--- PASS: TestApproveDrillSucceedsAfterTheCabinIsReleased (0.00s)
FAIL
FAIL	microgrid-dispatch/internal/app	0.004s
=== RUN   TestHTTPApproveDrillStatusMapping
=== RUN   TestHTTPApproveDrillStatusMapping/another_crew_holding_the_cabin_is_a_conflict
    approve_status_test.go:41: code = 500 want 409 (body map[error:acquire work lock: cabin work lock held by another team: cabin cabin-1 held by team crew-A])
=== RUN   TestHTTPApproveDrillStatusMapping/re-approving_the_same_drill_is_a_conflict
=== RUN   TestHTTPApproveDrillStatusMapping/an_unknown_drill_is_not_found
--- FAIL: TestHTTPApproveDrillStatusMapping (0.00s)
    --- FAIL: TestHTTPApproveDrillStatusMapping/another_crew_holding_the_cabin_is_a_conflict (0.00s)
    --- PASS: TestHTTPApproveDrillStatusMapping/re-approving_the_same_drill_is_a_conflict (0.00s)
    --- PASS: TestHTTPApproveDrillStatusMapping/an_unknown_drill_is_not_found (0.00s)
=== RUN   TestHTTPApproveDrillConflictRepeatsConsistently
    approve_status_test.go:75: attempt 1: code = 500 want 409 (body map[error:acquire work lock: cabin work lock held by another team: cabin cabin-1 held by team crew-A])
--- FAIL: TestHTTPApproveDrillConflictRepeatsConsistently (0.00s)
FAIL
FAIL	microgrid-dispatch/internal/httpsrv	0.011s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

通过标准（bugfix）：
1. 定向复现命令在修复后全部通过：
   go test -timeout=120s ./internal/app/ ./internal/httpsrv/ -run 'TestApproveDrillLockConflictIsIdentifiable|TestApproveDrillLockConflictLeavesLoserRequestable|TestApproveDrillOtherFailuresStayIdentifiable|TestApproveDrillSucceedsAfterTheCabinIsReleased|TestHTTPApproveDrillStatusMapping|TestHTTPApproveDrillConflictRepeatsConsistently' -count=1 -v
2. 全量回归通过：go test -timeout=120s -count=1 ./...（本仓库全量可跑，未做范围收敛）
3. go build ./... 与 go vet ./... 均为 exit 0
4. linux/amd64 与 linux/arm64 两个架构下上述命令均通过
5. 断言的是公开行为：批准接口在四种结果下的 HTTP 状态码（409 锁冲突 / 409 重复批准 / 404 演练不存在 / 200 释放后批准），落败演练保持申请状态且舱区持锁人不变，以及批准失败返回的错误可被 errors.Is 匹配到作业锁冲突哨兵而不匹配其他哨兵（断言错误链与 sentinel，不断言错误文本）
6. 不得通过修改或跳过测试、放宽断言使结果变绿
