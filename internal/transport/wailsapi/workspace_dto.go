package wailsapi

import "PulseBrief/internal/workspace"

// WorkspacePageResponse 工作空间分页响应。
type WorkspacePageResponse struct {
	Items       []workspace.WorkspaceListItem `json:"items"`
	Total       int64                         `json:"total"`
	Page        int                           `json:"page"`
	PageSize    int                           `json:"pageSize"`
	TotalPages  int                           `json:"totalPages"`
	HasPrevious bool                          `json:"hasPrevious"`
	HasNext     bool                          `json:"hasNext"`
}
