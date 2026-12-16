// Copyright © 2026 The Tekton Authors.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package formatted

import (
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime"
)

// PrintNDJSON serialises each item of a Kubernetes list object as a single
// JSON line (NDJSON / JSON Lines).  When fields is non-empty only those
// dot-separated paths are included in each output object.
// If showManagedFields is false, metadata.managedFields is filtered out before projection.
func PrintNDJSON(w io.Writer, obj runtime.Object, fields []string, showManagedFields bool) error {
	// Deduplicate fields
	fields = deduplicateFields(fields)

	return meta.EachListItem(obj, func(o runtime.Object) error {
		// Filter out managedFields if needed. Deep-copy the item first so
		// clearing managedFields doesn't mutate the caller's list.
		if !showManagedFields {
			o = o.DeepCopyObject()
			if accessor, err := meta.Accessor(o); err == nil {
				accessor.SetManagedFields(nil)
			}
		}

		raw, err := runtime.DefaultUnstructuredConverter.ToUnstructured(o)
		if err != nil {
			return fmt.Errorf("failed to convert item to unstructured: %w", err)
		}
		out := map[string]any(raw)
		if len(fields) > 0 {
			out = pickFields(raw, fields)
		}
		line, err := json.Marshal(out)
		if err != nil {
			return fmt.Errorf("failed to marshal item: %w", err)
		}
		_, err = fmt.Fprintf(w, "%s\n", line)
		return err
	})
}

// PrintJSON serialises a Kubernetes list object as a JSON array.
// When fields is non-empty only those dot-separated paths are included
// in each output object, and the output is reduced to {"items": [...]}
// rather than the full list object (so apiVersion/kind/metadata are
// dropped in favor of just the field-projected items). With no fields,
// the full list object - apiVersion, kind, metadata, and items - is
// marshalled unchanged.
// If showManagedFields is false, metadata.managedFields is filtered out before projection.
func PrintJSON(w io.Writer, obj runtime.Object, fields []string, showManagedFields bool) error {
	if len(fields) == 0 {
		// No field projection - marshal the whole object
		data, err := json.MarshalIndent(obj, "", "  ")
		if err != nil {
			return fmt.Errorf("failed to marshal object: %w", err)
		}
		_, err = fmt.Fprintf(w, "%s\n", data)
		return err
	}

	// Deduplicate fields
	fields = deduplicateFields(fields)

	// Apply field projection to each item
	items := []map[string]any{}
	err := meta.EachListItem(obj, func(o runtime.Object) error {
		// Filter out managedFields if needed. Deep-copy the item first so
		// clearing managedFields doesn't mutate the caller's list.
		if !showManagedFields {
			o = o.DeepCopyObject()
			if accessor, err := meta.Accessor(o); err == nil {
				accessor.SetManagedFields(nil)
			}
		}

		raw, err := runtime.DefaultUnstructuredConverter.ToUnstructured(o)
		if err != nil {
			return fmt.Errorf("failed to convert item to unstructured: %w", err)
		}
		out := pickFields(raw, fields)
		items = append(items, out)
		return nil
	})
	if err != nil {
		return err
	}

	// Marshal the items array
	data, err := json.MarshalIndent(map[string]any{"items": items}, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal items: %w", err)
	}
	_, err = fmt.Fprintf(w, "%s\n", data)
	return err
}

// fieldResult holds the outcome of a field lookup, distinguishing between
// "path not found" and "path found with a nil value".
type fieldResult struct {
	found bool
	value any
}

// ValidateFields validates the fields list and returns an error if invalid.
// Checks for empty field list and validates field syntax.
func ValidateFields(fields []string) error {
	if len(fields) == 0 {
		return nil
	}

	// Check if all fields are empty strings
	hasNonEmpty := false
	for _, f := range fields {
		trimmed := strings.TrimSpace(f)
		if trimmed != "" {
			hasNonEmpty = true
			// Basic syntax validation: checks dot/bracket structure (see validateFieldSyntax);
			// it does not restrict which characters may appear in a field name.
			if err := validateFieldSyntax(trimmed); err != nil {
				return fmt.Errorf("invalid field %q: %w", f, err)
			}
		}
	}

	if !hasNonEmpty {
		return fmt.Errorf("at least one field required")
	}

	return nil
}

