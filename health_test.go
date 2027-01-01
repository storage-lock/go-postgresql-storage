package postgresql_storage

import (
	"context"
	"os"
	"testing"

	"github.com/storage-lock/go-storage"
	"github.com/stretchr/testify/assert"
)

// TestPostgresqlStorageHealth 连真实 PostgreSQL 验证 HealthCheckable：
// 连得上时返回 nil；连接池被 Shutdown 之后必须报错；零值不得 panic。
//
// PostgreSQL 的 Health 由嵌入的 SqlBasedStorage 提供，这个用例是「方言层没有
// 把探活挡掉」的回归——方言覆盖了 Init/Capabilities 等方法，很容易顺带把
// 内嵌的健康检查遮蔽掉。
func TestPostgresqlStorageHealth(t *testing.T) {
	dsn := os.Getenv("STORAGE_LOCK_POSTGRESQL_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@127.0.0.1:15432/storage_lock_test?sslmode=disable"
	}
	ctx := context.Background()
	cm := NewPostgresqlConnectionGetterFromDsn(dsn)
	s, err := NewPostgresqlStorage(ctx, NewPostgresqlStorageOptions().
		SetConnectionManager(cm).
		SetTableName("health_probe"))
	if err != nil {
		t.Skipf("PostgreSQL 不可用，跳过：%v", err)
	}
	var health storage.HealthCheckable = s
	assert.Nil(t, health.Health(ctx))

	assert.Nil(t, cm.Shutdown(ctx))
	assert.NotNil(t, health.Health(ctx))

	// 零值方言的嵌入指针为 nil，探针必须报错而不是 SIGSEGV：
	// 这条挡住的是「/health 请求把进程打挂」，比探测失败严重得多。
	var zero SqlBasedStorageHealthProbe
	assert.NotNil(t, zero.Health(ctx))
}

// SqlBasedStorageHealthProbe 是零值 PostgresqlStorage 的最小替身：
// 嵌入的 *SqlBasedStorage 为 nil，用来验证方言零值上的 Health 不会解引用崩溃。
type SqlBasedStorageHealthProbe struct {
	PostgresqlStorage
}
