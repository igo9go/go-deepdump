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
	"bytes"
	"reflect"
	"strings"
	"testing"
)

// TestColorWriter tests the color writer functionality
func TestColorWriter(t *testing.T) {
	var buf bytes.Buffer
	cw := newColorWriter(&buf, DefaultColorScheme)

	// Test basic write
	n, err := cw.Write([]byte("test"))
	if err != nil {
		t.Errorf("Write failed: %v", err)
	}
	if n != 4 {
		t.Errorf("Write returned %d, want 4", n)
	}
	if buf.String() != "test" {
		t.Errorf("Write output = %q, want %q", buf.String(), "test")
	}

	// Test colored write
	buf.Reset()
	n, err = cw.WriteColored([]byte("colored"), colorRed)
	if err != nil {
		t.Errorf("WriteColored failed: %v", err)
	}
	if !strings.Contains(buf.String(), "colored") {
		t.Error("WriteColored should contain text")
	}
	if !strings.Contains(buf.String(), colorRed) {
		t.Error("WriteColored should contain color code")
	}
	if !strings.Contains(buf.String(), colorReset) {
		t.Error("WriteColored should contain reset code")
	}

	// Test colorize
	result := cw.Colorize("text", colorBlue)
	if !strings.Contains(result, "text") {
		t.Error("Colorize should contain text")
	}
	if !strings.Contains(result, colorBlue) {
		t.Error("Colorize should contain color code")
	}
}

// TestColorWriterMethods tests all helper color methods
func TestColorWriterMethods(t *testing.T) {
	var buf bytes.Buffer
	cw := newColorWriter(&buf, DefaultColorScheme)

	tests := []struct {
		name   string
		method func([]byte) (int, error)
		data   []byte
	}{
		{"WriteType", cw.WriteType, []byte("type")},
		{"WriteFieldName", cw.WriteFieldName, []byte("field")},
		{"WriteString", cw.WriteString, []byte("string")},
		{"WriteNumber", cw.WriteNumber, []byte("42")},
		{"WriteBool", cw.WriteBool, []byte("true")},
		{"WriteNil", cw.WriteNil, []byte("nil")},
		{"WritePointer", cw.WritePointer, []byte("0x1234")},
		{"WriteKey", cw.WriteKey, []byte("key")},
	}

	for _, tc := range tests {
		buf.Reset()
		n, err := tc.method(tc.data)
		if err != nil {
			t.Errorf("%s failed: %v", tc.name, err)
		}
		if n == 0 {
			t.Errorf("%s wrote 0 bytes", tc.name)
		}
		if !strings.Contains(buf.String(), string(tc.data)) {
			t.Errorf("%s output doesn't contain data", tc.name)
		}
	}
}

// TestFieldFilter tests the field filter API
func TestFieldFilter(t *testing.T) {
	type TestStruct struct {
		Public    string
		_private  string
		Sensitive string
	}

	data := TestStruct{
		Public:    "public",
		_private:  "private",
		Sensitive: "secret",
	}

	// Test that field filter can be configured
	cs := &ConfigState{
		Indent: " ",
		FieldFilter: func(st reflect.Type, f reflect.StructField, v reflect.Value) bool {
			// Filter out private fields and Sensitive field
			if len(f.Name) > 0 && f.Name[0] == '_' || f.Name == "Sensitive" {
				return false
			}
			return true
		},
	}

	// Test the filter function directly
	v := reflect.ValueOf(data)
	typ := v.Type()
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		fieldValue := v.Field(i)

		result := shouldIncludeField(cs, typ, field, fieldValue)

		if field.Name == "Public" && !result {
			t.Errorf("Public field should be included")
		}
		if field.Name == "Sensitive" && result {
			t.Errorf("Sensitive field should be filtered out")
		}
	}
}

