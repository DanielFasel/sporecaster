package main

// feature: inspect-project — the page is served on the loopback interface
// only.

import (
	"net"
	"testing"
)

func TestInspectListensOnLoopbackOnly(t *testing.T) {
	host, _, err := net.SplitHostPort(inspectAddr)
	if err != nil {
		t.Fatal(err)
	}
	if host != "localhost" && !net.ParseIP(host).IsLoopback() {
		t.Errorf("inspect listens on %q; want a loopback host, so the network cannot read the project's structure", inspectAddr)
	}
}
