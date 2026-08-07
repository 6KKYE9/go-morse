package main

import "testing"

func TestEncode(t *testing.T) {
	got := encode("SOS")
	if got != "... --- ..." {
		t.Errorf("期望 ... --- ..., 得到 %q", got)
	}
}

func TestDecode(t *testing.T) {
	got := decode("... --- ...")
	if got != "SOS" {
		t.Errorf("期望 SOS, 得到 %q", got)
	}
}

func TestRoundTrip(t *testing.T) {
	src := "HELLO WORLD"
	if decode(encode(src)) != src {
		t.Errorf("编解码往返不一致")
	}
}

func TestWordSep(t *testing.T) {
	got := encode("A B")
	if got != ".- / -..." {
		t.Errorf("词分隔期望 .- / -..., 得到 %q", got)
	}
}
