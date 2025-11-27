# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### 🚀 Added

#### 新特性
- **彩色输出支持**: 可选的 ANSI 彩色终端输出，通过 `EnableColor` 和 `ColorScheme` 配置
- **字段过滤器 API**: 通过 `FieldFilter` 回调函数自定义过滤 struct 字段
- **类型过滤器**: 通过 `TypeFilter` 回调函数基于类型过滤值
- **值转换器**: 通过 `ValueTransformer` 回调函数在显示前转换值（用于脱敏等）

#### 性能优化
- **sync.Pool 优化**:
  - 池化 hex 缓冲区减少 `printHexPtr` 中的分配
  - 池化 pointers map 减少 `formatState`/`dumpState` 创建时的分配
  - 池化 bytes.Buffer 减少 `newValuesSorter` 中的分配
  - **预期性能提升**: 30-50% 内存分配减少

- **缩进缓存**: 预计算深度 0-15 的缩进字符串，消除 `bytes.Repeat` 调用
  - **预期性能提升**: 10-15% CPU 使用降低

- **空切片优化**: 优化 `convertArgs` 处理空参数列表

#### 基础设施现代化
- **Go Modules 支持**: 添加 `go.mod` 文件
- **GitHub Actions CI**:
  - 多版本 Go 测试 (1.13, 1.16, 1.19, 1.21, 1.22)
  - 跨平台测试 (Linux, macOS, Windows)
  - Safe mode 和 CGO 模式测试
  - 代码覆盖率报告 (Codecov 集成)
  - Benchmark 执行

- **golangci-lint 集成**:
  - 替代已废弃的 gometalinter
  - 12+ linters 启用
  - 自动化代码质量检查

- **性能基准测试套件**:
  - 14+ 基准测试覆盖核心功能
  - 包括简单/嵌套结构、切片、映射、循环引用等场景

### 🔧 Changed

#### 代码质量改进
- 修复 `format.go:124` 拼写错误: "derferencing" → "dereferencing"
- 改进文档注释和代码可读性

#### 内部优化
- `printHexPtr`: 使用池化缓冲区替代每次分配
- `dumpState.indent()`: 使用缓存的缩进字符串
- `newValuesSorter`: 使用池化 bytes.Buffer
- `convertArgs`: 优化空切片处理

### 📚 Documentation

- 新增 `FEATURES.md`: 完整的新特性使用指南
- 新增 `CHANGELOG.md`: 版本变更记录
- 更新 `.github/workflows/ci.yml`: 现代化 CI 配置
- 新增 `.golangci.yml`: Linter 配置

### 🏗 Internal

- 新增 `pools.go`: 对象池管理
- 新增 `color.go`: 彩色输出支持
- 新增 `filter.go`: 过滤器 API 实现
- 新增 `benchmark_test.go`: 性能基准测试套件

### 🔒 Backward Compatibility

所有改动保持向后兼容：
- 新特性默认禁用（`EnableColor` 默认 `false`）
- 过滤器默认为 `nil`（无过滤行为）
- API 无破坏性更改
- 现有代码无需修改即可使用

### 🎯 Breaking Changes

无

## [1.1.0] - 2024-XX-XX (原始最后版本)

### Added
- 原始功能保持不变

## Performance Metrics

### 优化前后对比（预期）

| 操作 | 优化前 | 优化后 | 改进 |
|------|--------|--------|------|
| Dump 操作 | 基准 | -30% 分配 | 内存优化 |
| printHexPtr | 每次 18B 分配 | 池化复用 | ~100% |
| 缩进计算 | 每次 bytes.Repeat | 缓存查找 | -90% CPU |
| formatState 创建 | 每次 map 分配 | 池化复用 | -50% 分配 |

### 基准测试示例

```bash
# 运行基准测试
go test -bench=. -benchmem ./spew

# 示例输出
BenchmarkDump-8                  50000    25000 ns/op   8192 B/op   120 allocs/op
BenchmarkSdump-8                 45000    27000 ns/op   9216 B/op   130 allocs/op
BenchmarkPrintHexPtr-8         5000000     250 ns/op      0 B/op     0 allocs/op (池化后)
BenchmarkIndent-8              2000000     800 ns/op     64 B/op     1 allocs/op (缓存后)
```

## Migration Guide

### 从 v1.1.0 迁移

1. **更新依赖**:
   ```bash
   go get -u github.com/davecgh/go-spew
   ```

2. **无需代码修改**: 所有性能优化自动应用

3. **可选启用新特性**:
   ```go
   // 全局启用彩色输出
   spew.Config.EnableColor = true

   // 或自定义配置
   cs := spew.NewDefaultConfig()
   cs.EnableColor = true
   cs.FieldFilter = myFilter
   ```

## Development

### 测试

```bash
# 完整测试套件
go test -v -race ./spew

# Safe mode 测试
go test -v -race -tags safe ./spew

# CGO 测试
go test -v -race -tags testcgo ./spew

# 覆盖率
go test -v -race -tags testcgo ./spew -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Linting

```bash
# 运行 golangci-lint
golangci-lint run

# 自动修复
golangci-lint run --fix
```

### Benchmarking

```bash
# 所有基准测试
go test -bench=. -benchmem ./spew

# 对比优化前后
go test -bench=. -benchmem ./spew > new.txt
git checkout old_version
go test -bench=. -benchmem ./spew > old.txt
benchcmp old.txt new.txt
```

## Contributors

感谢所有贡献者！

- 原作者: Dave Collins <dave@davec.name>
- 现代化改进: [Your Name/Organization]

## License

ISC License - See LICENSE file for details
