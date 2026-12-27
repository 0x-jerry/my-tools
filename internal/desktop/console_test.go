package desktop

import "testing"

func TestLaunchedByLink(t *testing.T) {
	tests := []struct {
		args []string
		want bool
	}{
		{args: []string{"mytools://tool/vocab?action=add&word=apple"}, want: true},
		{args: []string{"--flag", "MYTOOLS://tool/vocab?action=add&word=apple"}, want: true},
		{args: []string{"--flag"}, want: false},
		{args: nil, want: false},
	}
	for _, tt := range tests {
		if got := launchedByLink(tt.args); got != tt.want {
			t.Fatalf("launchedByLink(%q) = %v, want %v", tt.args, got, tt.want)
		}
	}
}
