package main

import "testing"

func TestCaptureModeFlagsDefaultToLegacy(t *testing.T) {
	tests := []struct {
		name       string
		flagLookup func(string) string
	}{
		{
			name: "tape run",
			flagLookup: func(name string) string {
				flag := rootCmd.Flags().Lookup(name)
				if flag == nil {
					return ""
				}
				return flag.DefValue
			},
		},
		{
			name: "serve",
			flagLookup: func(name string) string {
				flag := serveCmd.Flags().Lookup(name)
				if flag == nil {
					return ""
				}
				return flag.DefValue
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.flagLookup("capture-mode"); got != string(captureModeLegacy) {
				t.Fatalf("want default %q, got %q", captureModeLegacy, got)
			}
		})
	}
}
