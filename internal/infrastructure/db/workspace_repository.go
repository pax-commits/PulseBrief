package db

import (
	ws "PulseBrief/internal/workspace"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"
)

// workspaceRepository 是 Workspace 仓储的 SQLite 实现。
type workspaceRepository struct {
	db *sql.DB
}

// 确保 workspaceRepository 实现了 workspace.Repository 接口。
var _ ws.Repository = (*workspaceRepository)(nil)

// NewWorkspaceRepository 创建 Workspace 仓储。
func NewWorkspaceRepository(db *sql.DB) ws.Repository {
	return &workspaceRepository{
		db: db,
	}
}

func (w *workspaceRepository) List(
	ctx context.Context,
) ([]*ws.Workspace, error) {
	const query = `
SELECT
    id,
    name,
    description,
    status,
    watch_config,
    work_schedule,
    report_config,
    ai_config,
    created_at,
    updated_at
FROM workspaces
ORDER BY created_at DESC;
`

	rows, err := w.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("查询 workspace 列表失败: %w", err)
	}
	defer rows.Close()

	result := make([]*ws.Workspace, 0)

	for rows.Next() {
		obj, err := scanWorkspace(rows)
		if err != nil {
			return nil, fmt.Errorf(
				"读取 workspace 数据失败: %w",
				err,
			)
		}

		result = append(result, obj)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf(
			"遍历 workspace 数据失败: %w",
			err,
		)
	}

	return result, nil
}

// Create 新增工作空间。
func (w *workspaceRepository) Create(
	ctx context.Context,
	obj *ws.Workspace,
) error {
	if obj == nil {
		return fmt.Errorf("创建 workspace 失败: workspace 不能为空")
	}

	if err := obj.Validate(); err != nil {
		return fmt.Errorf("创建 workspace 失败: %w", err)
	}

	watchConfigJSON, err := marshalJSON("watch_config", obj.WatchConfig)
	if err != nil {
		return err
	}

	workScheduleJSON, err := marshalJSON("work_schedule", obj.WorkSchedule)
	if err != nil {
		return err
	}

	reportConfigJSON, err := marshalJSON("report_config", obj.ReportConfig)
	if err != nil {
		return err
	}

	aiConfigJSON, err := marshalJSON("ai_config", obj.AIConfig)
	if err != nil {
		return err
	}

	const query = `
INSERT INTO workspaces (
    id,
    name,
    description,
    status,
    watch_config,
    work_schedule,
    report_config,
    ai_config,
    created_at,
    updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
`

	_, err = w.db.ExecContext(
		ctx,
		query,
		obj.ID,
		obj.Name,
		obj.Description,
		string(obj.Status),
		watchConfigJSON,
		workScheduleJSON,
		reportConfigJSON,
		aiConfigJSON,
		formatTime(obj.CreatedAt),
		formatTime(obj.UpdatedAt),
	)
	if err != nil {
		return fmt.Errorf(
			"创建 workspace 失败，id=%q, name=%q: %w",
			obj.ID,
			obj.Name,
			err,
		)
	}

	return nil
}

// Update 更新工作空间。
func (w *workspaceRepository) Update(
	ctx context.Context,
	obj *ws.Workspace,
) error {
	if obj == nil {
		return fmt.Errorf("更新 workspace 失败: workspace 不能为空")
	}

	if err := obj.Validate(); err != nil {
		return fmt.Errorf("更新 workspace 失败: %w", err)
	}

	watchConfigJSON, err := marshalJSON("watch_config", obj.WatchConfig)
	if err != nil {
		return err
	}

	workScheduleJSON, err := marshalJSON("work_schedule", obj.WorkSchedule)
	if err != nil {
		return err
	}

	reportConfigJSON, err := marshalJSON("report_config", obj.ReportConfig)
	if err != nil {
		return err
	}

	aiConfigJSON, err := marshalJSON("ai_config", obj.AIConfig)
	if err != nil {
		return err
	}

	const query = `
UPDATE workspaces
SET
    name = ?,
    description = ?,
    status = ?,
    watch_config = ?,
    work_schedule = ?,
    report_config = ?,
    ai_config = ?,
    updated_at = ?
WHERE id = ?;
`

	result, err := w.db.ExecContext(
		ctx,
		query,
		obj.Name,
		obj.Description,
		string(obj.Status),
		watchConfigJSON,
		workScheduleJSON,
		reportConfigJSON,
		aiConfigJSON,
		formatTime(obj.UpdatedAt),
		obj.ID,
	)
	if err != nil {
		return fmt.Errorf(
			"更新 workspace 失败，id=%q: %w",
			obj.ID,
			err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"获取 workspace 更新行数失败，id=%q: %w",
			obj.ID,
			err,
		)
	}

	if affected == 0 {
		return fmt.Errorf(
			"更新 workspace 失败，id=%q: %w",
			obj.ID,
			sql.ErrNoRows,
		)
	}

	return nil
}

