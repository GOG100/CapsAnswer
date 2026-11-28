package main

import (
	"reflect"
	"testing"
)

func TestParseReply(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want []int
	}{
		{
			name: "plain json single",
			raw:  `{"found": true, "answers": [2]}`,
			want: []int{2},
		},
		{
			name: "markdown fenced multi",
			raw:  "```json\n{\"found\": true, \"answers\": [1, 3, 4]}\n```",
			want: []int{1, 3, 4},
		},
		{
			name: "not found",
			raw:  `{"found": false, "answers": []}`,
			want: nil,
		},
		{
			name: "filters out of range indices",
			raw:  `{"found": true, "answers": [-1, 0, 2, 10, 4]}`,
			want: []int{2, 4},
		},
		{
			name: "caps max answers at 9",
			raw:  `{"found": true, "answers": [1, 2, 3, 4, 5, 6, 7, 8, 9, 1, 2]}`,
			want: []int{1, 2, 3, 4, 5, 6, 7, 8, 9},
		},
		{
			name: "embedded object in prose",
			raw:  `Here is the answer: {"found": true, "answers": [3]} hope that helps.`,
			want: []int{3},
		},
		{
			name: "invalid json",
			raw:  `not json at all`,
			want: nil,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := parseReply(tc.raw)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("parseReply(%q) = %v, want %v", tc.raw, got, tc.want)
			}
		})
	}
}

func TestValidateBaseURL(t *testing.T) {
	valid := []string{
		"https://generativelanguage.googleapis.com/v1beta/openai",
		"https://api.openai.com/v1",
		"http://localhost:11434/v1",
		"http://127.0.0.1:8080/v1",
		"http://[::1]:8080/v1",
	}
	for _, u := range valid {
		if err := validateBaseURL(u); err != nil {
			t.Errorf("validateBaseURL(%q) unexpected error: %v", u, err)
		}
	}

	invalid := []string{
		"http://example.com/v1",
		"ftp://example.com/v1",
		"https://",
		"not-a-url",
	}
	for _, u := range invalid {
		if err := validateBaseURL(u); err == nil {
			t.Errorf("validateBaseURL(%q) expected error, got nil", u)
		}
	}
}
