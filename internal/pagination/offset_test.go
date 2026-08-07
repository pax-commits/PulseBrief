package pagination

import "testing"

func TestNormalizeUsesDefaults(t *testing.T) {
	params, err := Normalize(0, 0, DefaultConfig())
	if err != nil {
		t.Fatalf("Normalize 返回错误: %v", err)
	}

	if params.Page != 1 {
		t.Fatalf("期望 Page=1，实际为 %d", params.Page)
	}

	if params.PageSize != 10 {
		t.Fatalf("期望 PageSize=20，实际为 %d", params.PageSize)
	}

	if params.Offset != 0 {
		t.Fatalf("期望 Offset=0，实际为 %d", params.Offset)
	}
}

func TestNormalizeCalculatesOffset(t *testing.T) {
	params, err := Normalize(3, 15, DefaultConfig())
	if err != nil {
		t.Fatalf("Normalize 返回错误: %v", err)
	}

	if params.Limit != 15 {
		t.Fatalf("期望 Limit=15，实际为 %d", params.Limit)
	}

	if params.Offset != 30 {
		t.Fatalf("期望 Offset=30，实际为 %d", params.Offset)
	}
}

func TestNormalizeClampsPageSize(t *testing.T) {
	params, err := Normalize(1, 1000, DefaultConfig())
	if err != nil {
		t.Fatalf("Normalize 返回错误: %v", err)
	}

	if params.PageSize != 100 {
		t.Fatalf("期望 PageSize=100，实际为 %d", params.PageSize)
	}
}

func TestNewResult(t *testing.T) {
	params := Params{
		Page:     2,
		PageSize: 20,
		Limit:    20,
		Offset:   20,
	}

	result := NewResult([]string{"a", "b"}, 45, params)

	if result.Meta.TotalPages != 3 {
		t.Fatalf("期望 TotalPages=3，实际为 %d", result.Meta.TotalPages)
	}

	if !result.Meta.HasPrevious {
		t.Fatal("期望 HasPrevious=true")
	}

	if !result.Meta.HasNext {
		t.Fatal("期望 HasNext=true")
	}
}
