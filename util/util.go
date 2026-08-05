package util

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

var invalidFileNameChars = regexp.MustCompile(`[<>:"/\\|?*\x00-\x1F]`)

var textExtensions = map[string]struct{}{
	".txt": {}, ".md": {}, ".go": {}, ".java": {}, ".kt": {},
	".py": {}, ".js": {}, ".jsx": {}, ".ts": {}, ".tsx": {},
	".vue": {}, ".html": {}, ".htm": {}, ".css": {}, ".scss": {},
	".less": {}, ".json": {}, ".yaml": {}, ".yml": {}, ".xml": {},
	".sql": {}, ".sh": {}, ".bat": {}, ".cmd": {}, ".ps1": {},
	".ini": {}, ".conf": {}, ".toml": {}, ".env": {}, ".properties": {},
	".c": {}, ".h": {}, ".cc": {}, ".cpp": {}, ".hpp": {}, ".rs": {},
	".proto": {}, ".graphql": {}, ".dockerfile": {}, ".gitignore": {},
}

// -------------------- 路径与文件 --------------------

// NormalizePath 清理传入路径并转换为绝对路径。
// 它用于在后续文件操作前统一路径格式，避免相对路径和冗余分隔符造成歧义。
func NormalizePath(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", errors.New("path is empty")
	}

	abs, err := filepath.Abs(filepath.Clean(path))
	if err != nil {
		return "", fmt.Errorf("normalize path: %w", err)
	}
	return abs, nil
}

// RelativePath 计算 target 相对于 root 的相对路径。
// 返回值统一使用正斜杠，便于跨平台保存、比较和展示路径。
func RelativePath(root, target string) (string, error) {
	rootAbs, err := NormalizePath(root)
	if err != nil {
		return "", err
	}
	targetAbs, err := NormalizePath(target)
	if err != nil {
		return "", err
	}

	rel, err := filepath.Rel(rootAbs, targetAbs)
	if err != nil {
		return "", fmt.Errorf("calculate relative path: %w", err)
	}
	return filepath.ToSlash(rel), nil
}

// IsSubPath 判断 target 是否位于 root 目录内，或是否与 root 本身相同。
// 它常用于限制文件访问范围，避免操作到工作空间之外的路径。
func IsSubPath(root, target string) bool {
	rel, err := RelativePath(root, target)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, "../"))
}

// EnsureDir 确保指定目录存在；目录不存在时会递归创建。
// 当 perm 为 0 时使用默认权限 0755。
func EnsureDir(path string, perm os.FileMode) error {
	if strings.TrimSpace(path) == "" {
		return errors.New("directory path is empty")
	}
	if perm == 0 {
		perm = 0o755
	}
	if err := os.MkdirAll(path, perm); err != nil {
		return fmt.Errorf("create directory %q: %w", path, err)
	}
	return nil
}

// FileExists 判断指定路径是否存在且是普通文件。
// 路径不存在、无法访问或指向目录时都会返回 false。
func FileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

// DirExists 判断指定路径是否存在且是目录。
// 路径不存在、无法访问或指向普通文件时都会返回 false。
func DirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// ExtensionLower 获取文件的小写扩展名。
// 对 Dockerfile、Makefile、go.mod 和 go.sum 等无普通扩展名的特殊文件返回约定名称。
func ExtensionLower(path string) string {
	name := strings.ToLower(filepath.Base(path))
	if name == "dockerfile" || name == "makefile" || name == "go.mod" || name == "go.sum" {
		return "." + name
	}
	return strings.ToLower(filepath.Ext(path))
}

// IsSupportedTextFile 根据文件扩展名判断该文件是否属于已配置的文本文件类型。
// 该判断只检查文件名，不读取文件内容。
func IsSupportedTextFile(path string) bool {
	_, ok := textExtensions[ExtensionLower(path)]
	return ok
}

// IsProbablyTextFile 读取文件开头的一小段内容，粗略判断文件是否为 UTF-8 文本。
// 空文件视为文本；包含 NUL 字节或 UTF-8 编码无效时视为非文本文件。
func IsProbablyTextFile(path string) (bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return false, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	buffer := make([]byte, 8*1024)
	n, err := file.Read(buffer)
	if err != nil && !errors.Is(err, io.EOF) {
		return false, fmt.Errorf("read file sample: %w", err)
	}
	buffer = buffer[:n]

	if len(buffer) == 0 {
		return true, nil
	}
	if strings.IndexByte(string(buffer), 0) >= 0 {
		return false, nil
	}
	return utf8.Valid(buffer), nil
}

