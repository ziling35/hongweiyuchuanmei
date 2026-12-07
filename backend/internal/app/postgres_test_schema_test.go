package app

import (
	"fmt"
	"sync/atomic"
	"time"
)

// testPostgresSchemaSeq 为同一进程内的测试 schema 名提供单调递增后缀。
var testPostgresSchemaSeq atomic.Uint64

// newTestPostgresSchemaName 生成独立的 PostgreSQL 测试 schema 名。
//
// 只用 time.Now().UnixNano() 会撞名：并行子用例在同一时钟粒度内连续取名时可能拿到
// 相同的时间戳，随后 CREATE SCHEMA 直接报 duplicate key value violates unique
// constraint "pg_namespace_nspname_index"（SQLSTATE 23505）。因此再拼一个进程内自增
// 序号，跨进程仍靠时间戳区分。
func newTestPostgresSchemaName(prefix string) string {
	return fmt.Sprintf("%s_%d_%d", prefix, time.Now().UnixNano(), testPostgresSchemaSeq.Add(1))
}
