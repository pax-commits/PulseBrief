package workspace

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"PulseBrief/util"
)

// Status 表示工作空间状态。
type Status string

const (
	// StatusEnabled 表示工作空间已启用，可以执行扫描和自动报告任务。
	StatusEnabled Status = "enabled"

	// StatusDisabled 表示工作空间已禁用，不再执行扫描和自动报告任务。
	StatusDisabled Status = "disabled"
)

// ChangeDetectionMode 表示文件变化检测方式。
type ChangeDetectionMode string

const (
	// ChangeDetectionContentHash 通过文件内容哈希判断是否变化。
	ChangeDetectionContentHash ChangeDetectionMode = "content_hash"

	// ChangeDetectionModTime 通过文件修改时间判断是否变化。
	ChangeDetectionModTime ChangeDetectionMode = "mod_time"

	// ChangeDetectionGitDiff 通过 Git diff 获取代码变化。
	ChangeDetectionGitDiff ChangeDetectionMode = "git_diff"
)

// ReportGenerateMode 表示报告生成方式。
type ReportGenerateMode string

const (
	// ReportGenerateAuto 到达指定时间后自动生成。
	ReportGenerateAuto ReportGenerateMode = "auto"

	// ReportGenerateManual 由用户手动触发生成。
	ReportGenerateManual ReportGenerateMode = "manual"
)

// Workspace 表示一个独立的工作空间。
//
// 一个工作空间对应：
//   - 一组需要监听的工作目录和文件
//   - 一套工作时间配置
//   - 一套日报、周报生成规则
//   - 一个 AI 配置引用
//
// Workspace 只负责工作空间自身的业务规则，不直接负责数据库读写、
// 文件扫描、AI 调用和任务调度。
type Workspace struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Status      Status `json:"status"`

	WatchConfig  WatchConfig       `json:"watchConfig"`
	WorkSchedule WorkSchedule      `json:"workSchedule"`
	ReportConfig ReportConfig      `json:"reportConfig"`
	AIConfig     AIConfigReference `json:"aiConfig"`

	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// NewWorkspace 创建并初始化一个新的工作空间。
