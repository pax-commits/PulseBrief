package db

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	// 使用下划线导入，是为了执行 SQLite 驱动的 init 方法，
	// 将名为 "sqlite" 的数据库驱动注册到 database/sql。
	_ "modernc.org/sqlite"
)

// Config 表示 SQLite 数据库连接配置。
type Config struct {
	// Path 是数据库文件保存路径。
	//
	// 示例：
	// D:\Users\xxx\AppData\Roaming\PulseBrief\pulsebrief.db
	Path string

	// BusyTimeout 表示数据库被占用时，等待锁释放的最长时间。
	//
	// 如果没有设置，默认等待 5 秒。
	BusyTimeout time.Duration

	// MaxOpenConns 表示数据库连接池最多允许打开多少个连接。
	//
	// SQLite 同一时间只允许一个写事务。
	// 对于当前桌面应用，第一版推荐设置为 1，减少 database is locked。
	MaxOpenConns int
}

func InitDb(ctx context.Context, config Config) (*sql.DB, error) {
	return Open(ctx, config)
}

// Open 打开 SQLite 数据库。
//
// 该方法会完成：
//  1. 校验数据库路径。
//  2. 自动创建数据库所在目录。
//  3. 构造 SQLite DSN。
//  4. 创建数据库连接池。
//  5. 设置连接池大小。
//  6. 通过 PingContext 验证数据库是否可用。
//
// 调用者需要在应用退出时执行 db.Close()。
func Open(ctx context.Context, config Config) (*sql.DB, error) {
	if strings.TrimSpace(config.Path) == "" {
		return nil, errors.New("SQLite 数据库路径不能为空")
	}

	if config.BusyTimeout <= 0 {
		config.BusyTimeout = 5 * time.Second
	}

	if config.MaxOpenConns <= 0 {
		config.MaxOpenConns = 1
	}

	// 转换为绝对路径，避免程序启动目录变化后找不到数据库。
	absolutePath, err := filepath.Abs(config.Path)
	if err != nil {
		return nil, fmt.Errorf("获取数据库绝对路径失败: %w", err)
	}

	// SQLite 可以创建数据库文件，但不会自动创建父目录。
	if err := os.MkdirAll(filepath.Dir(absolutePath), 0o700); err != nil {
		return nil, fmt.Errorf("创建数据库目录失败: %w", err)
	}

	dsn := buildDSN(
		absolutePath,
		config.BusyTimeout,
	)

	// sql.Open 创建的是数据库连接池。
	// 它通常不会立即验证数据库是否真正可用。
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("打开 SQLite 数据库失败: %w", err)
	}

	// 后续初始化失败时，关闭已经创建的连接池。
	opened := false

	defer func() {
		if !opened {
			_ = db.Close()
		}
	}()

	// MVP 阶段使用单连接，能够降低 SQLite 写锁冲突。
	db.SetMaxOpenConns(config.MaxOpenConns)
	db.SetMaxIdleConns(config.MaxOpenConns)

	// 0 表示连接不会因为存活时间过长而被自动关闭。
	db.SetConnMaxLifetime(0)

	// sql.Open 不一定立即建立物理连接，
	// 所以需要通过 PingContext 真正验证数据库。
	pingContext, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := db.PingContext(pingContext); err != nil {
		return nil, fmt.Errorf("连接 SQLite 数据库失败: %w", err)
	}

	opened = true

	return db, nil
}

// buildDSN 根据数据库文件路径构造 SQLite DSN。
//
// 生成结果类似：
//
//	file:///D:/go_project/PulseBrief/data/pulsebrief.db
//	    ?_busy_timeout=5000
//	    &_foreign_keys=on
//	    &_journal_mode=WAL
//	    &_time_format=sqlite
func buildDSN(
	databasePath string,
	busyTimeout time.Duration,
) string {
	// Windows 默认使用反斜杠，SQLite URI 推荐使用正斜杠。
	path := filepath.ToSlash(databasePath)

	// Windows 绝对路径需要转换为：
	//
	//	file:///D:/directory/database.db
	if runtime.GOOS == "windows" &&
		!strings.HasPrefix(path, "/") {
		path = "/" + path
	}

	databaseURL := url.URL{
		Scheme: "file",
		Path:   path,
	}

	query := databaseURL.Query()

	// 数据库发生锁竞争时，最多等待指定毫秒数。
	query.Set(
		"_busy_timeout",
		strconv.FormatInt(busyTimeout.Milliseconds(), 10),
	)

	// SQLite 默认不保证外键约束一定启用，
	// 因此应用应显式开启。
	query.Set("_foreign_keys", "on")

	// WAL 模式可以改善读写并发体验。
	query.Set("_journal_mode", "WAL")

	// 使用 SQLite 风格保存 time.Time。
	query.Set("_time_format", "sqlite")

	databaseURL.RawQuery = query.Encode()

	return databaseURL.String()
}
