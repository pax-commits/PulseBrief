package workspace

// WorkspaceCreateRequest 创建工作空间请求。
type WorkspaceCreateRequest struct {
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	WatchConfig  WatchConfig       `json:"watchConfig"`
	WorkSchedule WorkSchedule      `json:"workSchedule"`
	ReportConfig ReportConfig      `json:"reportConfig"`
	AIConfig     AIConfigReference `json:"aiConfig"`
}

// WorkspaceUpdateRequest 更新工作空间请求。
//
// Status 不放在这里修改，启用和禁用通过单独接口完成。
type WorkspaceUpdateRequest struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	WatchConfig  WatchConfig       `json:"watchConfig"`
	WorkSchedule WorkSchedule      `json:"workSchedule"`
	ReportConfig ReportConfig      `json:"reportConfig"`
	AIConfig     AIConfigReference `json:"aiConfig"`
}

// WorkspaceListRequest 查询工作空间列表请求。
type WorkspaceListRequest struct {
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
	Keyword  string `json:"keyword"`
	Status   string `json:"status"`
}

// WorkspaceListQuery 是 Service 传给 Repository 的查询条件。
//
// Page、PageSize 不直接传入 Repository，
// Service 会将其转换成 Limit、Offset。
type WorkspaceListQuery struct {
	Keyword string
	Status  string
	Limit   int
	Offset  int
}

// WorkspaceListItem 是工作空间列表项。
//
// 列表查询不需要返回完整 Workspace，避免把大量配置字段都带回来。
type WorkspaceListItem struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`
}
