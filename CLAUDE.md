# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

go-spew is a deep pretty printer library for Go data structures used for debugging. It provides two main approaches: **Dump** functions (multi-line, detailed output) and **Formatter** functions (inline, fmt-compatible output).

The library maintains 100% test coverage and is designed to work in both standard and restricted environments (Google App Engine, GopherJS, `-tags safe`).

## Testing Commands

```bash
# Run all tests with race detection
go test -v -race ./spew

# Run tests in safe mode (without unsafe package)
go test -v -race -tags safe ./spew

# Run tests with CGO support
go test -v -race -tags testcgo ./spew

# Generate coverage report (requires gocov: go get github.com/axw/gocov/gocov)
./cov_report.sh

# Run coverage with profile
go test -v -race -tags testcgo ./spew -covermode=atomic -coverprofile=profile.cov

# Run linters (requires gometalinter)
gometalinter --disable-all \
  --enable=gofmt \
  --enable=golint \
  --enable=vet \
  --enable=gosimple \
  --enable=unconvert \
  --deadline=4m ./spew
```

## Architecture

### Core Components

**spew/config.go** - ConfigState type that controls formatting behavior:
- `Indent`: indentation string (default: single space)
- `MaxDepth`: recursion depth limit
- `DisableMethods`: skip Stringer/error interface invocation
- `DisablePointerMethods`: skip pointer receiver methods on non-pointers
- `DisablePointerAddresses`: omit pointer addresses (useful for tests)
- `DisableCapacities`: omit capacities (useful for tests)
- `ContinueOnMethod`: recurse after invoking Stringer/error
- `SortKeys`: deterministic map key ordering
- `SpewKeys`: fallback to spewing keys as strings for sorting

Global instance `spew.Config` used by top-level functions. Custom `ConfigState` instances support concurrent configuration.

**spew/dump.go** - Deep dump functionality with multi-line output:
- Handles circular references via pointer tracking
- Hexdump display for byte arrays (like `hexdump -C`)
- Type information, pointer addresses, indentation
- Special handling for CGO types (`_Ctype_char`, `_Ctype_unsignedchar`, `_Ctype_uint8_t`)

**spew/format.go** - fmt.Formatter interface implementation:
- Responds to `%v`, `%+v`, `%#v`, `%#+v` verbs
- Inline compact output style
- Passes unrecognized verbs to standard fmt package

**spew/common.go** - Shared utilities:
- Byte slice constants (avoid string allocation overhead)
- Helper functions for formatting, indentation, sorting
- Circular reference detection
- Stringer/error interface invocation

**spew/bypass.go** and **spew/bypasssafe.go** - Build-constrained unsafe package usage:
- `bypass.go`: Uses unsafe package to access unexported fields (default mode)
- `bypasssafe.go`: Safe fallback when unsafe unavailable (GAE, GopherJS, `-tags safe`)
- Detects Go version-specific reflect.Value flag layouts
- `unsafeReflectValue()` bypasses reflect safety when available

### Build Tags and Constraints

The library adapts to build constraints:

- **Default** (`bypass.go`): Full functionality with unsafe package access to unexported fields
- **Safe mode** (`bypasssafe.go`): Activated by `-tags safe`, `-tags disableunsafe`, GopherJS (`+build js`), or Google App Engine (`+build appengine`)
- **CGO tests**: Use `-tags testcgo` to enable CGO type testing

This dual-mode design ensures the library works in restricted environments while providing maximum functionality when unsafe is available.

## Development Guidelines

### Test Coverage

This project maintains 100% test coverage. All new functionality must include comprehensive tests covering:
- Normal operation paths
- Edge cases and boundary conditions
- Error handling and panic recovery
- Both safe and unsafe modes where applicable

### Unsafe Package Usage

When modifying `bypass.go`:
- Understand that reflect.Value flag layouts differ across Go versions
- The code detects proper flag positions at init time
- Changes must not break safe mode fallback in `bypasssafe.go`
- Test with both `-tags safe` and default mode

### Performance Considerations

The library optimizes for debugging clarity over performance, but still maintains efficiency through:
- Pre-allocated byte slices for common strings (see `common.go` constants)
- Pointer tracking to avoid infinite recursion
- Conditional method invocation based on configuration

When adding features, prefer clarity and robustness over micro-optimizations.
