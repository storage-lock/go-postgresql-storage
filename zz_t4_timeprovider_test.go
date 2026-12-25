package postgresql_storage

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/storage-lock/go-storage"
	"github.com/stretchr/testify/assert"
)

// zzT4FixedTimeProvider 记录调用次数的固定时间源，用于验证 options 上的
// TimeProvider 是否真的透传到 SQL 基类的 GetTime。
type zzT4FixedTimeProvider struct {
	value time.Time
	calls int
}

func (p *zzT4FixedTimeProvider) GetTime(ctx context.Context) (time.Time, error) {
	p.calls++
	return p.value, nil
}

var _ storage.TimeProvider = &zzT4FixedTimeProvider{}

// TestZZT4_TimeProviderPassthrough 注入的 TimeProvider 必须生效：sqlmock 上不设任何
// 期望，一旦 GetTime 仍去查库，期望落空会让测试直接失败。
func TestZZT4_TimeProviderPassthrough(t *testing.T) {
	db, mock, err := sqlmock.New()
	assert.NoError(t, err)
	defer db.Close()
	// 构造函数会执行 Init 建表，这是唯一被允许的 SQL；
	// GetTime 若仍然查库，sqlmock 会因多余的调用直接让断言失败。
	mock.ExpectExec("SET search_path").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec("CREATE TABLE").WillReturnResult(sqlmock.NewResult(0, 0))

	injected := time.Date(2026, 12, 25, 10, 20, 30, 123456789, time.UTC)
	provider := &zzT4FixedTimeProvider{value: injected}

	opts := NewPostgresqlStorageOptions().
		SetConnectionManager(storage.NewFixedSqlDBConnectionManager(db)).
		SetTimeProvider(provider)
	s, err := NewPostgresqlStorage(context.Background(), opts)
	assert.NoError(t, err)

	got, err := s.GetTime(context.Background())
	assert.NoError(t, err)
	assert.Equal(t, 1, provider.calls, "TimeProvider 未被调用：options 透传断了")
	assert.True(t, injected.Equal(got), "注入的时间源必须被原样采用：want=%v got=%v", injected, got)
}
