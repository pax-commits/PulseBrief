package workspace

type WorkspaceCreateRequest struct {
	Name         string            `json:"name"`
	Description  string            `json:"description"`
	WatchConfig  WatchConfig       `json:"watchConfig"`
	WorkSchedule WorkSchedule      `json:"workSchedule"`
	ReportConfig ReportConfig      `json:"reportConfig"`
	AIConfig     AIConfigReference `json:"aiConfig"`
}