// ShouldExclude 判断路径是否命中任意排除规则。
// 支持目录名匹配、通配符匹配，以及以 /** 结尾的目录前缀匹配。
func ShouldExclude(path string, patterns []string) bool {
	normalized := filepath.ToSlash(filepath.Clean(path))
	base := filepath.Base(path)
	segments := strings.Split(normalized, "/")

	for _, rawPattern := range patterns {
		pattern := strings.TrimSpace(filepath.ToSlash(rawPattern))
		if pattern == "" {
			continue
		}

		trimmed := strings.Trim(pattern, "/")
		if !strings.ContainsAny(trimmed, "*?[") {
			for _, segment := range segments {
				if strings.EqualFold(segment, trimmed) {
					return true
				}
			}
		}

		if strings.HasSuffix(pattern, "/**") {
			prefix := strings.TrimSuffix(pattern, "/**")
			if normalized == prefix || strings.HasPrefix(normalized, prefix+"/") {
				return true
			}
		}

		if matched, _ := filepath.Match(filepath.FromSlash(pattern), base); matched {
			return true
		}
		if matched, _ := filepath.Match(filepath.FromSlash(pattern), filepath.FromSlash(normalized)); matched {
			return true
		}
	}

	return false
}

// ReadFileLimited 读取文件内容，并可限制最多读取的字节数。
// 当文件大小超过 maxBytes 时返回错误；maxBytes 小于等于 0 时不限制大小。
func ReadFileLimited(path string, maxBytes int64) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	if maxBytes <= 0 {
		data, err := io.ReadAll(file)
		if err != nil {
			return nil, fmt.Errorf("read file: %w", err)
		}
		return data, nil
	}

	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return nil, fmt.Errorf("file exceeds maximum size of %d bytes", maxBytes)
	}
	return data, nil
}

// ReadTextFileLimited 在大小限制内读取 UTF-8 文本文件。
// 它会移除 UTF-8 BOM，并拒绝返回编码无效的文本内容。
func ReadTextFileLimited(path string, maxBytes int64) (string, error) {
	data, err := ReadFileLimited(path, maxBytes)
	if err != nil {
		return "", err
	}
	data = StripUTF8BOM(data)
	if !utf8.Valid(data) {
		return "", errors.New("file is not valid UTF-8 text")
	}
	return string(data), nil
}

// ReadLastLines 读取文本文件最后指定数量的行。
// 它使用环形缓冲区保存尾部内容，避免将全部行同时保存在内存中。
func ReadLastLines(path string, lineCount int) ([]string, error) {
	if lineCount <= 0 {
		return []string{}, nil
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	lines := make([]string, lineCount)
	count := 0
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	for scanner.Scan() {
		lines[count%lineCount] = scanner.Text()
		count++
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan file: %w", err)
	}

	if count < lineCount {
		result := make([]string, count)
		copy(result, lines[:count])
		return result, nil
	}

	result := make([]string, lineCount)
	start := count % lineCount
	for i := 0; i < lineCount; i++ {
		result[i] = lines[(start+i)%lineCount]
	}
	return result, nil
}

// AtomicWriteFile 通过“写临时文件再重命名”的方式原子地替换目标文件。
// 这样可以降低程序中断时留下半写入文件的风险，并兼容 Windows 的替换行为。
func AtomicWriteFile(path string, data []byte, perm os.FileMode) error {
	if perm == 0 {
		perm = 0o644
	}

	dir := filepath.Dir(path)
	if err := EnsureDir(dir, 0o755); err != nil {
		return err
	}

	temp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return fmt.Errorf("create temporary file: %w", err)
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)

	if err := temp.Chmod(perm); err != nil {
		temp.Close()
		return fmt.Errorf("set temporary file permissions: %w", err)
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return fmt.Errorf("write temporary file: %w", err)
	}
	if err := temp.Sync(); err != nil {
		temp.Close()
		return fmt.Errorf("sync temporary file: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close temporary file: %w", err)
	}

	if err := os.Rename(tempPath, path); err == nil {
		return nil
	}

	// Windows 上目标文件存在时 Rename 可能失败，因此执行一次安全回退。
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove old target file: %w", err)
	}
	if err := os.Rename(tempPath, path); err != nil {
		return fmt.Errorf("replace target file: %w", err)
	}
	return nil
}

