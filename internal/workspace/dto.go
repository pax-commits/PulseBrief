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
