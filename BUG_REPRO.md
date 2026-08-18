# Bug 复现说明

## Bug 是什么

DAG 接受了引用不存在前置任务的任务。该任务虽然被保留在图中，但永远无法进入可执行任务集合，最终一直停留在 `pending` 状态。

## 如何触发

在 DAG 中尚未添加 `missing-parent` 任务之前，添加一个 `DependsOn` 包含 `missing-parent` 的任务。

## 错误信息

`AddTask` 返回 `nil`，非法任务仍留在 DAG 中；预期应返回 `ErrDependencyNotMet`，并且不应保留该任务。
