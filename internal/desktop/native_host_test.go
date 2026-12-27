package desktop

import "testing"

func TestNativeMessagingInvocation(t *testing.T) {
	tests := []struct {
		args []string
		want bool
	}{
		{args: []string{"chrome-extension://abcdef/"}, want: true},
		{args: []string{"--parent-window=0", "CHROME-EXTENSION://abcdef/"}, want: true},
		{args: []string{"--native-messaging"}, want: true},
		{args: []string{"mytools://tool/vocab?action=add&word=apple"}, want: false},
		{args: nil, want: false},
	}
	for _, tt := range tests {
		if got := IsNativeMessaging(tt.args); got != tt.want {
			t.Fatalf("IsNativeMessaging(%q) = %v, want %v", tt.args, got, tt.want)
		}
	}
}
