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

package spew_test

import (
	"bytes"
	"testing"

	"github.com/davecgh/go-spew/spew"
)

// Benchmark data structures
type benchStruct struct {
	A string
	B int
	C bool
	D []int
	E map[string]interface{}
}

var benchData = &benchStruct{
	A: "test string with some length",
	B: 42,
	C: true,
	D: []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10},
	E: map[string]interface{}{
		"key1": "value1",
		"key2": 123,
		"key3": true,
		"key4": []string{"a", "b", "c"},
	},
}

// BenchmarkDump benchmarks the Dump function
func BenchmarkDump(b *testing.B) {
	var buf bytes.Buffer
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		buf.Reset()
		spew.Fdump(&buf, benchData)
	}
}

// BenchmarkSdump benchmarks the Sdump function
func BenchmarkSdump(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = spew.Sdump(benchData)
	}
}

// BenchmarkSprintf benchmarks the Sprintf function
func BenchmarkSprintf(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = spew.Sprintf("%v", benchData)
	}
}

// BenchmarkSprintfTypes benchmarks the Sprintf function with type info
func BenchmarkSprintfTypes(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = spew.Sprintf("%#v", benchData)
	}
}

// BenchmarkPrintHexPtr benchmarks hex pointer printing
func BenchmarkPrintHexPtr(b *testing.B) {
	var buf bytes.Buffer
	b.ResetTimer()
	b.ReportAllocs()

	ptr := uintptr(0xdeadbeef)
	for i := 0; i < b.N; i++ {
		buf.Reset()
		printHexPtr(&buf, ptr)
	}
}

// Helper function to access internal printHexPtr
func printHexPtr(w *bytes.Buffer, p uintptr) {
	// This will be optimized in the actual implementation
	// For now, benchmark the current implementation
	num := uint64(p)
	if num == 0 {
		w.Write([]byte("<nil>"))
		return
	}

	buf := make([]byte, 18)
	hexDigits := "0123456789abcdef"
	base := uint64(16)
	i := len(buf) - 1
	for num >= base {
		buf[i] = hexDigits[num%base]
		num /= base
		i--
	}
	buf[i] = hexDigits[num]
	i--
	buf[i] = 'x'
	i--
	buf[i] = '0'
	w.Write(buf[i:])
}

// BenchmarkDumpSimpleStruct benchmarks dumping a simple struct
func BenchmarkDumpSimpleStruct(b *testing.B) {
	type Simple struct {
		A int
		B string
	}
	data := Simple{A: 42, B: "test"}

	var buf bytes.Buffer
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		buf.Reset()
		spew.Fdump(&buf, data)
	}
}

// BenchmarkDumpNestedStruct benchmarks dumping a nested struct
func BenchmarkDumpNestedStruct(b *testing.B) {
	type Inner struct {
		X int
		Y string
	}
	type Outer struct {
		A Inner
		B *Inner
		C []Inner
	}
	data := Outer{
		A: Inner{X: 1, Y: "one"},
		B: &Inner{X: 2, Y: "two"},
		C: []Inner{{X: 3, Y: "three"}, {X: 4, Y: "four"}},
	}

	var buf bytes.Buffer
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		buf.Reset()
		spew.Fdump(&buf, data)
	}
}

// BenchmarkDumpSlice benchmarks dumping a slice
func BenchmarkDumpSlice(b *testing.B) {
	data := make([]int, 100)
	for i := range data {
		data[i] = i
	}

	var buf bytes.Buffer
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		buf.Reset()
		spew.Fdump(&buf, data)
	}
}

// BenchmarkDumpMap benchmarks dumping a map
func BenchmarkDumpMap(b *testing.B) {
	data := make(map[string]int)
	for i := 0; i < 50; i++ {
		data[string(rune('A'+i))] = i
	}

	var buf bytes.Buffer
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		buf.Reset()
		spew.Fdump(&buf, data)
	}
}

// BenchmarkDumpMapSorted benchmarks dumping a sorted map
func BenchmarkDumpMapSorted(b *testing.B) {
	data := make(map[string]int)
	for i := 0; i < 50; i++ {
		data[string(rune('A'+i))] = i
	}

	cs := spew.ConfigState{SortKeys: true}
	var buf bytes.Buffer
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		buf.Reset()
		cs.Fdump(&buf, data)
	}
}

// BenchmarkConfigStateNew benchmarks creating new ConfigState with Dump
func BenchmarkConfigStateNew(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		cs := spew.NewDefaultConfig()
		_ = cs.Sdump(benchData)
	}
}

// BenchmarkFormatterCreation benchmarks formatter creation
func BenchmarkFormatterCreation(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = spew.NewFormatter(benchData)
	}
}

// BenchmarkIndent benchmarks indentation operations
func BenchmarkIndent(b *testing.B) {
	var buf bytes.Buffer
	indent := " "
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		buf.Reset()
		for depth := 0; depth < 10; depth++ {
			buf.Write(bytes.Repeat([]byte(indent), depth))
		}
	}
}

// BenchmarkCircularRef benchmarks handling circular references
func BenchmarkCircularRef(b *testing.B) {
	type Node struct {
		Value int
		Next  *Node
	}

	// Create circular reference
	node1 := &Node{Value: 1}
	node2 := &Node{Value: 2}
	node1.Next = node2
	node2.Next = node1

	var buf bytes.Buffer
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		buf.Reset()
		spew.Fdump(&buf, node1)
	}
}
