package postgresql_storage

import (
	"database/sql"
	"fmt"
	"github.com/storage-lock/go-storage"
)

// PostgresqlStorageOptions 创建postgresql时的各种参数选项
type PostgresqlStorageOptions struct {

	// 存在哪个schema下，默认是public
	Schema string

	// 存放锁的表的名字，默认是storage_lock
	TableName string

	// 用于获取数据库连接
	ConnectionManager storage.ConnectionManager[*sql.DB]

	// TimeProvider 可选的外部时间源（NTP 等）。设置后 GetTime 不再查询数据库，
	// 直接使用注入的时间源；不设置则用服务端 CURRENT_TIMESTAMP。
	TimeProvider storage.TimeProvider
}

// NewPostgresqlStorageOptions 创建一个Storage选项
func NewPostgresqlStorageOptions() *PostgresqlStorageOptions {
	return &PostgresqlStorageOptions{
		Schema:    DefaultPostgresqlStorageSchema,
		TableName: storage.DefaultStorageTableName,
	}
}

func (x *PostgresqlStorageOptions) SetSchema(schema string) *PostgresqlStorageOptions {
	x.Schema = schema
	return x
}

func (x *PostgresqlStorageOptions) GetSchema() string {
	if x.Schema == "" {
		x.Schema = DefaultPostgresqlStorageSchema
	}
	return x.Schema
}

func (x *PostgresqlStorageOptions) SetTableName(tableName string) *PostgresqlStorageOptions {
	x.TableName = tableName
	return x
}

func (x *PostgresqlStorageOptions) GetTableName() string {
	if x.TableName == "" {
		x.TableName = storage.DefaultStorageTableName
	}
	return x.TableName
}

func (x *PostgresqlStorageOptions) GetTableFullName() string {
	return fmt.Sprintf("%s.%s", x.GetSchema(), x.GetTableName())
}

func (x *PostgresqlStorageOptions) SetConnectionManager(connectionManager storage.ConnectionManager[*sql.DB]) *PostgresqlStorageOptions {
	x.ConnectionManager = connectionManager
	return x
}

// SetTimeProvider 注入外部时间源，见字段 TimeProvider 的说明。传 nil 表示用服务端时间。
func (x *PostgresqlStorageOptions) SetTimeProvider(timeProvider storage.TimeProvider) *PostgresqlStorageOptions {
	x.TimeProvider = timeProvider
	return x
}

func (x *PostgresqlStorageOptions) Check() error {

	// 决策：空值 = "没设置"，回填默认值而不是报错。
	// schema/表名这类参数默认值本身是安全的（public / storage_lock），构造函数
	// NewPostgresqlStorageOptions() 已预置；这里再兜一次是为了兼容零值构造
	// （&PostgresqlStorageOptions{ConnectionManager: cm}）的写法，
	// 以及 SetSchema("") 显式清空后仍能落到 public。真正必须显式提供的是
	// ConnectionManager（见下方），缺了直接报错。
	if x.Schema == "" {
		x.Schema = DefaultPostgresqlStorageSchema
	}

	if x.TableName == "" {
		x.TableName = storage.DefaultStorageTableName
	}

	if x.ConnectionManager == nil {
		return fmt.Errorf("ConnectionManager can not nil")
	}

	return nil
}
