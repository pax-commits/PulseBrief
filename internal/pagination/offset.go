package pagination

import "errors"

const (
	DefaultPage     = 1
	DefaultPageSize = 10
	DefaultMaxSize  = 100
)

var ErrInvalidPageSize = errors.New("分页大小不能为负数")

// Config 定义分页规则。
type Config struct {
	DefaultPageSize int
	MaxPageSize     int
}

// DefaultConfig 返回默认分页配置。
func DefaultConfig() Config {
	return Config{
		DefaultPageSize: DefaultPageSize,
		MaxPageSize:     DefaultMaxSize,
	}
}

// Params 是标准化后的分页参数。
//
// Service 负责生成 Params，Repository 只负责使用 Limit 和 Offset。
type Params struct {
	Page     int
	PageSize int
	Limit    int
	Offset   int
}

// Meta 是分页元数据。
type Meta struct {
	Total       int64
	Page        int
	PageSize    int
	TotalPages  int
	HasPrevious bool
	HasNext     bool
}

// Result 是服务层内部使用的通用分页结果。
//
// 不建议直接作为 Wails 绑定方法的返回类型。
type Result[T any] struct {
	Items []T
	Meta  Meta
}

// Normalize 标准化分页参数。
func Normalize(page int, pageSize int, config Config) (Params, error) {
	if pageSize < 0 {
		return Params{}, ErrInvalidPageSize
	}

	if page <= 0 {
		page = DefaultPage
	}

	if config.DefaultPageSize <= 0 {
		config.DefaultPageSize = DefaultPageSize
	}

	if config.MaxPageSize <= 0 {
		config.MaxPageSize = DefaultMaxSize
	}

	if pageSize == 0 {
		pageSize = config.DefaultPageSize
	}

	if pageSize > config.MaxPageSize {
		pageSize = config.MaxPageSize
	}

	return Params{
		Page:     page,
		PageSize: pageSize,
		Limit:    pageSize,
		Offset:   (page - 1) * pageSize,
	}, nil
}

// NewResult 创建分页结果。
func NewResult[T any](items []T, total int64, params Params) Result[T] {
	if items == nil {
		items = make([]T, 0)
	}

	totalPages := 0
	if total > 0 {
		totalPages = int((total + int64(params.PageSize) - 1) / int64(params.PageSize))
	}

	return Result[T]{
		Items: items,
		Meta: Meta{
			Total:       total,
			Page:        params.Page,
			PageSize:    params.PageSize,
			TotalPages:  totalPages,
			HasPrevious: params.Page > 1,
			HasNext:     params.Page < totalPages,
		},
	}
}
