package sqlite

import (
	"context"
	"database/sql"
	"fmt"
)

// InitSchema 初始化数据库表。
//
// 使用 CREATE TABLE IF NOT EXISTS，因此应用每次启动时都可以调用。
func InitSchema(
	ctx context.Context,
	db *sql.DB,
) error {
	const createWorkspaceTable = `
CREATE TABLE IF NOT EXISTS workspaces (
    id              TEXT PRIMARY KEY,
    name            TEXT NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    status          TEXT NOT NULL DEFAULT 'disabled',

    watch_config    TEXT NOT NULL DEFAULT '{}',
    work_schedule   TEXT NOT NULL DEFAULT '{}',
    report_config   TEXT NOT NULL DEFAULT '{}',
    ai_config       TEXT NOT NULL DEFAULT '{}',

    created_at      DATETIME NOT NULL,
    updated_at      DATETIME NOT NULL,

    CONSTRAINT uk_workspaces_name UNIQUE (name),
    CONSTRAINT ck_workspaces_status
        CHECK (status IN ('enabled', 'disabled'))
);
`

	if _, err := db.ExecContext(
		ctx,
		createWorkspaceTable,
	); err != nil {
		return fmt.Errorf("创建 workspaces 表失败: %w", err)
	}

	return nil
}