//
// 它负责清理基础字段、设置默认启用状态和创建时间，
// 并在返回前校验工作空间及所有子配置是否合法。
func NewWorkspace(
	id string,
	name string,
	description string,
	watchConfig WatchConfig,
	workSchedule WorkSchedule,
	reportConfig ReportConfig,
	aiConfig AIConfigReference,
) (*Workspace, error) {
	now := time.Now()

	workspace := &Workspace{
		ID:           strings.TrimSpace(id),
		Name:         strings.TrimSpace(name),
		Description:  strings.TrimSpace(description),
		Status:       StatusEnabled,
		WatchConfig:  watchConfig.Normalized(),
		WorkSchedule: workSchedule.Normalized(),
		ReportConfig: reportConfig.Normalized(),
		AIConfig:     aiConfig.Normalized(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := workspace.Validate(); err != nil {
		return nil, err
	}

	return workspace, nil
}

// Validate 校验工作空间及其所有配置是否合法。
//
// 通常在创建工作空间、更新配置以及保存到数据库之前调用，
// 用于防止名称为空、状态非法或子配置不完整等问题。
func (w *Workspace) Validate() error {
	if w == nil {
		return errors.New("workspace is nil")
	}

	if strings.TrimSpace(w.ID) == "" {
		return errors.New("workspace id is empty")
	}

	if strings.TrimSpace(w.Name) == "" {
		return errors.New("workspace name is empty")
	}

	switch w.Status {
	case StatusEnabled, StatusDisabled:
	default:
		return fmt.Errorf("invalid workspace status %q", w.Status)
	}

	if err := w.WatchConfig.Validate(); err != nil {
		return fmt.Errorf("invalid watch config: %w", err)
	}

	if err := w.WorkSchedule.Validate(); err != nil {
		return fmt.Errorf("invalid work schedule: %w", err)
	}

	if err := w.ReportConfig.Validate(); err != nil {
		return fmt.Errorf("invalid report config: %w", err)
	}

	if err := w.AIConfig.Validate(); err != nil {
		return fmt.Errorf("invalid AI config: %w", err)
	}

	if w.CreatedAt.IsZero() {
		return errors.New("created time is zero")
	}

	if w.UpdatedAt.IsZero() {
		return errors.New("updated time is zero")
	}

	if w.UpdatedAt.Before(w.CreatedAt) {
		return errors.New("updated time cannot be earlier than created time")
	}

	return nil
}

// Enable 启用当前工作空间。
//
// 启用后，调度器才可以扫描该工作空间的文件，
// 并按照配置生成阶段总结、日报和周报。
func (w *Workspace) Enable() {
	if w == nil || w.Status == StatusEnabled {
		return
	}

	w.Status = StatusEnabled
	w.Touch()
}

// Disable 禁用当前工作空间。
//
// 禁用后，调度器应停止扫描文件和自动生成报告，
// 但工作空间配置和历史记录仍然保留。
func (w *Workspace) Disable() {
	if w == nil || w.Status == StatusDisabled {
		return
	}

	w.Status = StatusDisabled
	w.Touch()
}

// IsEnabled 判断工作空间当前是否处于启用状态。
//
// 调度器在执行文件扫描、阶段总结和报告任务前，
// 应先通过该方法判断工作空间是否允许运行。
func (w Workspace) IsEnabled() bool {
	return w.Status == StatusEnabled
}

// Rename 修改工作空间名称。
//
// 该方法会校验新名称不能为空，并在修改成功后更新 UpdatedAt。
func (w *Workspace) Rename(name string) error {
	if w == nil {
		return errors.New("workspace is nil")
	}

	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("workspace name is empty")
	}

	if w.Name == name {
		return nil
	}

	w.Name = name
	w.Touch()
	return nil
}

// UpdateDescription 修改工作空间描述。
//
// 描述允许为空，主要用于记录工作空间对应的项目或工作内容。
func (w *Workspace) UpdateDescription(description string) {
	if w == nil {
		return
	}

	description = strings.TrimSpace(description)
	if w.Description == description {
		return
	}

	w.Description = description
	w.Touch()
}

// UpdateWatchConfig 更新文件监听配置。
//
// 更新前会规范化并校验目录、文件后缀、扫描周期等配置。
// 更新成功后，监听服务通常需要重新加载该工作空间。
func (w *Workspace) UpdateWatchConfig(config WatchConfig) error {
	if w == nil {
		return errors.New("workspace is nil")
	}

	config = config.Normalized()
	if err := config.Validate(); err != nil {
		return fmt.Errorf("invalid watch config: %w", err)
	}

	w.WatchConfig = config
	w.Touch()
	return nil
}

// UpdateWorkSchedule 更新工作时间配置。
//
// 更新前会规范化并校验工作日、开始时间、结束时间和时区等信息。
// 更新成功后，调度器应重新计算下一次扫描和报告生成时间。
func (w *Workspace) UpdateWorkSchedule(schedule WorkSchedule) error {
	if w == nil {
		return errors.New("workspace is nil")
	}

	schedule = schedule.Normalized()
	if err := schedule.Validate(); err != nil {
		return fmt.Errorf("invalid work schedule: %w", err)
	}

	w.WorkSchedule = schedule
	w.Touch()
	return nil
}

// UpdateReportConfig 更新日报和周报配置。
//
// 更新前会规范化并校验日报、周报的生成方式、生成时间及输出配置。
func (w *Workspace) UpdateReportConfig(config ReportConfig) error {
	if w == nil {
		return errors.New("workspace is nil")
	}

	config = config.Normalized()
	if err := config.Validate(); err != nil {
		return fmt.Errorf("invalid report config: %w", err)
	}

	w.ReportConfig = config
	w.Touch()
	return nil
}

// UpdateAIConfig 修改当前工作空间使用的 AI 配置引用。
//
// 该方法只更新 AI 配置引用，不应直接保存 API Key 等敏感信息。
func (w *Workspace) UpdateAIConfig(config AIConfigReference) error {
	if w == nil {
		return errors.New("workspace is nil")
	}

	config = config.Normalized()
	if err := config.Validate(); err != nil {
		return fmt.Errorf("invalid AI config: %w", err)
	}

	w.AIConfig = config
	w.Touch()
	return nil
}

// CanScan 判断当前时间是否允许扫描工作文件。
//
// 工作空间必须处于启用状态；如果配置要求在非工作时间暂停扫描，
// 当前时间还必须处于允许工作的日期和时间范围内。
func (w Workspace) CanScan(now time.Time) bool {
	if !w.IsEnabled() {
		return false
	}

	return w.WorkSchedule.IsScanningAllowed(now)
}

// ShouldGenerateDailyReport 判断当前是否应该自动生成日报。
//
// 它综合判断工作空间状态、日报配置、工作日、生成时间，
// 以及当天是否已经生成过日报。手动模式始终返回 false。
func (w Workspace) ShouldGenerateDailyReport(now, lastGeneratedAt time.Time) bool {
	if !w.IsEnabled() {
		return false
	}

	return w.ReportConfig.ShouldGenerateDailyReport(now, lastGeneratedAt, w.WorkSchedule)
}

// ShouldGenerateWeeklyReport 判断当前是否应该自动生成周报。
//
// 它综合判断工作空间状态、周报配置、指定星期、生成时间，
// 以及本周是否已经生成过周报。手动模式始终返回 false。
func (w Workspace) ShouldGenerateWeeklyReport(now, lastGeneratedAt time.Time) bool {
	if !w.IsEnabled() {
		return false
	}

	return w.ReportConfig.ShouldGenerateWeeklyReport(now, lastGeneratedAt, w.WorkSchedule)
}

// Touch 将工作空间的更新时间设置为当前时间。
//
// 当工作空间名称、状态或任意配置发生变化时调用，
// 用于记录该工作空间最后一次修改时间。
func (w *Workspace) Touch() {
	if w == nil {
		return
	}

	w.UpdatedAt = time.Now()
}

// WatchConfig 表示工作文件监听配置。
type WatchConfig struct {
	// Paths 是需要监听的文件或目录。
	//
	// 例如：
	//   - /home/user/project
	//   - /home/user/project/README.md
	Paths []string `json:"paths"`

	// FileExtensions 表示需要监听的文件后缀。
	//
	// 例如：.go、.md、.yaml。为空时表示不根据文件后缀过滤。
	FileExtensions []string `json:"fileExtensions"`

	// ExcludePatterns 表示排除规则。
	//
	// 例如：.git、node_modules、vendor、*.log。
	ExcludePatterns []string `json:"excludePatterns"`

	// ScanInterval 表示扫描文件变化的时间间隔。
	ScanInterval time.Duration `json:"scanInterval"`

	// ChangeDetection 表示变化检测方式。
	ChangeDetection ChangeDetectionMode `json:"changeDetection"`

	// FollowSymlinks 表示是否跟随符号链接。
	FollowSymlinks bool `json:"followSymlinks"`

	// MaxFileSize 表示允许读取的单个文件最大字节数。
	MaxFileSize int64 `json:"maxFileSize"`

	// GitEnabled 表示是否启用 Git 仓库感知能力。
	GitEnabled bool `json:"gitEnabled"`
}

// Normalized 返回规范化后的监听配置副本。
//
// 它会清理路径和排除规则中的空白、统一文件后缀格式并去重，
// 但不会检查路径在本机上是否真实存在。
func (c WatchConfig) Normalized() WatchConfig {
	c.Paths = util.UniqueNonEmptyStrings(c.Paths, util.CleanPath)
	c.ExcludePatterns = util.UniqueNonEmptyStrings(c.ExcludePatterns, strings.TrimSpace)
	c.FileExtensions = util.UniqueNonEmptyStrings(c.FileExtensions, util.NormalizeExtension)
	return c
}

// Validate 校验监听配置是否可以用于文件扫描。
//
// 它检查监听路径、扫描周期、最大文件大小和变化检测方式，
// 并确保 Git diff 模式只在启用 Git 感知能力时使用。
func (c WatchConfig) Validate() error {
	c = c.Normalized()

	if len(c.Paths) == 0 {
		return errors.New("at least one watch path is required")
	}

	for _, path := range c.Paths {
		if path == "." || path == "" {
			return fmt.Errorf("invalid watch path %q", path)
		}
	}

	if c.ScanInterval <= 0 {
		return errors.New("scan interval must be greater than zero")
	}

	if c.MaxFileSize <= 0 {
		return errors.New("max file size must be greater than zero")
	}

	switch c.ChangeDetection {
	case ChangeDetectionContentHash, ChangeDetectionModTime:
	case ChangeDetectionGitDiff:
		if !c.GitEnabled {
			return errors.New("git diff change detection requires git to be enabled")
		}
	default:
		return fmt.Errorf("invalid change detection mode %q", c.ChangeDetection)
	}

	return nil
}

// AcceptFile 判断指定文件是否符合当前监听配置。
//
// 它会检查文件后缀和排除规则；为空的后缀列表表示允许所有后缀。
// 该方法只进行路径规则判断，不检查文件是否真实存在或是否为文本文件。
func (c WatchConfig) AcceptFile(path string) bool {
	path = util.CleanPath(path)
	if path == "" || path == "." || c.ShouldExclude(path) {
		return false
	}

	if len(c.FileExtensions) == 0 {
		return true
	}

	extension := util.ExtensionLower(path)
	for _, configured := range c.FileExtensions {
		if util.NormalizeExtension(configured) == extension {
			return true
		}
	}

	return false
}

// ShouldExclude 判断指定路径是否命中排除规则。
//
// 普通名称会匹配路径中的任意同名目录或文件，包含通配符的规则
// 会同时尝试匹配文件名和标准化后的完整路径。
func (c WatchConfig) ShouldExclude(path string) bool {
	return util.ShouldExclude(path, c.ExcludePatterns)
}

// AIConfigReference 表示工作空间所使用的 AI 配置。
//
// 这里只保存引用，不直接保存 API Key。
// API Key 应存放在单独的安全配置或系统凭据存储中。
type AIConfigReference struct {
	// ConfigID 指向单独维护的 AI 配置。
	ConfigID string `json:"configId"`

	// Provider 表示 AI 服务提供商，例如 openai、deepseek 或 ollama。
	Provider string `json:"provider"`

	// Model 表示当前工作空间使用的模型。
	Model string `json:"model"`

	// SummaryPromptTemplateID 表示阶段性工作总结提示词模板。
	SummaryPromptTemplateID string `json:"summaryPromptTemplateId"`

	// DailyPromptTemplateID 表示日报提示词模板。
	DailyPromptTemplateID string `json:"dailyPromptTemplateId"`

	// WeeklyPromptTemplateID 表示周报提示词模板。
	WeeklyPromptTemplateID string `json:"weeklyPromptTemplateId"`

	// Temperature 表示模型生成温度。
	Temperature float64 `json:"temperature"`

	// MaxTokens 表示单次生成允许的最大 Token 数。
	MaxTokens int `json:"maxTokens"`
}

// Normalized 返回清理空白后的 AI 配置引用副本。
func (c AIConfigReference) Normalized() AIConfigReference {
	c.ConfigID = strings.TrimSpace(c.ConfigID)
	c.Provider = strings.TrimSpace(c.Provider)
	c.Model = strings.TrimSpace(c.Model)
	c.SummaryPromptTemplateID = strings.TrimSpace(c.SummaryPromptTemplateID)
	c.DailyPromptTemplateID = strings.TrimSpace(c.DailyPromptTemplateID)
	c.WeeklyPromptTemplateID = strings.TrimSpace(c.WeeklyPromptTemplateID)
	return c
}

// Validate 校验 AI 配置引用是否可以用于调用模型。
//
// 它检查配置引用、提供商、模型、温度和最大 Token 数，
// 但不会校验 API Key，因为敏感凭据不保存在该结构中。
func (c AIConfigReference) Validate() error {
	c = c.Normalized()

	if c.ConfigID == "" {
		return errors.New("AI config id is empty")
	}
	if c.Provider == "" {
		return errors.New("AI provider is empty")
	}
	if c.Model == "" {
		return errors.New("AI model is empty")
	}
	if c.Temperature < 0 || c.Temperature > 2 {
		return errors.New("AI temperature must be between 0 and 2")
	}
	if c.MaxTokens <= 0 {
		return errors.New("AI max tokens must be greater than zero")
	}

	return nil
}

// WorkSchedule 表示工作时间配置。
type WorkSchedule struct {
	// Enabled 表示是否启用工作时间限制。
	Enabled bool `json:"enabled"`

	// Timezone 表示工作空间使用的 IANA 时区，例如 Asia/Shanghai。
	Timezone string `json:"timezone"`

	// Workdays 表示允许工作的星期。
	Workdays []time.Weekday `json:"workdays"`

	// StartTime 表示每日开始工作时间，使用 HH:mm 格式。
	StartTime string `json:"startTime"`

	// EndTime 表示每日结束工作时间，使用 HH:mm 格式。
	EndTime string `json:"endTime"`

	// PauseOutsideWorkTime 表示是否在非工作时间暂停文件扫描。
	PauseOutsideWorkTime bool `json:"pauseOutsideWorkTime"`

	// Holidays 表示额外排除的日期，使用 YYYY-MM-DD 格式。
	Holidays []string `json:"holidays"`
}

// Normalized 返回规范化后的工作时间配置副本。
//
// 它会清理字符串空白并去除重复的工作日和节假日。
func (s WorkSchedule) Normalized() WorkSchedule {
	s.Timezone = strings.TrimSpace(s.Timezone)
	s.StartTime = strings.TrimSpace(s.StartTime)
	s.EndTime = strings.TrimSpace(s.EndTime)

	seenDays := make(map[time.Weekday]struct{}, len(s.Workdays))
	workdays := make([]time.Weekday, 0, len(s.Workdays))
	for _, day := range s.Workdays {
		if _, exists := seenDays[day]; exists {
			continue
		}
		seenDays[day] = struct{}{}
		workdays = append(workdays, day)
	}
	s.Workdays = workdays
	s.Holidays = util.UniqueNonEmptyStrings(s.Holidays, strings.TrimSpace)
	return s
}

// Validate 校验工作时间配置是否有效。
//
// 未启用时间限制时允许配置为空；启用后必须提供合法时区、
// 至少一个工作日以及符合 HH:mm 格式的开始和结束时间。
func (s WorkSchedule) Validate() error {
	s = s.Normalized()
	if !s.Enabled {
		return nil
	}

	if s.Timezone == "" {
		return errors.New("timezone is required when work schedule is enabled")
	}
	if _, err := time.LoadLocation(s.Timezone); err != nil {
		return fmt.Errorf("invalid timezone %q: %w", s.Timezone, err)
	}
	if len(s.Workdays) == 0 {
		return errors.New("at least one workday is required")
	}
	for _, day := range s.Workdays {
		if day < time.Sunday || day > time.Saturday {
			return fmt.Errorf("invalid workday %d", day)
		}
	}
	if _, _, err := util.ParseHHMM(s.StartTime); err != nil {
		return fmt.Errorf("invalid start time: %w", err)
	}
	if _, _, err := util.ParseHHMM(s.EndTime); err != nil {
		return fmt.Errorf("invalid end time: %w", err)
	}
	for _, holiday := range s.Holidays {
		if _, err := time.Parse("2006-01-02", holiday); err != nil {
			return fmt.Errorf("invalid holiday %q, expected YYYY-MM-DD", holiday)
		}
	}

	return nil
}

// Location 返回工作时间配置对应的时区。
//
// 未配置时区或时区无效时返回 time.Local；正常情况下应先调用 Validate。
func (s WorkSchedule) Location() *time.Location {
	if strings.TrimSpace(s.Timezone) == "" {
		return time.Local
	}
	location, err := time.LoadLocation(s.Timezone)
	if err != nil {
		return time.Local
	}
	return location
}

// LocalTime 将指定时间转换到工作空间配置的时区。
func (s WorkSchedule) LocalTime(value time.Time) time.Time {
	return value.In(s.Location())
}

// IsHoliday 判断指定日期是否在工作空间的节假日列表中。
func (s WorkSchedule) IsHoliday(now time.Time) bool {
	localNow := s.LocalTime(now)
	date := localNow.Format("2006-01-02")
	return util.Contains(s.Holidays, date)
}

// IsWorkday 判断指定时间是否属于允许工作的日期。
//
// 未启用工作时间限制时始终返回 true；启用后会同时检查星期和节假日。
func (s WorkSchedule) IsWorkday(now time.Time) bool {
	if !s.Enabled {
		return true
	}

	localNow := s.LocalTime(now)
	if s.IsHoliday(localNow) {
		return false
	}

	return util.Contains(s.Workdays, localNow.Weekday())
}

// IsWorkingTime 判断指定时间是否位于每日工作时间范围内。
//
// 开始和结束时间相同表示全天；结束时间早于开始时间表示跨午夜，
// 例如 22:00 到 06:00。
func (s WorkSchedule) IsWorkingTime(now time.Time) bool {
	if !s.Enabled {
		return true
	}

	localNow := s.LocalTime(now)
	allowed, err := util.IsWithinClockRange(localNow, s.StartTime, s.EndTime)
	return err == nil && allowed
}

// IsScanningAllowed 判断指定时间是否允许执行文件扫描。
//
// 未启用工作时间限制或未要求暂停非工作时间扫描时始终允许；
// 否则只有工作日且处于工作时间范围内时才允许扫描。
func (s WorkSchedule) IsScanningAllowed(now time.Time) bool {
	if !s.Enabled || !s.PauseOutsideWorkTime {
		return true
	}
	return s.IsWorkday(now) && s.IsWorkingTime(now)
}

// ReportConfig 表示日报、周报和阶段总结的生成配置。
type ReportConfig struct {
	// GenerateSegmentSummary 表示文件变化后是否生成阶段性工作总结。
	GenerateSegmentSummary bool `json:"generateSegmentSummary"`

	// MinChangeInterval 表示连续变化合并成一次总结的最短间隔。
	MinChangeInterval time.Duration `json:"minChangeInterval"`

	// DailyReport 表示日报配置。
	DailyReport DailyReportConfig `json:"dailyReport"`

	// WeeklyReport 表示周报配置。
	WeeklyReport WeeklyReportConfig `json:"weeklyReport"`

	// OutputDirectory 表示报告导出目录。
	OutputDirectory string `json:"outputDirectory"`

	// OutputFormats 表示报告输出格式，例如 markdown、text 或 json。
	OutputFormats []string `json:"outputFormats"`

	// RetentionDays 表示历史记录保留天数，0 表示永久保留。
	RetentionDays int `json:"retentionDays"`
}

// Normalized 返回规范化后的报告配置副本。
//
// 它会清理输出目录和格式，并对日报、周报配置进行规范化。
func (c ReportConfig) Normalized() ReportConfig {
	c.OutputDirectory = strings.TrimSpace(c.OutputDirectory)
	c.OutputFormats = util.UniqueNonEmptyStrings(c.OutputFormats, func(value string) string {
		return strings.ToLower(strings.TrimSpace(value))
	})
	c.DailyReport = c.DailyReport.Normalized()
	c.WeeklyReport = c.WeeklyReport.Normalized()
	return c
}

// Validate 校验阶段总结、日报、周报和输出配置是否合法。
func (c ReportConfig) Validate() error {
	c = c.Normalized()

	if c.GenerateSegmentSummary && c.MinChangeInterval <= 0 {
		return errors.New("minimum change interval must be greater than zero when segment summary is enabled")
	}
	if c.MinChangeInterval < 0 {
		return errors.New("minimum change interval cannot be negative")
	}
	if c.RetentionDays < 0 {
		return errors.New("retention days cannot be negative")
	}

	if c.DailyReport.Enabled || c.WeeklyReport.Enabled {
		if c.OutputDirectory == "" {
			return errors.New("output directory is required when report generation is enabled")
		}
		if len(c.OutputFormats) == 0 {
			return errors.New("at least one output format is required when report generation is enabled")
		}
	}

	allowedFormats := map[string]struct{}{
		"markdown": {},
		"md":       {},
		"text":     {},
		"txt":      {},
		"json":     {},
	}
	for _, format := range c.OutputFormats {
		if _, ok := allowedFormats[format]; !ok {
			return fmt.Errorf("unsupported output format %q", format)
		}
	}

	if err := c.DailyReport.Validate(); err != nil {
		return fmt.Errorf("invalid daily report config: %w", err)
	}
	if err := c.WeeklyReport.Validate(); err != nil {
		return fmt.Errorf("invalid weekly report config: %w", err)
	}

	return nil
}

// ShouldGenerateDailyReport 判断当前是否满足自动生成日报的条件。
//
// 当日报未启用、处于手动模式、未到生成时间、不是工作日，
// 或当天已经生成过日报时返回 false。
func (c ReportConfig) ShouldGenerateDailyReport(
	now time.Time,
	lastGeneratedAt time.Time,
	schedule WorkSchedule,
) bool {
	config := c.DailyReport
	if !config.Enabled || config.GenerateMode != ReportGenerateAuto {
		return false
	}

	localNow := schedule.LocalTime(now)
	if schedule.Enabled && !schedule.IsWorkday(localNow) {
		return false
	}

	generateAt, err := util.AtDate(localNow, config.GenerateTime)
	if err != nil || localNow.Before(generateAt) {
		return false
	}

	if !lastGeneratedAt.IsZero() {
		localLast := schedule.LocalTime(lastGeneratedAt)
		if util.SameDate(localNow, localLast) {
			return false
		}
	}

	return true
}

// ShouldGenerateWeeklyReport 判断当前是否满足自动生成周报的条件。
//
// 当周报未启用、处于手动模式、当前星期不匹配、未到生成时间，
// 或本统计周已经生成过周报时返回 false。
func (c ReportConfig) ShouldGenerateWeeklyReport(
	now time.Time,
	lastGeneratedAt time.Time,
	schedule WorkSchedule,
) bool {
	config := c.WeeklyReport
	if !config.Enabled || config.GenerateMode != ReportGenerateAuto {
		return false
	}

	localNow := schedule.LocalTime(now)
	if localNow.Weekday() != config.GenerateWeekday {
		return false
	}

	generateAt, err := util.AtDate(localNow, config.GenerateTime)
	if err != nil || localNow.Before(generateAt) {
		return false
	}

	weekStart, weekEnd := util.WeekRange(localNow, config.WeekStart)
	if !lastGeneratedAt.IsZero() {
		localLast := schedule.LocalTime(lastGeneratedAt)
		if !localLast.Before(weekStart) && localLast.Before(weekEnd) {
			return false
		}
	}

	return true
}

// DailyReportConfig 表示日报生成配置。
type DailyReportConfig struct {
	// Enabled 表示是否启用日报功能。
	Enabled bool `json:"enabled"`

	// GenerateMode 表示自动生成还是手动生成。
	GenerateMode ReportGenerateMode `json:"generateMode"`

	// GenerateTime 表示日报自动生成时间，使用 HH:mm 格式。
	GenerateTime string `json:"generateTime"`

	// GenerateEmptyReport 表示当天没有文件变化时是否仍然生成空日报。
	GenerateEmptyReport bool `json:"generateEmptyReport"`

	// IncludeFileChanges 表示报告中是否列出发生变化的文件。
	IncludeFileChanges bool `json:"includeFileChanges"`

	// IncludeGitCommits 表示报告中是否包含 Git 提交记录。
	IncludeGitCommits bool `json:"includeGitCommits"`

	// IncludeBranchChanges 表示报告中是否包含分支切换记录。
	IncludeBranchChanges bool `json:"includeBranchChanges"`
}

// Normalized 返回清理生成时间空白后的日报配置副本。
func (c DailyReportConfig) Normalized() DailyReportConfig {
	c.GenerateTime = strings.TrimSpace(c.GenerateTime)
	return c
}

// Validate 校验日报的生成模式和自动生成时间是否合法。
func (c DailyReportConfig) Validate() error {
	c = c.Normalized()
	if !c.Enabled {
		return nil
	}

	switch c.GenerateMode {
	case ReportGenerateAuto:
		if _, _, err := util.ParseHHMM(c.GenerateTime); err != nil {
			return fmt.Errorf("invalid generate time: %w", err)
		}
	case ReportGenerateManual:
	default:
		return fmt.Errorf("invalid generate mode %q", c.GenerateMode)
	}

	return nil
}

// WeeklyReportConfig 表示周报生成配置。
type WeeklyReportConfig struct {
	// Enabled 表示是否启用周报功能。
	Enabled bool `json:"enabled"`

	// GenerateMode 表示自动生成还是手动生成。
	GenerateMode ReportGenerateMode `json:"generateMode"`

	// GenerateWeekday 表示每周哪一天自动生成周报。
	GenerateWeekday time.Weekday `json:"generateWeekday"`

	// GenerateTime 表示周报自动生成时间，使用 HH:mm 格式。
	GenerateTime string `json:"generateTime"`

	// WeekStart 表示一周从星期几开始统计。
	WeekStart time.Weekday `json:"weekStart"`

	// IncludeDailyReports 表示是否以每日日报作为周报生成依据。
	IncludeDailyReports bool `json:"includeDailyReports"`

	// IncludeUnreportedChanges 表示是否补充尚未进入日报的工作变化。
	IncludeUnreportedChanges bool `json:"includeUnreportedChanges"`

	// GenerateEmptyReport 表示本周没有工作记录时是否生成空周报。
	GenerateEmptyReport bool `json:"generateEmptyReport"`
}

// Normalized 返回清理生成时间空白后的周报配置副本。
func (c WeeklyReportConfig) Normalized() WeeklyReportConfig {
	c.GenerateTime = strings.TrimSpace(c.GenerateTime)
	return c
}

// Validate 校验周报的生成模式、星期和自动生成时间是否合法。
func (c WeeklyReportConfig) Validate() error {
	c = c.Normalized()
	if !c.Enabled {
		return nil
	}

	if c.GenerateWeekday < time.Sunday || c.GenerateWeekday > time.Saturday {
		return fmt.Errorf("invalid generate weekday %d", c.GenerateWeekday)
	}
	if c.WeekStart < time.Sunday || c.WeekStart > time.Saturday {
		return fmt.Errorf("invalid week start %d", c.WeekStart)
	}

	switch c.GenerateMode {
	case ReportGenerateAuto:
		if _, _, err := util.ParseHHMM(c.GenerateTime); err != nil {
			return fmt.Errorf("invalid generate time: %w", err)
		}
	case ReportGenerateManual:
	default:
		return fmt.Errorf("invalid generate mode %q", c.GenerateMode)
	}

	return nil
}
