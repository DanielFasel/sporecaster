package visualizer

// feature: inspect-project — the page is served on the loopback interface
// only. Port 0 lets the system pick a free port, so these tests never collide
// with a running inspect.

import (
	"net"
	"strings"
	"testing"
)

func TestListensOnLoopback(t *testing.T) {
	l, err := listenLoopback("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if ip := l.Addr().(*net.TCPAddr).IP; !ip.IsLoopback() {
		t.Errorf("bound %s", ip)
	}
}

func TestRefusesEveryOtherAddress(t *testing.T) {
	for _, addr := range []string{":0", "0.0.0.0:0"} {
		l, err := listenLoopback(addr)
		if err == nil {
			l.Close()
			t.Errorf("%q: listened on %s; want a refusal", addr, l.Addr())
			continue
		}
		if !strings.Contains(err.Error(), "loopback address only") {
			t.Errorf("%q: %v", addr, err)
		}
	}
}
