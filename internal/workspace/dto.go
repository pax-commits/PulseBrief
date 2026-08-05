package workspace

import "time"

type WorkspaceCreateRequest struct {
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	WatchConfig  WatchConfig       `json:"watchConfig"`
	WorkSchedule WorkSchedule      `json:"workSchedule"`
	ReportConfig ReportConfig      `json:"reportConfig"`
	AIConfig     AIConfigReference `json:"aiConfig"`
}

// WorkspaceResponse 是返回给前端的工作空间数据。
//
// 不建议直接把 Workspace 领域实体暴露给前端，
// 因此前端使用单独的 Response DTO。
type WorkspaceResponse struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      string `json:"status"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
