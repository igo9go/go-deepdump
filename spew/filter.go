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

import "reflect"

// FieldFilter is a callback function that determines whether a struct field
// should be included in the output.
//
// Parameters:
//   - structType: The reflect.Type of the struct containing the field
//   - field: The reflect.StructField being evaluated
//   - value: The reflect.Value of the field
//
// Returns:
//   - true if the field should be included in output
//   - false if the field should be skipped
//
// Example usage:
//   cs := spew.ConfigState{
//       FieldFilter: func(structType reflect.Type, field reflect.StructField, value reflect.Value) bool {
//           // Skip fields starting with underscore
//           return field.Name[0] != '_'
//       },
//   }
type FieldFilter func(structType reflect.Type, field reflect.StructField, value reflect.Value) bool

// TypeFilter is a callback function that determines whether a value of a
// specific type should be included in the output.
//
// Parameters:
//   - typ: The reflect.Type of the value being evaluated
//   - value: The reflect.Value being evaluated
//
// Returns:
//   - true if the value should be included in output
//   - false if the value should be skipped
//
// Example usage:
//   cs := spew.ConfigState{
//       TypeFilter: func(typ reflect.Type, value reflect.Value) bool {
//           // Skip all function types
//           return typ.Kind() != reflect.Func
//       },
//   }
type TypeFilter func(typ reflect.Type, value reflect.Value) bool

// ValueTransformer is a callback function that can transform a value before
// it is displayed.
//
// Parameters:
//   - value: The original reflect.Value
//
// Returns:
//   - The transformed reflect.Value to be displayed
//   - A boolean indicating whether transformation was applied
//
// If the boolean is false, the original value will be used.
//
// Example usage:
//   cs := spew.ConfigState{
//       ValueTransformer: func(value reflect.Value) (reflect.Value, bool) {
//           // Mask password fields
//           if value.Kind() == reflect.String && value.String() == "password123" {
//               return reflect.ValueOf("********"), true
//           }
//           return value, false
//       },
//   }
type ValueTransformer func(value reflect.Value) (reflect.Value, bool)

// shouldIncludeField checks if a field should be included based on the filter
func shouldIncludeField(cs *ConfigState, structType reflect.Type, field reflect.StructField, value reflect.Value) bool {
	if cs.FieldFilter == nil {
		return true
	}
	return cs.FieldFilter(structType, field, value)
}

// shouldIncludeType checks if a type should be included based on the filter
func shouldIncludeType(cs *ConfigState, typ reflect.Type, value reflect.Value) bool {
	if cs.TypeFilter == nil {
		return true
	}
	return cs.TypeFilter(typ, value)
}

// transformValue applies value transformation if configured
func transformValue(cs *ConfigState, value reflect.Value) reflect.Value {
	if cs.ValueTransformer == nil {
		return value
	}

	transformed, applied := cs.ValueTransformer(value)
	if applied {
		return transformed
	}
	return value
}
