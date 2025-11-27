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
	"sync"
)

// Object pools for reducing allocations in hot paths

var (
	// hexBufPool provides pooled buffers for hex pointer formatting
	// This reduces allocations in printHexPtr which is called frequently
	hexBufPool = sync.Pool{
		New: func() interface{} {
			buf := make([]byte, 18) // Max uint64 is 16 hex digits + "0x"
			return &buf
		},
	}

	// pointersMapPool provides pooled maps for tracking circular references
	// This reduces allocations when creating formatState and dumpState
	pointersMapPool = sync.Pool{
		New: func() interface{} {
			// Pre-allocate reasonable capacity to reduce rehashing
			m := make(map[uintptr]int, 16)
			return &m
		},
	}

	// bufferPool provides pooled bytes.Buffer for temporary string building
	// Used in newValuesSorter and format construction
	bufferPool = sync.Pool{
		New: func() interface{} {
			return new(bytes.Buffer)
		},
	}

	// indentCache caches pre-computed indentation strings for common depths
	// This eliminates bytes.Repeat calls for depths 0-15
	indentCache     [16][]byte
	indentCacheOnce sync.Once
)

// initIndentCache initializes the indentation cache
func initIndentCache(indent string) {
	indentCacheOnce.Do(func() {
		for i := 0; i < len(indentCache); i++ {
			indentCache[i] = bytes.Repeat([]byte(indent), i)
		}
	})
}

// getIndentBytes returns pre-computed indentation or computes it for deep nesting
func getIndentBytes(indent string, depth int) []byte {
	// Initialize cache on first use with the indent string
	if len(indentCache[0]) == 0 || (len(indent) > 0 && string(indentCache[1]) != indent) {
		for i := 0; i < len(indentCache); i++ {
			indentCache[i] = bytes.Repeat([]byte(indent), i)
		}
	}

	if depth < len(indentCache) {
		return indentCache[depth]
	}
	// For very deep nesting, compute on demand
	return bytes.Repeat([]byte(indent), depth)
}

// getHexBuf retrieves a buffer from the pool
func getHexBuf() *[]byte {
	return hexBufPool.Get().(*[]byte)
}

// putHexBuf returns a buffer to the pool
func putHexBuf(buf *[]byte) {
	hexBufPool.Put(buf)
}

// getPointersMap retrieves a pointers map from the pool
func getPointersMap() *map[uintptr]int {
	m := pointersMapPool.Get().(*map[uintptr]int)
	// Clear the map before reuse
	for k := range *m {
		delete(*m, k)
	}
	return m
}

// putPointersMap returns a pointers map to the pool
func putPointersMap(m *map[uintptr]int) {
	// Don't put back maps that grew too large
	if len(*m) < 1024 {
		pointersMapPool.Put(m)
	}
}

// getBuffer retrieves a bytes.Buffer from the pool
func getBuffer() *bytes.Buffer {
	return bufferPool.Get().(*bytes.Buffer)
}

// putBuffer returns a bytes.Buffer to the pool
func putBuffer(buf *bytes.Buffer) {
	buf.Reset()
	bufferPool.Put(buf)
}
