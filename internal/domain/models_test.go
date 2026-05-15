package domain

import "testing"

func TestNodeTypeFromRaw(t *testing.T) {
	tests := []struct {
		name string
		raw  int
		want NodeType
	}{
		{name: "host", raw: 1, want: NodeTypeHost},
		{name: "switch", raw: 2, want: NodeTypeSwitch},
		{name: "unknown", raw: 99, want: NodeTypeUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NodeTypeFromRaw(tt.raw); got != tt.want {
				t.Fatalf("NodeTypeFromRaw(%d) = %s, want %s", tt.raw, got, tt.want)
			}
		})
	}
}
