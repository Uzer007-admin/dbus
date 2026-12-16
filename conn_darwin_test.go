package dbus

import "testing"

func TestSystemBusPlatformAddressDarwin(t *testing.T) {
	for _, tt := range []struct{ socket, want string }{
		{"", defaultSystemBusAddress},
		{"/tmp/test-bus", "unix:path=/tmp/test-bus"},
	} {
		t.Setenv("DBUS_LAUNCHD_SESSION_BUS_SOCKET", tt.socket)
		got, err := getSystemBusPlatformAddress()
		if err != nil || got != tt.want {
			t.Fatalf("socket %q: got %q, %v; want %q", tt.socket, got, err, tt.want)
		}
	}
}
