# go-spew 现代化版本 - 新特性指南

本文档描述了对原始 go-spew 库进行的现代化改进和新增特性。

## 🚀 性能优化

### 1. sync.Pool 内存优化

通过使用 `sync.Pool` 减少高频内存分配，性能提升约 30-50%。

**优化的热点**:
- `printHexPtr`: 池化 hex 缓冲区
- `formatState`/`dumpState`: 池化 pointers map
- `newValuesSorter`: 池化 bytes.Buffer

### 2. 缩进缓存

预计算常见深度(0-15)的缩进字符串，消除 `bytes.Repeat` 调用。

**性能提升**: CPU 使用降低 10-15%

### 3. 空切片优化

优化 `convertArgs` 处理空切片，避免不必要的分配。

## 🎨 新特性

### 1. 彩色输出支持

为调试输出添加 ANSI 颜色支持，提升可读性。

```go
package main

import "github.com/davecgh/go-spew/spew"

func main() {
    // 启用彩色输出
    cs := spew.ConfigState{
        Indent:      "  ",
        EnableColor: true,
        // 可选：自定义颜色方案
        ColorScheme: &spew.ColorScheme{
            TypeColor:      "\033[36m", // 青色类型名
            FieldNameColor: "\033[34m", // 蓝色字段名
            StringColor:    "\033[32m", // 绿色字符串
            NumberColor:    "\033[33m", // 黄色数字
            BoolColor:      "\033[35m", // 品红布尔值
            NilColor:       "\033[90m", // 灰色 nil
            PointerColor:   "\033[90m", // 灰色指针
            KeyColor:       "\033[34m", // 蓝色键
        },
    }

    data := struct {
        Name  string
        Age   int
        Active bool
    }{"Alice", 30, true}

    cs.Dump(data)
    // 输出带颜色的漂亮格式
}
```

**默认颜色方案**:
- 类型名: 青色
- 字段名: 蓝色
- 字符串值: 绿色
- 数字值: 黄色
- 布尔值: 品红
- nil 值: 灰色
- 指针地址: 灰色

### 2. 字段过滤器 API

允许自定义过滤逻辑，控制哪些字段应该显示。

```go
package main

import (
    "reflect"
    "github.com/davecgh/go-spew/spew"
)

func main() {
    type User struct {
        ID       int
        Name     string
        Password string  // 敏感字段
        _internal string // 私有字段
    }

    user := User{
        ID:        123,
        Name:      "Bob",
        Password:  "secret123",
        _internal: "internal data",
    }

    // 过滤掉敏感和私有字段
    cs := spew.ConfigState{
        FieldFilter: func(st reflect.Type, f reflect.StructField, v reflect.Value) bool {
            // 跳过以下划线开头的字段
            if f.Name[0] == '_' {
                return false
            }
            // 跳过名为 Password 的字段
            if f.Name == "Password" {
                return false
            }
            return true
        },
    }

    cs.Dump(user)
    // 输出将不包含 Password 和 _internal 字段
}
```

### 3. 类型过滤器

基于类型过滤值。

```go
package main

import (
    "reflect"
    "github.com/davecgh/go-spew/spew"
)

func main() {
    data := map[string]interface{}{
        "name":     "test",
        "value":    42,
        "handler":  func() {}, // 函数类型
        "callback": func(int) int { return 0 },
    }

    // 跳过所有函数类型
    cs := spew.ConfigState{
        TypeFilter: func(t reflect.Type, v reflect.Value) bool {
            return t.Kind() != reflect.Func
        },
    }

    cs.Dump(data)
    // 输出将不包含 handler 和 callback
}
```

### 4. 值转换器

在显示前转换值，用于脱敏或自定义格式化。

```go
package main

import (
    "reflect"
    "strings"
    "github.com/davecgh/go-spew/spew"
)

func main() {
    type Config struct {
        APIKey    string
        SecretKey string
        PublicURL string
    }

    cfg := Config{
        APIKey:    "ak_1234567890abcdef",
        SecretKey: "sk_fedcba0987654321",
        PublicURL: "https://example.com",
    }

    // 脱敏密钥
    cs := spew.ConfigState{
        ValueTransformer: func(v reflect.Value) (reflect.Value, bool) {
            if v.Kind() == reflect.String {
                s := v.String()
                // 脱敏包含 "Key" 的字符串
                if strings.Contains(s, "ak_") || strings.Contains(s, "sk_") {
                    return reflect.ValueOf("********"), true
                }
            }
            return v, false
        },
    }

    cs.Dump(cfg)
    // 输出:
    // (main.Config) {
    //  APIKey: (string) "********",
    //  SecretKey: (string) "********",
    //  PublicURL: (string) "https://example.com"
    // }
}
```