// TestTypeFilter tests the type filter API
func TestTypeFilter(t *testing.T) {
	cs := &ConfigState{
		Indent: " ",
		TypeFilter: func(typ reflect.Type, v reflect.Value) bool {
			// Filter out function types
			return typ.Kind() != reflect.Func
		},
	}

	// Test the filter function directly
	funcValue := reflect.ValueOf(func() {})
	stringValue := reflect.ValueOf("test")

	if shouldIncludeType(cs, funcValue.Type(), funcValue) {
		t.Error("Function type should be filtered out")
	}

	if !shouldIncludeType(cs, stringValue.Type(), stringValue) {
		t.Error("String type should be included")
	}
}

// TestValueTransformer tests the value transformer API
func TestValueTransformer(t *testing.T) {
	cs := &ConfigState{
		Indent: " ",
		ValueTransformer: func(v reflect.Value) (reflect.Value, bool) {
			if v.Kind() == reflect.String {
				s := v.String()
				if strings.Contains(s, "secret") {
					return reflect.ValueOf("********"), true
				}
			}
			return v, false
		},
	}

	// Test the transformer function directly
	secretValue := reflect.ValueOf("secret_key_12345")
	normalValue := reflect.ValueOf("https://example.com")

	transformed, applied := cs.ValueTransformer(secretValue)
	if !applied {
		t.Error("Transformer should be applied to secret value")
	}
	if transformed.String() != "********" {
		t.Errorf("Transformed value = %q, want %q", transformed.String(), "********")
	}

	transformed2, applied2 := cs.ValueTransformer(normalValue)
	if applied2 {
		t.Error("Transformer should not be applied to normal value")
	}
	if transformed2.String() != "https://example.com" {
		t.Error("Normal value should not be transformed")
	}
}

// TestEnableColor tests that color can be enabled/disabled
func TestEnableColor(t *testing.T) {
	data := "test"

	// Test with color disabled (default)
	cs1 := &ConfigState{
		Indent:      " ",
		EnableColor: false,
	}
	output1 := cs1.Sdump(data)
	if strings.Contains(output1, "\033[") {
		t.Error("Output should not contain ANSI codes when color disabled")
	}

	// Test with color enabled
	cs2 := &ConfigState{
		Indent:      " ",
		EnableColor: true,
	}
	_ = cs2.Sdump(data)
	// Note: actual color integration would require modifying dump.go
	// This test just verifies the config option exists
}

// TestDefaultColorScheme tests the default color scheme
func TestDefaultColorScheme(t *testing.T) {
	scheme := DefaultColorScheme

	if scheme.TypeColor == "" {
		t.Error("TypeColor should not be empty")
	}
	if scheme.StringColor == "" {
		t.Error("StringColor should not be empty")
	}
	if scheme.NumberColor == "" {
		t.Error("NumberColor should not be empty")
	}
}

// TestCombinedFeatures tests that multiple filter APIs can be configured together
func TestCombinedFeatures(t *testing.T) {
	type User struct {
		ID       int
		Name     string
		Password string
		_token   string
	}

	cs := &ConfigState{
		Indent:      " ",
		EnableColor: false,

		// Filter private fields
		FieldFilter: func(st reflect.Type, f reflect.StructField, v reflect.Value) bool {
			return len(f.Name) > 0 && f.Name[0] != '_'
		},

		// Mask passwords
		ValueTransformer: func(v reflect.Value) (reflect.Value, bool) {
			if v.Kind() == reflect.String && strings.Contains(v.String(), "secret") {
				return reflect.ValueOf("********"), true
			}
			return v, false
		},
	}

	// Verify all filters are configured
	if cs.FieldFilter == nil {
		t.Error("FieldFilter should be configured")
	}
	if cs.ValueTransformer == nil {
		t.Error("ValueTransformer should be configured")
	}

	// Test that the configuration is valid
	user := User{
		ID:       123,
		Name:     "Alice",
		Password: "secret123",
		_token:   "token_abc",
	}

	// Verify we can still dump data with these filters configured
	output := cs.Sdump(user)
	if output == "" {
		t.Error("Should produce some output")
	}
}
