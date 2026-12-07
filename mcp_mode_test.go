package main

import "testing"

func TestIsMCPMode(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want bool
	}{
		{name: "empty", args: nil, want: false},
		{name: "mcp flag", args: []string{"--mcp"}, want: true},
		{name: "other flag", args: []string{"--debug"}, want: false},
		{name: "mcp after other arg", args: []string{"--debug", "--mcp"}, want: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := isMCPMode(tc.args); got != tc.want {
				t.Fatalf("isMCPMode(%v) = %v, want %v", tc.args, got, tc.want)
			}
		})
	}
}
