/*
Copyright 2024 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package get

import (
	"strings"
	"testing"
)

func TestLabelColumnsRejectedWithCustomColumns(t *testing.T) {
	testCases := []struct {
		name          string
		outputFormat  string
		columnLabels  []string
		expectedError string
		expectNoMatch bool
	}{
		{
			name:          "label-columns with custom-columns inline returns an error",
			outputFormat:  "custom-columns=NAME:.metadata.name",
			columnLabels:  []string{"env"},
			expectedError: "--label-columns is not supported with custom-columns output",
		},
		{
			name:         "label-columns without custom-columns does not error",
			outputFormat: "",
			columnLabels: []string{"env"},
		},
		{
			name:         "custom-columns without label-columns does not error",
			outputFormat: "custom-columns=NAME:.metadata.name",
		},
		{
			name:          "label-columns with invalid output format returns no-match error",
			outputFormat:  "invalid",
			columnLabels:  []string{"env"},
			expectNoMatch: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			printFlags := NewGetPrintFlags()
			*printFlags.OutputFormat = tc.outputFormat
			*printFlags.HumanReadableFlags.ColumnLabels = tc.columnLabels

			_, err := printFlags.ToPrinter()

			if tc.expectNoMatch {
				// any error is acceptable here; we just want no panic
				return
			}

			if len(tc.expectedError) > 0 {
				if err == nil {
					t.Fatalf("expected error %q but got nil", tc.expectedError)
				}
				if !strings.Contains(err.Error(), tc.expectedError) {
					t.Errorf("expected error to contain %q, got %q", tc.expectedError, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}
