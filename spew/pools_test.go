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
	"testing"
)

// TestGetPutHexBuf tests the hex buffer pool
func TestGetPutHexBuf(t *testing.T) {
	buf1 := getHexBuf()
	if buf1 == nil {
		t.Error("getHexBuf returned nil")
	}
	if len(*buf1) != 18 {
		t.Errorf("buffer length = %d, want 18", len(*buf1))
	}

	putHexBuf(buf1)

	buf2 := getHexBuf()
	if buf2 == nil {
		t.Error("getHexBuf returned nil after put")
	}

	putHexBuf(buf2)
}

// TestGetPutPointersMap tests the pointers map pool
func TestGetPutPointersMap(t *testing.T) {
	m1 := getPointersMap()
	if m1 == nil {
		t.Error("getPointersMap returned nil")
	}
	if len(*m1) != 0 {
		t.Errorf("map length = %d, want 0", len(*m1))
	}

	// Add some entries
	(*m1)[0x1234] = 1
	(*m1)[0x5678] = 2

	putPointersMap(m1)

	// Get it back - should be cleared
	m2 := getPointersMap()
	if m2 == nil {
		t.Error("getPointersMap returned nil after put")
	}
	if len(*m2) != 0 {
		t.Errorf("map should be empty after retrieval, got %d entries", len(*m2))
	}

	putPointersMap(m2)
}

// TestGetPutBuffer tests the buffer pool
func TestGetPutBuffer(t *testing.T) {
	buf1 := getBuffer()
	if buf1 == nil {
		t.Error("getBuffer returned nil")
	}

	buf1.WriteString("test")
	if buf1.String() != "test" {
		t.Errorf("buffer string = %q, want %q", buf1.String(), "test")
	}

	putBuffer(buf1)

	// Should be reset after put
	buf2 := getBuffer()
	if buf2 == nil {
		t.Error("getBuffer returned nil after put")
	}
	if buf2.Len() != 0 {
		t.Errorf("buffer should be empty after retrieval, got len=%d", buf2.Len())
	}

	putBuffer(buf2)
}

// TestGetIndentBytes tests the indent caching
func TestGetIndentBytes(t *testing.T) {
	tests := []struct {
		indent string
		depth  int
	}{
		{" ", 0},
		{" ", 1},
		{" ", 5},
		{" ", 10},
		{" ", 15}, // within cache
		{" ", 20}, // beyond cache
		{"  ", 5},
		{"\t", 3},
	}

	for _, tc := range tests {
		result := getIndentBytes(tc.indent, tc.depth)
		expected := make([]byte, 0, len(tc.indent)*tc.depth)
		for i := 0; i < tc.depth; i++ {
			expected = append(expected, tc.indent...)
		}

		if string(result) != string(expected) {
			t.Errorf("getIndentBytes(%q, %d) = %q, want %q",
				tc.indent, tc.depth, string(result), string(expected))
		}
	}
}

// TestPutPointersMapLarge tests that large maps are not pooled
func TestPutPointersMapLarge(t *testing.T) {
	m := getPointersMap()

	// Fill with more than 1024 entries
	for i := 0; i < 1025; i++ {
		(*m)[uintptr(i)] = i
	}

	putPointersMap(m) // Should not be put back in pool due to size

	// Verify we get a fresh map
	m2 := getPointersMap()
	if len(*m2) != 0 {
		t.Errorf("expected empty map, got %d entries", len(*m2))
	}

	putPointersMap(m2)
}
