package postgresql_storage

import (
	"context"
	"fmt"
	_ "github.com/lib/pq"
	sql_based_storage "github.com/storage-lock/go-sql-based-storage"
	"github.com/storage-lock/go-storage"
	storage_lock "github.com/storage-lock/go-storage-lock"
	"strings"
	"time"
)

// PostgresqlStorage 基于Postgresql作为存储引擎
type PostgresqlStorage struct {

	// postgresql是sql storage的一种具体实现
	*sql_based_storage.SqlBasedStorage

	// 创建时所需的各种参数
	options *PostgresqlStorageOptions
}

var _ storage.Storage = &PostgresqlStorage{}

func NewPostgresqlStorage(ctx context.Context, options *PostgresqlStorageOptions) (*PostgresqlStorage, error) {

	// 参数校验
	if err := options.Check(); err != nil {
		return nil, err
	}

	// 先创建SQL Storage
	baseStorageOptions := sql_based_storage.NewSqlBasedStorageOptions().
		SetTableFullName(options.GetTableFullName()).
		SetConnectionManager(options.ConnectionManager).
		SetSqlProvider(NewPostgresqlSqlProvider()).
		SetTimeProvider(options.TimeProvider)
	// 这里的 provider、连接管理器和表名都由本构造函数补齐，NewSqlBasedStorage 的校验不会失败。
	basedStorage, _ := sql_based_storage.NewSqlBasedStorage(baseStorageOptions)

	// 然后再创建自己
	postgresqlStorage := &PostgresqlStorage{
		SqlBasedStorage: basedStorage,
		options:         options,
	}

	// 初始化
	err := postgresqlStorage.Init(ctx)
	if err != nil {
		return nil, err
	}

	return postgresqlStorage, nil
}

const PostgresqlStorageName = "postgresql-storage"

func (x *PostgresqlStorage) GetName() string {
	return PostgresqlStorageName
}

// Capabilities 声明 PostgreSQL 存储支持的能力
// PostgreSQL 通过主键唯一约束和 WHERE 条件更新天然支持 CAS，
// 通过 CURRENT_TIMESTAMP 提供数据库服务器时间。
//
// Watch 目前是 500ms 轮询（storage.NewPollingLockWatcher），**没有**使用
// LISTEN/NOTIFY：LISTEN 需要一个长期持有的专用连接（占着连接池且要处理重连、
// 通知丢失、事务边界），复用现有的 database/sql 池做会与锁操作的连接争抢互相干扰。
// 能力声明是真实的（Watch 可用），但实现是轮询降级，不是原生通知。
func (x *PostgresqlStorage) Capabilities() []storage.StorageCapability {
	return []storage.StorageCapability{
		storage.CapabilityCAS,
		storage.CapabilityReliableTime,
		storage.CapabilityWatch,
	}
}

func (x *PostgresqlStorage) Init(ctx context.Context) (returnError error) {
	db, err := x.options.ConnectionManager.Take(ctx)
	if err != nil {
		return err
	}
	defer func() {
		err := x.options.ConnectionManager.Return(ctx, db)
		if returnError == nil {
			returnError = err
		}
	}()

	// 这个逻辑跟通用的sql storage流程不太一样，所以这里就覆写这个Init方法
	// 如果设置了数据库的话需要切换数据库
	if x.options.Schema != "" {
		// 切换到schema，如果需要的话，但是schema不会自动创建，需要使用者自己创建，会自动创建的只有存放锁信息的表
		_, err = db.ExecContext(ctx, fmt.Sprintf("SET search_path TO %s ", x.options.Schema))
		if err != nil {
			return err
		}
	}

	// 创建存储锁信息需要的表
	createTableSql := `CREATE TABLE IF NOT EXISTS %s (
    lock_id VARCHAR(255) NOT NULL PRIMARY KEY,
    owner_id VARCHAR(255) NOT NULL, 
    version BIGINT NOT NULL,
    lock_information_json_string TEXT NOT NULL
)`
	_, err = db.ExecContext(ctx, fmt.Sprintf(createTableSql, x.options.GetTableName()))
	if err != nil {
		return err
	}

	return nil
}

// duplicate key value violates unique constraint

func (x *PostgresqlStorage) CreateWithVersion(ctx context.Context, lockId string, version storage.Version, lockInformation *storage.LockInformation) (returnError error) {

	returnError = x.SqlBasedStorage.CreateWithVersion(ctx, lockId, version, lockInformation)
	if returnError != nil {
		// 主键唯一约束冲突表示"锁记录已存在"，按 Storage 契约
		// （go-storage/storage.go 的 CreateWithVersion 定义）返回 ErrLockAlreadyExists。
		// 曾误映射为 ErrVersionMiss：二者在 Lock/TryLock 的抢占重试里等价，但到了
		// lockNotExists（竞态下另一竞争者先插入）只有 ErrVersionMiss 被当作可重试，
		// 映射成 AlreadyExists 才能与 mysql/oracle/db2 等其它方言口径一致。
		// pq: duplicate key value violates unique constraint "storage_lock_pkey"
		if strings.Contains(returnError.Error(), "duplicate key value violates unique constraint") {
			return storage_lock.ErrLockAlreadyExists
		}
	}
	return returnError
}

func (x *PostgresqlStorage) GetTime(ctx context.Context) (time.Time, error) {

	// 与 SQL 基类一致：注入了外部时间源就走注入的，不再查库。
	// 基类持有的 options 与本文 options 是同一个实例（构造时传入），
	// 因此基类 options.SetTimeProvider 的注入对本覆写方法同样生效。
	if x.options != nil && x.options.TimeProvider != nil {
		return x.options.TimeProvider.GetTime(ctx)
	}

	db, err := x.options.ConnectionManager.Take(ctx)
	if err != nil {
		return time.Time{}, err
	}
	defer func() {
		_ = x.options.ConnectionManager.Return(ctx, db)
	}()

	var zero time.Time
	// 用 QueryContext 而非 Query：ctx 取消/超时需要能中断查询，与
	// go-sql-based-storage.GetTime 的修复保持一致，否则看门狗续租路径可能卡在这里。
	rs, err := db.QueryContext(ctx, "SELECT CURRENT_TIMESTAMP")
	if err != nil {
		return zero, err
	}
	defer func() {
		_ = rs.Close()
	}()
	if !rs.Next() {
		return zero, ErrQueryPostgresqlServerTime
	}
	var databaseTime time.Time
	err = rs.Scan(&databaseTime)
	if err != nil {
		return zero, err
	}

	return databaseTime, nil
}

func (x *PostgresqlStorage) Watch(ctx context.Context, lockId string) (<-chan *storage.LockInformation, error) {
	return storage.NewPollingLockWatcher(x, 500*time.Millisecond).Watch(ctx, lockId)
}
