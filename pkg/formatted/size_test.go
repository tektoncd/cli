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

import "testing"

func TestByteSize(t *testing.T) {
	tests := []struct {
		name string
		n    int64
		want string
	}{
		{"zero", 0, "-"},
		{"negative", -10, "-"},
		{"bytes", 256, "256 B"},
		{"exact kilobyte", 113 * 1024, "113 KB"},
		{"fractional kilobyte", 4301, "4.2 KB"},
		{"small fractional kilobyte", 1126, "1.1 KB"},
		{"megabyte", 5 * 1024 * 1024, "5 MB"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ByteSize(tt.n); got != tt.want {
				t.Errorf("ByteSize(%d) = %q, want %q", tt.n, got, tt.want)
			}
		})
	}
}
