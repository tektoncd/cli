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
	"strconv"
	"strings"
)

var byteSizeUnits = []string{"KB", "MB", "GB", "TB", "PB"}

// ByteSize renders n bytes as a short human-readable string (e.g. "256 B",
// "4.2 KB", "113 KB"). It returns "-" for n <= 0, matching how table columns
// display an unknown or absent size.
func ByteSize(n int64) string {
	if n <= 0 {
		return "-"
	}
	const unit = 1024
	if n < unit {
		return strconv.FormatInt(n, 10) + " B"
	}

	div, exp := int64(unit), 0
	for next := n / unit; next >= unit && exp < len(byteSizeUnits)-1; next /= unit {
		div *= unit
		exp++
	}

	value := strconv.FormatFloat(float64(n)/float64(div), 'f', 1, 64)
	value = strings.TrimSuffix(value, ".0")
	return value + " " + byteSizeUnits[exp]
}