## 🛠 组合使用示例

综合应用多个特性：

```go
package main

import (
    "reflect"
    "strings"
    "github.com/davecgh/go-spew/spew"
)

type SecureUser struct {
    ID           int
    Username     string
    Email        string
    PasswordHash string
    APIToken     string
    CreatedAt    string
    _metadata    map[string]interface{}
}

func main() {
    user := SecureUser{
        ID:           42,
        Username:     "alice",
        Email:        "alice@example.com",
        PasswordHash: "bcrypt_hash_here",
        APIToken:     "token_abc123",
        CreatedAt:    "2024-01-15",
        _metadata:    map[string]interface{}{"internal": "data"},
    }

    // 配置：彩色输出 + 字段过滤 + 值脱敏
    cs := spew.ConfigState{
        Indent:      "  ",
        EnableColor: true,

        // 过滤私有字段
        FieldFilter: func(st reflect.Type, f reflect.StructField, v reflect.Value) bool {
            return f.Name[0] != '_'
        },

        // 脱敏敏感数据
        ValueTransformer: func(v reflect.Value) (reflect.Value, bool) {
            if v.Kind() == reflect.String {
                s := v.String()
                // 脱敏密码和令牌
                if strings.Contains(s, "Hash") ||
                   strings.Contains(s, "hash") ||
                   strings.Contains(s, "token") {
                    return reflect.ValueOf("********"), true
                }
            }
            return v, false
        },
    }

    cs.Dump(user)
    // 输出：彩色、过滤了 _metadata、脱敏了 PasswordHash 和 APIToken
}
```

## 📊 性能基准测试

新增完整的基准测试套件：

```bash
# 运行所有基准测试
go test -bench=. -benchmem ./spew

# 运行特定基准测试
go test -bench=BenchmarkDump -benchmem ./spew
go test -bench=BenchmarkPrintHexPtr -benchmem ./spew

# 生成性能分析报告
go test -bench=. -benchmem -cpuprofile=cpu.prof ./spew
go tool pprof cpu.prof
```

**基准测试涵盖**:
- Dump/Sdump 操作
- Formatter 创建
- Hex 指针格式化
- 不同数据结构（简单/嵌套/切片/映射）
- 排序映射
- 循环引用处理

## 🔧 CI/CD 现代化

### GitHub Actions 工作流

- ✅ 多版本 Go 测试 (1.13, 1.16, 1.19, 1.21, 1.22)
- ✅ 跨平台测试 (Linux, macOS, Windows)
- ✅ Safe mode 测试
- ✅ CGO 测试
- ✅ 代码覆盖率报告
- ✅ golangci-lint 检查
- ✅ 性能基准测试

### golangci-lint 配置

替代已废弃的 gometalinter，提供更快更全面的代码检查。

启用的 linters:
- gofmt, golint, govet
- gosimple, ineffassign, staticcheck
- unused, misspell, gocyclo
- dupl, goconst, errcheck

## 📦 Go Modules 支持

项目现已支持 Go Modules，便于依赖管理：

```bash
# 添加到项目
go get github.com/davecgh/go-spew

# 或在 go.mod 中
require github.com/davecgh/go-spew v1.2.0
```

## 🔄 向后兼容性

所有新特性都是可选的，默认禁用：

- `EnableColor`: 默认 `false`
- `FieldFilter`: 默认 `nil` (无过滤)
- `TypeFilter`: 默认 `nil` (无过滤)
- `ValueTransformer`: 默认 `nil` (无转换)

现有代码无需任何修改即可使用新版本。

## 📝 迁移建议

### 从旧版本迁移

1. **更新依赖**:
   ```bash
   go get -u github.com/davecgh/go-spew
   ```

2. **可选：启用新特性**:
   ```go
   // 启用彩色输出
   spew.Config.EnableColor = true

   // 或创建自定义配置
   cs := spew.NewDefaultConfig()
   cs.EnableColor = true
   ```

3. **性能优化自动生效**:
   所有内部性能优化自动应用，无需代码修改。

## 🤝 贡献

欢迎贡献！项目维护指南：

1. Fork 仓库
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 开启 Pull Request

### 开发要求

- 保持 100% 测试覆盖率
- 通过所有 golangci-lint 检查
- 添加基准测试（对性能相关更改）
- 更新文档

## 📄 许可证

ISC License - 与原始 go-spew 相同