// CopyFile 将源文件内容和文件权限复制到目标路径。
// 目标目录不存在时会自动创建，源路径为目录时返回错误。
func CopyFile(src, dst string) error {
	input, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open source file: %w", err)
	}
	defer input.Close()

	info, err := input.Stat()
	if err != nil {
		return fmt.Errorf("stat source file: %w", err)
	}
	if info.IsDir() {
		return errors.New("source is a directory")
	}

	if err := EnsureDir(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	output, err := os.OpenFile(dst, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return fmt.Errorf("open destination file: %w", err)
	}

	closed := false
	defer func() {
		if !closed {
			_ = output.Close()
		}
	}()

	if _, err := io.Copy(output, input); err != nil {
		return fmt.Errorf("copy file: %w", err)
	}
	if err := output.Sync(); err != nil {
		return fmt.Errorf("sync destination file: %w", err)
	}
	if err := output.Close(); err != nil {
		return fmt.Errorf("close destination file: %w", err)
	}
	closed = true
	return nil
}

// SanitizeFileName 将文件名中的非法字符替换为下划线，并清理首尾空白和尾部点号。
// 清理后为空时返回默认名称 unnamed。
func SanitizeFileName(name string) string {
	name = strings.TrimSpace(name)
	name = invalidFileNameChars.ReplaceAllString(name, "_")
	name = strings.TrimRight(name, ". ")
	if name == "" {
		return "unnamed"
	}
	return name
}

// HumanFileSize 将字节数转换为便于阅读的 IEC 文件大小字符串。
// 例如 1024 会格式化为 1.0 KiB。
func HumanFileSize(size int64) string {
	const unit = int64(1024)
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}

	div, exp := unit, 0
	for n := size / unit; n >= unit && exp < 5; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(size)/float64(div), "KMGTPE"[exp])
}

// -------------------- 哈希与标识 --------------------

// SHA256Bytes 计算字节切片的 SHA-256 哈希，并返回十六进制字符串。
func SHA256Bytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// SHA256String 计算字符串内容的 SHA-256 哈希，并返回十六进制字符串。
func SHA256String(value string) string {
	return SHA256Bytes([]byte(value))
}

// SHA256File 流式读取文件并计算其 SHA-256 哈希。
// 适合用于判断文件内容是否变化或校验文件完整性。
func SHA256File(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("hash file: %w", err)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// RandomID 使用加密安全随机数生成带指定前缀的十六进制标识。
// byteLength 小于等于 0 时默认使用 16 个随机字节。
func RandomID(prefix string, byteLength int) (string, error) {
	if byteLength <= 0 {
		byteLength = 16
	}

	buffer := make([]byte, byteLength)
	if _, err := rand.Read(buffer); err != nil {
		return "", fmt.Errorf("generate random id: %w", err)
	}
	return prefix + hex.EncodeToString(buffer), nil
}

// -------------------- 文本处理 --------------------

// StripUTF8BOM 检查并移除字节切片开头的 UTF-8 BOM。
// 不包含 BOM 时直接返回原数据。
func StripUTF8BOM(data []byte) []byte {
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		return data[3:]
	}
	return data
}

// NormalizeLineEndings 将 Windows 和旧式 Mac 换行符统一转换为 \n。
// 它用于在跨平台文本比较和生成摘要前统一文本格式。
func NormalizeLineEndings(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.ReplaceAll(text, "\r", "\n")
}

// TextNormalizeOptions 定义文本规范化时可启用的处理选项。
type TextNormalizeOptions struct {
	TrimTrailingSpaces bool
	TrimOuterSpaces    bool
	CollapseBlankLines bool
}

// NormalizeText 按指定选项规范化文本内容。
// 可清理行尾空白、首尾空白，并将连续空行压缩为一个空行。
func NormalizeText(text string, options TextNormalizeOptions) string {
	text = NormalizeLineEndings(text)
	lines := strings.Split(text, "\n")

	if options.TrimTrailingSpaces {
		for i := range lines {
			lines[i] = strings.TrimRight(lines[i], " \t")
		}
	}

	if options.CollapseBlankLines {
		result := make([]string, 0, len(lines))
		blank := false
		for _, line := range lines {
			isBlank := strings.TrimSpace(line) == ""
			if isBlank && blank {
				continue
			}
			result = append(result, line)
			blank = isBlank
		}
		lines = result
	}

	text = strings.Join(lines, "\n")
	if options.TrimOuterSpaces {
		text = strings.TrimSpace(text)
	}
	return text
}