// Delete 删除工作空间。
func (w *workspaceRepository) Delete(
	ctx context.Context,
	id string,
) error {
	if id == "" {
		return fmt.Errorf("删除 workspace 失败: id 不能为空")
	}

	const query = `
DELETE FROM workspaces
WHERE id = ?;
`

	result, err := w.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf(
			"删除 workspace 失败，id=%q: %w",
			id,
			err,
		)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(
			"获取 workspace 删除行数失败，id=%q: %w",
			id,
			err,
		)
	}

	if affected == 0 {
		return fmt.Errorf(
			"删除 workspace 失败，id=%q: %w",
			id,
			sql.ErrNoRows,
		)
	}

	return nil
}

// FindByID 根据 ID 查询工作空间。
func (w *workspaceRepository) FindByID(
	ctx context.Context,
	id string,
) (*ws.Workspace, error) {
	if id == "" {
		return nil, fmt.Errorf("查询 workspace 失败: id 不能为空")
	}

	const query = `
SELECT
    id,
    name,
    description,
    status,
    watch_config,
    work_schedule,
    report_config,
    ai_config,
    created_at,
    updated_at
FROM workspaces
WHERE id = ?;
`

	row := w.db.QueryRowContext(ctx, query, id)

	obj, err := scanWorkspace(row)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf(
				"workspace 不存在，id=%q: %w",
				id,
				sql.ErrNoRows,
			)
		}

		return nil, fmt.Errorf(
			"查询 workspace 失败，id=%q: %w",
			id,
			err,
		)
	}

	return obj, nil
}

func (r *workspaceRepository) queryWorkspaceList(ctx context.Context, query ws.WorkspaceListQuery) ([]ws.WorkspaceListItem, error) {
	sqlText := `
		SELECT
			id,
			name,
			description,
			status
		FROM workspaces
		WHERE
			(? = '' OR name LIKE ?)
			AND (? = '' OR status = ?)
		ORDER BY created_at DESC, id DESC
		LIMIT ?
		OFFSET ?
	`

	keyword := ""
	if query.Keyword != "" {
		keyword = "%" + query.Keyword + "%"
	}

	rows, err := r.db.QueryContext(
		ctx,
		sqlText,
		query.Keyword,
		keyword,
		query.Status,
		query.Status,
		query.Limit,
		query.Offset,
	)
	if err != nil {
		return nil, fmt.Errorf("查询工作空间列表失败: %w", err)
	}
	defer rows.Close()

	items := make([]ws.WorkspaceListItem, 0, query.Limit)

	for rows.Next() {
		var item ws.WorkspaceListItem

		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Description,
			&item.Status,
		); err != nil {
			return nil, fmt.Errorf("扫描工作空间列表失败: %w", err)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("遍历工作空间列表失败: %w", err)
	}

	return items, nil
}

func (r *workspaceRepository) countWorkspaceList(ctx context.Context, query ws.WorkspaceListQuery) (int64, error) {
	sqlText := `
		SELECT COUNT(1)
		FROM workspaces
		WHERE
			(? = '' OR name LIKE ?)
			AND (? = '' OR status = ?)
	`

	keyword := ""
	if query.Keyword != "" {
		keyword = "%" + query.Keyword + "%"
	}

	var total int64

	err := r.db.QueryRowContext(
		ctx,
		sqlText,
		query.Keyword,
		keyword,
		query.Status,
		query.Status,
	).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("查询工作空间总数失败: %w", err)
	}

	return total, nil
}