// validateFieldSyntax checks if a field path has valid syntax.
// Valid: "metadata.name", "status.conditions[0].reason", "spec.params[1].value",
// and the shell-quoting-free equivalent "status.conditions.0.reason".
// Invalid: "metadata..name", "status.[0]", "field[abc]", "status.conditions[0]suffix", "status.conditions]"
func validateFieldSyntax(field string) error {
	if field == "" {
		return fmt.Errorf("empty field path")
	}

	// Check for consecutive dots
	if strings.Contains(field, "..") {
		return fmt.Errorf("consecutive dots not allowed")
	}

	// Check for leading/trailing dots
	if strings.HasPrefix(field, ".") || strings.HasSuffix(field, ".") {
		return fmt.Errorf("field path cannot start or end with dot")
	}

	// Validate each segment (split by dots)
	segments := strings.Split(field, ".")
	for _, segment := range segments {
		if segment == "" {
			continue // Already checked for ".." above
		}

		// Check for stray closing bracket without opening bracket
		if strings.Contains(segment, "]") && !strings.Contains(segment, "[") {
			return fmt.Errorf("unmatched closing bracket in %q", segment)
		}

		// If segment contains brackets, validate array indexing syntax
		if strings.Contains(segment, "[") {
			bracketIdx := strings.IndexByte(segment, '[')

			// Must have a non-empty field name before the bracket
			if bracketIdx == 0 {
				return fmt.Errorf("empty field name before array index in %q", segment)
			}

			// Find the closing bracket
			closeIdx := strings.IndexByte(segment, ']')
			if closeIdx == -1 {
				return fmt.Errorf("unclosed bracket in %q", segment)
			}

			// Check that closing bracket comes after opening bracket
			if closeIdx <= bracketIdx {
				return fmt.Errorf("closing bracket before opening bracket in %q", segment)
			}

			// Check what's between brackets
			indexStr := segment[bracketIdx+1 : closeIdx]
			if indexStr == "" {
				return fmt.Errorf("empty array index in %q", segment)
			}

			// Index must be a number
			for _, c := range indexStr {
				if c < '0' || c > '9' {
					return fmt.Errorf("array index must be numeric, got %q in %q", indexStr, segment)
				}
			}

			// The closing bracket must be at the end of the segment (no suffix allowed)
			if closeIdx != len(segment)-1 {
				return fmt.Errorf("unexpected characters after closing bracket in %q", segment)
			}
		}
	}

	return nil
}

// deduplicateFields removes duplicate field names from the list while preserving order.
func deduplicateFields(fields []string) []string {
	seen := make(map[string]bool)
	result := []string{}

	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if !seen[f] {
			seen[f] = true
			result = append(result, f)
		}
	}

	return result
}

// pickFields returns a new map containing only the requested dot-path fields.
// Each field is a dot-separated path such as "metadata.name" or "status.startTime".
// Multiple fields that share a common prefix are merged into the same nested map.
// Fields whose path is not found in src are omitted; fields found with a nil value
// are emitted as null so consumers can distinguish "absent" from "null".
func pickFields(src map[string]any, fields []string) map[string]any {
	dst := map[string]any{}
	for _, f := range fields {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		res := getNestedField(src, f)
		if res.found {
			setNestedField(dst, res, f)
		}
	}
	return dst
}

// parseSegment splits a single dot-path segment into an optional field name
// and an optional array index. Array indices can be written two ways: a bare
// numeric segment (e.g. "0", from "status.conditions.0.reason") has no field
// name and indexes directly into the current value; bracket notation (e.g.
// "conditions[0]", from "status.conditions[0].reason") carries both. A plain
// segment (e.g. "metadata") has only a field name. The bare-numeric form
// needs no special characters, so unlike bracket notation it never requires
// shell quoting.
func parseSegment(seg string) (fieldName string, index int, hasIndex bool) {
	if n, err := strconv.Atoi(seg); err == nil {
		return "", n, true
	}
	if idx := strings.IndexByte(seg, '['); idx != -1 {
		fieldName = seg[:idx]
		indexStr := strings.TrimSuffix(seg[idx+1:], "]")
		if n, err := strconv.Atoi(indexStr); err == nil {
			return fieldName, n, true
		}
	}
	return seg, -1, false
}