// TruncateUTF8 按 Unicode 字符数量截断字符串，并在需要时追加后缀。
// 它不会在多字节 UTF-8 字符中间截断数据。
func TruncateUTF8(text string, maxRunes int, suffix string) string {
	if maxRunes <= 0 {
		return ""
	}
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}

	suffixRunes := []rune(suffix)
	if len(suffixRunes) >= maxRunes {
		return string(suffixRunes[:maxRunes])
	}
	return string(runes[:maxRunes-len(suffixRunes)]) + suffix
}

// MaskSecret 隐藏敏感字符串的中间部分，只保留指定数量的开头和结尾字符。
// 当可见字符数量覆盖整个字符串时，会将全部字符替换为星号。
func MaskSecret(value string, visibleStart, visibleEnd int) string {
	if value == "" {
		return ""
	}
	if visibleStart < 0 {
		visibleStart = 0
	}
	if visibleEnd < 0 {
		visibleEnd = 0
	}

	runes := []rune(value)
	if visibleStart+visibleEnd >= len(runes) {
		return strings.Repeat("*", len(runes))
	}
	return string(runes[:visibleStart]) +
		strings.Repeat("*", len(runes)-visibleStart-visibleEnd) +
		string(runes[len(runes)-visibleEnd:])
}

// -------------------- JSON --------------------

// ToJSON 将任意值序列化为紧凑的 JSON 字节数据。
func ToJSON(value any) ([]byte, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("marshal json: %w", err)
	}
	return data, nil
}

// ToPrettyJSON 将任意值序列化为带缩进、便于阅读的 JSON 字节数据。
func ToPrettyJSON(value any) ([]byte, error) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal pretty json: %w", err)
	}
	return data, nil
}

// FromJSON 将 JSON 字节数据反序列化为指定的泛型类型 T。
func FromJSON[T any](data []byte) (T, error) {
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return value, fmt.Errorf("unmarshal json: %w", err)
	}
	return value, nil
}

// LoadJSONFile 从指定文件读取 JSON，并反序列化为指定的泛型类型 T。
func LoadJSONFile[T any](path string) (T, error) {
	var zero T
	data, err := os.ReadFile(path)
	if err != nil {
		return zero, fmt.Errorf("read json file: %w", err)
	}
	return FromJSON[T](data)
}

// SaveJSONFile 将任意值格式化为易读 JSON，并通过原子写入方式保存到文件。
// 保存结果末尾会附加一个换行符。
func SaveJSONFile(path string, value any) error {
	data, err := ToPrettyJSON(value)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return AtomicWriteFile(path, data, 0o644)
}

// -------------------- 时间 --------------------

// ParseHHMM 解析 HH:mm 格式的时间字符串，并返回小时和分钟。
// 格式不正确时返回包含原始输入的错误。
func ParseHHMM(value string) (hour, minute int, err error) {
	parsed, err := time.Parse("15:04", strings.TrimSpace(value))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid time %q, expected HH:mm: %w", value, err)
	}
	return parsed.Hour(), parsed.Minute(), nil
}

// AtDate 将指定日期与 HH:mm 时间组合成同一时区中的完整时间点。
func AtDate(date time.Time, hhmm string) (time.Time, error) {
	hour, minute, err := ParseHHMM(hhmm)
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(date.Year(), date.Month(), date.Day(), hour, minute, 0, 0, date.Location()), nil
}

// DayRange 返回指定日期当天的开始时间和下一天开始时间。
// 返回区间采用左闭右开形式 [start, endExclusive)。
func DayRange(date time.Time) (start, endExclusive time.Time) {
	start = time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, date.Location())
	return start, start.AddDate(0, 0, 1)
}

// WeekRange 根据指定的一周起始日，计算 date 所在周的开始和结束时间。
// 返回区间采用左闭右开形式 [start, endExclusive)。
func WeekRange(date time.Time, weekStart time.Weekday) (start, endExclusive time.Time) {
	dayStart, _ := DayRange(date)
	offset := (int(dayStart.Weekday()) - int(weekStart) + 7) % 7
	start = dayStart.AddDate(0, 0, -offset)
	return start, start.AddDate(0, 0, 7)
}

// IsWithinClockRange 判断当前时间是否位于指定的每日时间范围内。
// 支持普通时间段、跨午夜时间段；开始时间与结束时间相同时视为全天。
func IsWithinClockRange(now time.Time, startHHMM, endHHMM string) (bool, error) {
	start, err := AtDate(now, startHHMM)
	if err != nil {
		return false, err
	}
	end, err := AtDate(now, endHHMM)
	if err != nil {
		return false, err
	}

	if end.Equal(start) {
		return true, nil // 相同时间视为全天。
	}
	if end.After(start) {
		return !now.Before(start) && now.Before(end), nil
	}

	// 跨午夜，例如 22:00 - 06:00。
	return !now.Before(start) || now.Before(end), nil
}