// List 查询所有工作空间。
func (r *workspaceRepository) ListPage(ctx context.Context, query ws.WorkspaceListQuery) ([]ws.WorkspaceListItem, int64, error) {
	items, err := r.queryWorkspaceList(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	total, err := r.countWorkspaceList(ctx, query)
	if err != nil {
		return nil, 0, err
	}

	return items, total, nil
}

// ExistsByName 判断工作空间名称是否存在。
//
// excludeID 用于更新场景：排除当前正在更新的工作空间。
func (w *workspaceRepository) ExistsByName(
	ctx context.Context,
	name string,
	excludeID string,
) (bool, error) {
	const query = `
SELECT EXISTS (
    SELECT 1
    FROM workspaces
    WHERE name = ?
      AND (? = '' OR id <> ?)
);
`

	var exists int

	err := w.db.QueryRowContext(
		ctx,
		query,
		name,
		excludeID,
		excludeID,
	).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf(
			"检查 workspace 名称是否存在失败，name=%q: %w",
			name,
			err,
		)
	}

	return exists == 1, nil
}

// rowScanner 同时兼容 *sql.Row 和 *sql.Rows。
type rowScanner interface {
	Scan(dest ...any) error
}

// scanWorkspace 将一行数据库记录转换成 Workspace。
func scanWorkspace(scanner rowScanner) (*ws.Workspace, error) {
	var (
		obj ws.Workspace

		status string

		watchConfigJSON  string
		workScheduleJSON string
		reportConfigJSON string
		aiConfigJSON     string

		createdAt string
		updatedAt string
	)

	err := scanner.Scan(
		&obj.ID,
		&obj.Name,
		&obj.Description,
		&status,
		&watchConfigJSON,
		&workScheduleJSON,
		&reportConfigJSON,
		&aiConfigJSON,
		&createdAt,
		&updatedAt,
	)
	if err != nil {
		return nil, err
	}

	obj.Status = ws.Status(status)

	if err := unmarshalJSON(
		"watch_config",
		watchConfigJSON,
		&obj.WatchConfig,
	); err != nil {
		return nil, err
	}

	if err := unmarshalJSON(
		"work_schedule",
		workScheduleJSON,
		&obj.WorkSchedule,
	); err != nil {
		return nil, err
	}

	if err := unmarshalJSON(
		"report_config",
		reportConfigJSON,
		&obj.ReportConfig,
	); err != nil {
		return nil, err
	}

	if err := unmarshalJSON(
		"ai_config",
		aiConfigJSON,
		&obj.AIConfig,
	); err != nil {
		return nil, err
	}

	obj.CreatedAt, err = parseTime(createdAt)
	if err != nil {
		return nil, fmt.Errorf(
			"解析 workspace.created_at 失败，value=%q: %w",
			createdAt,
			err,
		)
	}

	obj.UpdatedAt, err = parseTime(updatedAt)
	if err != nil {
		return nil, fmt.Errorf(
			"解析 workspace.updated_at 失败，value=%q: %w",
			updatedAt,
			err,
		)
	}

	return &obj, nil
}

func marshalJSON(fieldName string, value any) (string, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf(
			"序列化 %s 失败: %w",
			fieldName,
			err,
		)
	}

	return string(data), nil
}

func unmarshalJSON(
	fieldName string,
	data string,
	target any,
) error {
	if data == "" {
		data = "{}"
	}

	if err := json.Unmarshal([]byte(data), target); err != nil {
		return fmt.Errorf(
			"反序列化 %s 失败，value=%q: %w",
			fieldName,
			data,
			err,
		)
	}

	return nil
}

func formatTime(value time.Time) string {
	return value.UTC().Format(time.RFC3339Nano)
}

func parseTime(value string) (time.Time, error) {
	return time.Parse(time.RFC3339Nano, value)
}

// InitSchema 初始化数据库表。
//
// 使用 CREATE TABLE IF NOT EXISTS，因此应用每次启动时都可以调用。
func InitSchema(ctx context.Context, db *sql.DB) error {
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

	if _, err := db.ExecContext(ctx, createWorkspaceTable); err != nil {
		return fmt.Errorf("创建 workspaces 表失败: %w", err)
	}

	return nil
}