// sliceElem returns the element at index from a slice value of unknown
// concrete element type, as produced by unstructured conversion.
func sliceElem(v any, index int) (any, bool) {
	switch s := v.(type) {
	case []any:
		if index < 0 || index >= len(s) {
			return nil, false
		}
		return s[index], true
	case []map[string]any:
		if index < 0 || index >= len(s) {
			return nil, false
		}
		return s[index], true
	default:
		return nil, false
	}
}

// getNestedField retrieves a value from a nested map using a dot-separated
// path. Array indices may be written as "status.conditions[0].reason" or
// "status.conditions.0.reason" (see parseSegment).
// Returns a fieldResult with found=false if any segment of the path does not exist.
func getNestedField(src map[string]any, path string) fieldResult {
	var current any = src
	for _, seg := range strings.Split(path, ".") {
		if current == nil {
			return fieldResult{found: false}
		}

		fieldName, index, hasIndex := parseSegment(seg)

		if fieldName == "" {
			// Bare numeric segment: index directly into the current slice.
			val, ok := sliceElem(current, index)
			if !ok {
				return fieldResult{found: false}
			}
			current = val
			continue
		}

		m, ok := current.(map[string]any)
		if !ok {
			return fieldResult{found: false}
		}
		val, ok := m[fieldName]
		if !ok {
			return fieldResult{found: false}
		}
		current = val

		if hasIndex {
			val, ok := sliceElem(current, index)
			if !ok {
				return fieldResult{found: false}
			}
			current = val
		}
	}
	return fieldResult{found: true, value: current}
}

// setNestedField sets a value in dst at the given dot-separated path,
// creating intermediate maps and slices as needed and merging with existing
// ones. It always writes the value (even nil) so that null fields are
// preserved. Array indices, whether written as "conditions[0]" or as a bare
// numeric segment "conditions.0", rebuild a real slice at that key instead
// of using the segment literally as a map key, padding skipped indices with
// nil.
func setNestedField(dst map[string]any, res fieldResult, path string) {
	setSegments(dst, res, strings.Split(path, "."))
}

func setSegments(dst map[string]any, res fieldResult, segments []string) {
	fieldName, index, hasIndex := parseSegment(segments[0])
	rest := segments[1:]

	if fieldName == "" {
		// A bare numeric segment can't be the first segment under a map;
		// there's no field for it to index into.
		return
	}

	if hasIndex {
		setArraySegment(dst, res, fieldName, index, rest)
		return
	}

	// A bare numeric next segment means fieldName holds an array.
	if len(rest) > 0 {
		if nextName, nextIndex, nextHasIndex := parseSegment(rest[0]); nextHasIndex && nextName == "" {
			setArraySegment(dst, res, fieldName, nextIndex, rest[1:])
			return
		}
	}

	if len(rest) == 0 {
		dst[fieldName] = res.value
		return
	}
	child, ok := dst[fieldName].(map[string]any)
	if !ok {
		child = map[string]any{}
		dst[fieldName] = child
	}
	setSegments(child, res, rest)
}

// setArraySegment writes res into dst[fieldName][index] (recursing into the
// remaining segments for the element at index), rebuilding dst[fieldName] as
// a slice and padding skipped indices with nil.
func setArraySegment(dst map[string]any, res fieldResult, fieldName string, index int, rest []string) {
	arr, ok := dst[fieldName].([]any)
	if !ok {
		arr = []any{}
	}
	for len(arr) <= index {
		arr = append(arr, nil)
	}

	if len(rest) == 0 {
		arr[index] = res.value
	} else {
		child, ok := arr[index].(map[string]any)
		if !ok {
			child = map[string]any{}
		}
		setSegments(child, res, rest)
		arr[index] = child
	}
	dst[fieldName] = arr
}