// -------------------- 重试、并发与防抖 --------------------

// Retry 在操作失败时按指数退避策略重复执行 fn。
// 它支持最大重试次数、初始延迟、最大延迟，并会及时响应 context 取消。
func Retry(
	ctx context.Context,
	attempts int,
	initialDelay time.Duration,
	maxDelay time.Duration,
	fn func() error,
) error {
	if fn == nil {
		return errors.New("retry function is nil")
	}
	if attempts <= 0 {
		attempts = 1
	}
	if initialDelay <= 0 {
		initialDelay = 100 * time.Millisecond
	}
	if maxDelay < initialDelay {
		maxDelay = initialDelay
	}

	delay := initialDelay
	var lastErr error

	for attempt := 1; attempt <= attempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		if err := fn(); err == nil {
			return nil
		} else {
			lastErr = err
		}

		if attempt == attempts {
			break
		}

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				<-timer.C
			}
			return ctx.Err()
		case <-timer.C:
		}

		if delay < maxDelay {
			delay *= 2
			if delay > maxDelay {
				delay = maxDelay
			}
		}
	}

	return fmt.Errorf("operation failed after %d attempts: %w", attempts, lastErr)
}

// debounceEntry 保存单个防抖任务的计时器及其版本号。
type debounceEntry struct {
	timer   *time.Timer
	version uint64
}

// Debouncer 按业务 key 管理延迟执行任务，用于合并短时间内的重复触发。
type Debouncer struct {
	mu      sync.Mutex
	delay   time.Duration
	version uint64
	entries map[string]debounceEntry
	closed  bool
}

// NewDebouncer 创建一个按 key 管理的防抖器。
// 同一 key 在延迟时间内被重复触发时，只会执行最后一次注册的任务。
func NewDebouncer(delay time.Duration) *Debouncer {
	if delay <= 0 {
		delay = 500 * time.Millisecond
	}
	return &Debouncer{
		delay:   delay,
		entries: make(map[string]debounceEntry),
	}
}

// Trigger 触发指定 key 的防抖任务。
// 重复触发同一 key 会重置计时器，最终的 fn 会在独立计时器协程中执行。
func (d *Debouncer) Trigger(key string, fn func()) {
	if fn == nil {
		return
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed {
		return
	}

	if current, ok := d.entries[key]; ok {
		current.timer.Stop()
	}

	d.version++
	version := d.version
	timer := time.AfterFunc(d.delay, func() {
		d.mu.Lock()
		current, ok := d.entries[key]
		if !ok || current.version != version || d.closed {
			d.mu.Unlock()
			return
		}
		delete(d.entries, key)
		d.mu.Unlock()

		fn()
	})

	d.entries[key] = debounceEntry{
		timer:   timer,
		version: version,
	}
}

// Cancel 取消指定 key 尚未执行的防抖任务。
// key 不存在或任务已经执行时不会产生影响。
func (d *Debouncer) Cancel(key string) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if current, ok := d.entries[key]; ok {
		current.timer.Stop()
		delete(d.entries, key)
	}
}

// Close 关闭防抖器并停止所有尚未执行的计时器。
// 关闭后继续调用 Trigger 将不会再注册任务。
func (d *Debouncer) Close() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.closed {
		return
	}
	d.closed = true
	for key, entry := range d.entries {
		entry.timer.Stop()
		delete(d.entries, key)
	}
}

// RecoverAsError 捕获当前 goroutine 中发生的 panic，并将其转换为 error。
// 通常通过 defer 调用，target 必须指向调用方的错误返回值。
func RecoverAsError(target *error) {
	if recovered := recover(); recovered != nil {
		*target = fmt.Errorf("panic recovered: %v", recovered)
	}
}

// -------------------- Slice 与通用辅助 --------------------

// Ptr 返回给定值的指针。
// 它常用于构造需要可选指针字段的配置或请求对象。
func Ptr[T any](value T) *T {
	return &value
}

// Contains 判断切片中是否包含指定元素。
// 元素类型必须可比较。
func Contains[T comparable](items []T, target T) bool {
	for _, item := range items {
		if item == target {
			return true
		}
	}
	return false
}

