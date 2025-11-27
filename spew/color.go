/*
 * Copyright (c) 2013-2016 Dave Collins <dave@davec.name>
 *
 * Permission to use, copy, modify, and distribute this software for any
 * purpose with or without fee is hereby granted, provided that the above
 * copyright notice and this permission notice appear in all copies.
 *
 * THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
 * WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
 * MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
 * ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
 * WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
 * ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
 * OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
 */

package spew

import (
	"fmt"
	"io"
)

// ANSI color codes for terminal output
const (
	colorReset   = "\033[0m"
	colorRed     = "\033[31m"
	colorGreen   = "\033[32m"
	colorYellow  = "\033[33m"
	colorBlue    = "\033[34m"
	colorMagenta = "\033[35m"
	colorCyan    = "\033[36m"
	colorGray    = "\033[90m"
	colorBold    = "\033[1m"
)

// ColorScheme defines the color scheme for different output elements
type ColorScheme struct {
	TypeColor      string // Color for type names
	FieldNameColor string // Color for struct field names
	StringColor    string // Color for string values
	NumberColor    string // Color for numeric values
	BoolColor      string // Color for boolean values
	NilColor       string // Color for nil values
	PointerColor   string // Color for pointer addresses
	KeyColor       string // Color for map keys
}

// DefaultColorScheme provides a sensible default color scheme
var DefaultColorScheme = ColorScheme{
	TypeColor:      colorCyan,
	FieldNameColor: colorBlue,
	StringColor:    colorGreen,
	NumberColor:    colorYellow,
	BoolColor:      colorMagenta,
	NilColor:       colorGray,
	PointerColor:   colorGray,
	KeyColor:       colorBlue,
}

// colorWriter wraps an io.Writer to add color support
type colorWriter struct {
	w      io.Writer
	scheme ColorScheme
}

// newColorWriter creates a new color writer
func newColorWriter(w io.Writer, scheme ColorScheme) *colorWriter {
	return &colorWriter{w: w, scheme: scheme}
}

// Write implements io.Writer
func (cw *colorWriter) Write(p []byte) (n int, err error) {
	return cw.w.Write(p)
}

// WriteColored writes data with the specified color
func (cw *colorWriter) WriteColored(data []byte, color string) (n int, err error) {
	if color == "" {
		return cw.w.Write(data)
	}

	// Write: color code + data + reset
	total := 0
	n, err = cw.w.Write([]byte(color))
	if err != nil {
		return total, err
	}
	total += n

	n, err = cw.w.Write(data)
	if err != nil {
		return total, err
	}
	total += n

	n, err = cw.w.Write([]byte(colorReset))
	if err != nil {
		return total, err
	}
	total += n

	return total, nil
}

// Colorize wraps text with color codes
func (cw *colorWriter) Colorize(text, color string) string {
	if color == "" {
		return text
	}
	return fmt.Sprintf("%s%s%s", color, text, colorReset)
}

// Helper methods for common color operations

func (cw *colorWriter) WriteType(data []byte) (n int, err error) {
	return cw.WriteColored(data, cw.scheme.TypeColor)
}

func (cw *colorWriter) WriteFieldName(data []byte) (n int, err error) {
	return cw.WriteColored(data, cw.scheme.FieldNameColor)
}

func (cw *colorWriter) WriteString(data []byte) (n int, err error) {
	return cw.WriteColored(data, cw.scheme.StringColor)
}

func (cw *colorWriter) WriteNumber(data []byte) (n int, err error) {
	return cw.WriteColored(data, cw.scheme.NumberColor)
}

func (cw *colorWriter) WriteBool(data []byte) (n int, err error) {
	return cw.WriteColored(data, cw.scheme.BoolColor)
}

func (cw *colorWriter) WriteNil(data []byte) (n int, err error) {
	return cw.WriteColored(data, cw.scheme.NilColor)
}

func (cw *colorWriter) WritePointer(data []byte) (n int, err error) {
	return cw.WriteColored(data, cw.scheme.PointerColor)
}

func (cw *colorWriter) WriteKey(data []byte) (n int, err error) {
	return cw.WriteColored(data, cw.scheme.KeyColor)
}
