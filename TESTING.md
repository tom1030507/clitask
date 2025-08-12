# 測試指南 - CLITASK

本文檔提供完整的測試指南，包括單元測試、整合測試、測試覆蓋率分析等。

## 📋 目錄

1. [快速開始](#快速開始)
2. [測試架構](#測試架構)
3. [執行測試](#執行測試)
4. [測試覆蓋率](#測試覆蓋率)
5. [撰寫測試](#撰寫測試)
6. [測試最佳實踐](#測試最佳實踐)

## 快速開始

### Windows PowerShell

```powershell
# 執行所有測試
.\test.ps1 test

# 查看測試覆蓋率
.\test.ps1 coverage

# 互動式測試選單
.\test.ps1 menu

# 測試特定模組
.\test.ps1 todo
.\test.ps1 habit
.\test.ps1 storage
```

### 使用 Go 命令

```bash
# 執行所有測試
go test ./...

# 執行測試並顯示詳細輸出
go test -v ./...

# 顯示測試覆蓋率
go test -cover ./...

# 測試特定套件
go test -v ./internal/todo
go test -v ./internal/habit
go test -v ./internal/storage
```

### 使用 Makefile (需要 Make)

```bash
# 執行所有測試
make test

# 產生覆蓋率報告
make coverage

# 測試特定模組
make test-todo
make test-habit
make test-storage
```

## 測試架構

### 專案測試結構

```
clitask/
├── internal/
│   ├── todo/
│   │   ├── model_test.go      # Todo 模型測試
│   │   └── service_test.go    # Todo 服務層測試
│   ├── habit/
│   │   └── model_test.go      # Habit 模型測試
│   ├── storage/
│   │   └── json_test.go       # JSON 儲存測試
│   └── export/
│       └── export_test.go     # 匯出功能測試 (待實作)
├── test.ps1                   # Windows 測試腳本
├── Makefile                   # Make 測試指令
└── TESTING.md                 # 本文檔
```

### 目前測試覆蓋率

| 模組 | 覆蓋率 | 狀態 |
|------|--------|------|
| internal/todo | 78.2% | ✅ 良好 |
| internal/storage | 72.6% | ✅ 良好 |
| internal/habit | 30.5% | ⚠️ 需改進 |
| internal/export | 0% | ❌ 待實作 |
| internal/config | 0% | ❌ 待實作 |
| internal/ui | 0% | ❌ 待實作 |

## 執行測試

### 1. 單元測試

測試單一函數或方法的行為：

```go
// 範例：測試 Todo 的 Complete 方法
func TestTodoComplete(t *testing.T) {
    todo := NewTodo("Test todo")
    
    if todo.Done {
        t.Error("Todo should not be done initially")
    }
    
    todo.Complete()
    
    if !todo.Done {
        t.Error("Todo should be done after Complete()")
    }
}
```

### 2. 表格驅動測試

適合測試多種輸入場景：

```go
func TestServiceList(t *testing.T) {
    tests := []struct {
        name     string
        filters  ListFilters
        expected int
    }{
        {
            name:     "All todos",
            filters:  ListFilters{Status: "all"},
            expected: 3,
        },
        {
            name:     "Pending todos",
            filters:  ListFilters{Status: "pending"},
            expected: 2,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // 測試邏輯
        })
    }
}
```

### 3. Mock 測試

使用 Mock 隔離依賴：

```go
type MockStorage struct {
    todos []Todo
    err   error
}

func (m *MockStorage) LoadTodos() ([]Todo, error) {
    if m.err != nil {
        return nil, m.err
    }
    return m.todos, nil
}
```

## 測試覆蓋率

### 產生覆蓋率報告

```bash
# 產生覆蓋率檔案
go test -coverprofile=coverage.out ./internal/...

# 查看覆蓋率摘要
go tool cover -func=coverage.out

# 產生 HTML 報告
go tool cover -html=coverage.out -o coverage.html

# 在終端機顯示覆蓋率
go test -cover ./internal/todo
```

### 分析覆蓋率

覆蓋率等級：
- 🟢 **優秀**: > 80%
- 🟡 **良好**: 60-80%
- 🟠 **需改進**: 40-60%
- 🔴 **不足**: < 40%

### 提升覆蓋率的技巧

1. **識別未測試的程式碼**
   ```bash
   go tool cover -html=coverage.out
   ```
   紅色區塊表示未被測試覆蓋

2. **優先測試核心邏輯**
   - 業務邏輯層 (Service)
   - 資料處理 (Model)
   - 關鍵演算法

3. **測試邊界條件**
   - 空值處理
   - 錯誤情況
   - 極限值

## 撰寫測試

### 測試檔案命名規則

- 測試檔案以 `_test.go` 結尾
- 測試函數以 `Test` 開頭
- 基準測試以 `Benchmark` 開頭
- 範例函數以 `Example` 開頭

### 測試函數結構

```go
func TestFunctionName(t *testing.T) {
    // Arrange - 準備測試資料
    input := "test data"
    expected := "expected result"
    
    // Act - 執行測試動作
    result := FunctionToTest(input)
    
    // Assert - 驗證結果
    if result != expected {
        t.Errorf("Expected %s, got %s", expected, result)
    }
}
```

### 常用測試方法

```go
// 錯誤測試
t.Error("錯誤訊息")
t.Errorf("格式化錯誤: %v", err)

// 致命錯誤（停止測試）
t.Fatal("致命錯誤")
t.Fatalf("格式化致命錯誤: %v", err)

// 記錄訊息
t.Log("記錄訊息")
t.Logf("格式化記錄: %v", value)

// 跳過測試
t.Skip("跳過此測試")
```

## 測試最佳實踐

### 1. 遵循 AAA 模式

```go
func TestExample(t *testing.T) {
    // Arrange - 準備
    data := prepareTestData()
    
    // Act - 執行
    result := performAction(data)
    
    // Assert - 驗證
    assertResult(t, result)
}
```

### 2. 測試獨立性

每個測試應該：
- 獨立執行
- 不依賴其他測試
- 不影響其他測試
- 可以任意順序執行

### 3. 測試命名

使用描述性名稱：
```go
// ✅ 好的命名
func TestTodoComplete_ShouldSetDoneToTrue(t *testing.T)
func TestServiceAdd_WithEmptyText_ShouldReturnError(t *testing.T)

// ❌ 不好的命名
func TestTodo1(t *testing.T)
func TestError(t *testing.T)
```

### 4. 測試資料

使用測試專用資料：
```go
func setupTestData() []Todo {
    return []Todo{
        {ID: 1, Text: "Test todo 1", Done: false},
        {ID: 2, Text: "Test todo 2", Done: true},
    }
}
```

### 5. 清理資源

使用 defer 或 t.Cleanup()：
```go
func TestWithTempFile(t *testing.T) {
    tmpDir := t.TempDir() // 自動清理
    
    // 或手動清理
    file, _ := os.CreateTemp("", "test")
    defer os.Remove(file.Name())
}
```

## 執行特定測試

### 執行單一測試函數

```bash
# 執行特定測試函數
go test -v -run TestTodoComplete ./internal/todo

# 使用正則表達式
go test -v -run "TestService.*" ./internal/todo
```

### 執行子測試

```bash
# 執行特定子測試
go test -v -run TestServiceList/All_todos ./internal/todo
```

## 基準測試 (Benchmarks)

### 撰寫基準測試

```go
func BenchmarkTodoAdd(b *testing.B) {
    storage := &MockStorage{}
    service := NewService(storage)
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        service.Add("Test todo", nil, 3, nil)
    }
}
```

### 執行基準測試

```bash
# 執行所有基準測試
go test -bench=. ./...

# 執行特定基準測試
go test -bench=BenchmarkTodoAdd ./internal/todo

# 顯示記憶體分配
go test -bench=. -benchmem ./internal/todo
```

## 持續整合建議

### GitHub Actions 範例

```yaml
name: Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v2
    
    - name: Setup Go
      uses: actions/setup-go@v2
      with:
        go-version: 1.21
    
    - name: Run tests
      run: go test -v -cover ./...
    
    - name: Generate coverage
      run: |
        go test -coverprofile=coverage.out ./...
        go tool cover -html=coverage.out -o coverage.html
    
    - name: Upload coverage
      uses: actions/upload-artifact@v2
      with:
        name: coverage-report
        path: coverage.html
```

## 疑難排解

### 常見問題

1. **測試無法找到套件**
   ```bash
   go mod tidy
   ```

2. **測試執行緩慢**
   ```bash
   # 使用平行測試
   go test -parallel 4 ./...
   ```

3. **測試不穩定（Flaky Tests）**
   - 檢查時間相關邏輯
   - 確認沒有共享狀態
   - 使用固定的測試資料

4. **覆蓋率不準確**
   ```bash
   # 清除測試快取
   go clean -testcache
   ```

## 測試檢查清單

測試前確認：
- [ ] 所有測試都能通過
- [ ] 測試覆蓋率達標（建議 > 70%）
- [ ] 沒有被跳過的測試
- [ ] 測試執行時間合理
- [ ] Mock 資料合理
- [ ] 錯誤情況都有測試
- [ ] 邊界條件都有測試

## 相關資源

- [Go Testing 官方文檔](https://golang.org/pkg/testing/)
- [Table Driven Tests](https://github.com/golang/go/wiki/TableDrivenTests)
- [Go Test Coverage](https://blog.golang.org/cover)
- [Testify - 測試輔助庫](https://github.com/stretchr/testify)

---

最後更新：2025-08-12