// Unique 按首次出现的顺序移除切片中的重复元素。
func Unique[T comparable](items []T) []T {
	result := make([]T, 0, len(items))
	seen := make(map[T]struct{}, len(items))
	for _, item := range items {
		if _, ok := seen[item]; ok {
			continue
		}
		seen[item] = struct{}{}
		result = append(result, item)
	}
	return result
}

// UniqueSortedStrings 对字符串切片去重后按字典序升序排列。
func UniqueSortedStrings(items []string) []string {
	result := Unique(items)
	sort.Strings(result)
	return result
}

// Chunk 按指定大小将切片拆分成多个连续子切片。
// size 小于等于 0 或输入为空时返回空结果。
func Chunk[T any](items []T, size int) [][]T {
	if size <= 0 || len(items) == 0 {
		return [][]T{}
	}

	result := make([][]T, 0, (len(items)+size-1)/size)
	for start := 0; start < len(items); start += size {
		end := start + size
		if end > len(items) {
			end = len(items)
		}
		result = append(result, items[start:end])
	}
	return result
}

// ClampInt 将整数限制在指定的最小值和最大值之间。
// 当最小值大于最大值时会自动交换两个边界。
func ClampInt(value, minValue, maxValue int) int {
	if minValue > maxValue {
		minValue, maxValue = maxValue, minValue
	}
	if value < minValue {
		return minValue
	}
	if value > maxValue {
		return maxValue
	}
	return value
}

// CleanPath 清理路径两侧空白和多余的路径分隔符。
//
// 它只做格式清理，不会转换为绝对路径，也不会检查路径是否存在，
// 适合用于规范化需要持久化保存的用户配置路径。
func CleanPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	return filepath.Clean(path)
}

// NormalizeExtension 将文件扩展名转换为统一格式。
//
// 它会移除两侧空白、转换为小写，并确保结果以点开头。
// 例如 "GO"、".Go" 都会被转换成 ".go"。
func NormalizeExtension(extension string) string {
	extension = strings.ToLower(strings.TrimSpace(extension))
	if extension == "" {
		return ""
	}
	if !strings.HasPrefix(extension, ".") {
		extension = "." + extension
	}
	return extension
}

// UniqueNonEmptyStrings 对字符串切片进行规范化、去空值和去重。
//
// normalize 用于定义每个字符串的规范化规则，例如 strings.TrimSpace；
// 当 normalize 为 nil 时保留原始字符串。该方法保持元素首次出现的顺序。
func UniqueNonEmptyStrings(items []string, normalize func(string) string) []string {
	result := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))

	for _, item := range items {
		if normalize != nil {
			item = normalize(item)
		}
		if item == "" {
			continue
		}
		if _, exists := seen[item]; exists {
			continue
		}

		seen[item] = struct{}{}
		result = append(result, item)
	}

	return result
}

// SameDate 判断两个时间值表示的年月日是否相同。
//
// 调用前应先将两个时间转换到同一时区，否则同一时刻可能因为时区不同
// 而被判断为不同日期。
func SameDate(left, right time.Time) bool {
	return left.Year() == right.Year() &&
		left.Month() == right.Month() &&
		left.Day() == right.Day()
}

// GenerateUUID 生成一个 UUID v4。
//
// UUID v4 使用随机数生成，格式如下：
//
//	xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx
//
// 返回示例：
//
//	8d347860-7e1d-4fb3-865e-f96e58ca9218
//
// 当系统安全随机数生成失败时，会返回错误。
func GenerateUUID() (string, error) {
	// UUID 一共由 16 个字节，即 128 位组成。
	data := make([]byte, 16)

	// 使用 crypto/rand 生成密码学安全的随机数据。
	if _, err := rand.Read(data); err != nil {
		return "", fmt.Errorf("生成 UUID 随机数据失败: %w", err)
	}

	// 设置 UUID 的版本号为 4。
	//
	// UUID 的第 7 个字节高 4 位用于表示版本号。
	// 0100 表示 UUID v4。
	data[6] = (data[6] & 0x0f) | 0x40

	// 设置 UUID 的变体为 RFC 4122。
	//
	// 第 9 个字节高两位设置为 10。
	data[8] = (data[8] & 0x3f) | 0x80

	// 按照 UUID 标准格式输出：
	// 8位-4位-4位-4位-12位
	return fmt.Sprintf(
		"%x-%x-%x-%x-%x",
		data[0:4],
		data[4:6],
		data[6:8],
		data[8:10],
		data[10:16],
	), nil
}
