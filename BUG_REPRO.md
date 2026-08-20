# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

社区批量为女骑手建档时，批次请求带了服务站编号，但行内事项没有继承，批次记录能按站点查到，单条事项详情却显示空站点。请修复批次到行记录的站点传递，空行级编号要继承批次编号并整理空格，两级都为空则拒绝；测试文件留作回归，不要编辑。

## 含 Bug 版本

- 仓库：11DingKing/rider-rights-task-24
- 仓库地址：https://github.com/11DingKing/rider-rights-task-24.git
- parent SHA：cb745beab3ec22aa2ba461eac65a9bf238b8028a

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/rider-rights-task-24.git bug-repro
cd bug-repro
git checkout --detach cb745beab3ec22aa2ba461eac65a9bf238b8028a
go test ./internal/domain -run "^TestBatchItemInheritsStationID$" -count=1
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./internal/domain -run "^TestBatchItemInheritsStationID$" -count=1
--- FAIL: TestBatchItemInheritsStationID (0.00s)
    task24_test.go:11: item station = ""
FAIL
FAIL	riderguard/internal/domain	0.108s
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
$ go test ./internal/domain -run "^TestBatchItemInheritsStationID$" -count=1
--- FAIL: TestBatchItemInheritsStationID (0.00s)
    task24_test.go:11: item station = ""
FAIL
FAIL	riderguard/internal/domain	0.001s
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

修复后，行级站点为空时必须继承批次站点并去除首尾空格；批次和行级都为空必须在处理数据前返回校验错误，批次、事项和审计记录使用同一站点编号。定向测试、相关包测试及全量回归必须通过，不得删除、跳过或削弱测试。
