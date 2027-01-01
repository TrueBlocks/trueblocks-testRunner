package main

import "testing"

func TestTakeTestCache(t *testing.T) {
	cases := []struct {
		in, want, found string
	}{
		{"addrs = 0x1 & fmt = json & cache_read_off", "addrs = 0x1 & fmt = json", "cache_read_off"},
		{"cache_read_off & addrs = 0x1", "addrs = 0x1", "cache_read_off"},
		{"addrs = 0x1 & cache_read_off & cache", "addrs = 0x1 & cache", "cache_read_off"},
		{"addrs = 0x1 & cache", "addrs = 0x1 & cache", ""},
		{"addrs = 0x1 & cache_read_off_please", "addrs = 0x1 & cache_read_off_please", ""},
		{"addrs = 0x1 & no_cache", "addrs = 0x1 & no_cache", ""},
	}
	for _, c := range cases {
		got, found := takeTestCache(c.in)
		if got != c.want || found != c.found {
			t.Errorf("takeTestCache(%q) = %q, %q; want %q, %q", c.in, got, found, c.want, c.found)
		}
	}
}
