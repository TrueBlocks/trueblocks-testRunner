package main

import "testing"

func TestTakeNoCache(t *testing.T) {
	cases := []struct {
		in, want string
		found    bool
	}{
		{"addrs = 0x1 & fmt = json & no_cache", "addrs = 0x1 & fmt = json", true},
		{"no_cache & addrs = 0x1", "addrs = 0x1", true},
		{"addrs = 0x1 & cache", "addrs = 0x1 & cache", false},
		{"addrs = 0x1 & no_cache_please", "addrs = 0x1 & no_cache_please", false},
	}
	for _, c := range cases {
		got, found := takeNoCache(c.in)
		if got != c.want || found != c.found {
			t.Errorf("takeNoCache(%q) = %q, %v; want %q, %v", c.in, got, found, c.want, c.found)
		}
	}
}
