# Changelog

## v0.1.5
_发布日期：2027-01-01_

- test: `health_test.go` 连真实 PostgreSQL 覆盖健康 / 连接管理器 Shutdown 后 / 零值三条路径，并验证零值方言上的 `Health` 不再 SIGSEGV（go-sql-based-storage v0.1.6 修）。
- docs: `PostgresqlStorageOptions.Check` 把"空值设默认还是报错"的疑问落成决策说明（空 = 未设置 → 回填 public 默认；`ConnectionManager` 缺失才报错）。

## v0.1.4
_发布日期：2026-12-30_

- build: 依赖对齐到 go-storage v0.2.0 / go-storage-lock v0.3.8

## v0.0.4
_发布日期：2026-10-24_

- build: require published go-events v0.0.5

## v0.0.3
_发布日期：2026-10-12_

- build: 依赖改为已发布版本，移除本地 replace
- 更新 go-postgresql-storage
- feat: 实现 Capabilities() 方法
- Merge pull request #8 from storage-lock/dev
- 增加主键冲突时的提示信息的注释

## v0.0.2
_发布日期：2023-09-17_

- Merge pull request #7 from storage-lock/dev
- add comment for PostgresqlSqlProvider
- refactor PostgresqlConnectionManager
- upgrade sdk version
- Merge pull request #6 from storage-lock/dev
- fix: 修复update时错误的where条件
- Merge pull request #5 from storage-lock/dev
- fix: 修复update时错误的where条件
- Merge pull request #4 from storage-lock/dev
- 修改为使用SqlBasedStorage
- Merge pull request #3 from storage-lock/dev
- fix
- change ci
- 我是傻逼
- go mod tidy
- ci: 增加GitHub Action
- ci: 增加GitHub Action
- go mod tidy
- refactor: 重构为基于sql storage实现，待测试
- [doc] update
- Update postgresql.sh

## v0.0.1
_发布日期：2023-08-06_

- feat:stripts & update helper version

## v0.1.3
_发布日期：2026-12-30_

### 测试

- 临时探针 zz_* 转正为正式回归测试

