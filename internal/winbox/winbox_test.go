package winbox

import (
	"bytes"
	"encoding/binary"
	"testing"
)

// stringField encodes a 3-byte code + string type + 1-byte length + bytes.
func stringField(code int, val string) []byte {
	b := []byte{byte(code), byte(code >> 8), byte(code >> 16), typeString, byte(len(val))}
	return append(b, []byte(val)...)
}

// dwordField encodes a 3-byte code + dword type + 4 payload bytes.
func dwordField(code int, v uint32) []byte {
	b := []byte{byte(code), byte(code >> 8), byte(code >> 16), typeDWord, 0, 0, 0, 0}
	binary.LittleEndian.PutUint32(b[4:], v)
	return b
}

// block wraps field bytes with the M2 marker and a preceding block_size.
func block(fields ...[]byte) []byte {
	var body bytes.Buffer
	body.Write(m2Marker)
	for _, f := range fields {
		body.Write(f)
	}
	var out bytes.Buffer
	size := make([]byte, 4)
	binary.LittleEndian.PutUint32(size, uint32(body.Len()))
	out.Write(size)
	out.Write(body.Bytes())
	return out.Bytes()
}

func cdb(blocks ...[]byte) []byte {
	var out bytes.Buffer
	out.Write(signature)
	for _, b := range blocks {
		out.Write(b)
	}
	return out.Bytes()
}

func TestParseTwoEntries(t *testing.T) {
	data := cdb(
		block(
			stringField(fieldSession, "home-router"),
			stringField(fieldHost, "192.168.88.1:8291"),
			stringField(fieldLogin, "admin"),
			stringField(fieldPassword, "s3cr3t"),
			dwordField(99, 12345), // an unrelated dword field, must be skipped
		),
		block(
			stringField(fieldHost, "10.0.0.1"),
			stringField(fieldLogin, "root"),
			stringField(fieldPassword, ""),
			stringField(fieldNote, "core"),
		),
	)

	addrs, err := Parse(data)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(addrs) != 2 {
		t.Fatalf("expected 2 addresses, got %d: %+v", len(addrs), addrs)
	}

	a := addrs[0]
	if a.Host != "192.168.88.1" || a.WinboxPort != 8291 {
		t.Fatalf("host/port mismatch: %q %d", a.Host, a.WinboxPort)
	}
	if a.Login != "admin" || a.Password != "s3cr3t" || a.Session != "home-router" {
		t.Fatalf("field mismatch: %+v", a)
	}
	if got := a.DisplayName(); got != "home-router" {
		t.Fatalf("display name = %q", got)
	}

	b := addrs[1]
	if b.Host != "10.0.0.1" || b.Login != "root" || b.Password != "" || b.Note != "core" {
		t.Fatalf("second entry mismatch: %+v", b)
	}
	if got := b.DisplayName(); got != "core" { // falls back to note
		t.Fatalf("display name = %q", got)
	}
}

func TestParseBadSignature(t *testing.T) {
	if _, err := Parse([]byte("not a cdb file at all")); err == nil {
		t.Fatal("expected error on bad signature")
	}
}

func TestParseUnknownTypeStopsBlockNotFile(t *testing.T) {
	// A block whose second field has an unknown type: the first field should
	// still be captured, and a following well-formed block must still parse.
	bad := block(
		stringField(fieldHost, "1.2.3.4"),
		[]byte{byte(fieldLogin), 0, 0, 0x7f}, // unknown type 0x7f, no payload we can size
		stringField(fieldLogin, "ignored-after-desync"),
	)
	good := block(
		stringField(fieldHost, "5.6.7.8"),
		stringField(fieldLogin, "ok"),
	)
	addrs, err := Parse(cdb(bad, good))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(addrs) != 2 {
		t.Fatalf("expected 2 addresses, got %d: %+v", len(addrs), addrs)
	}
	if addrs[0].Host != "1.2.3.4" || addrs[0].Login != "" {
		t.Fatalf("partial block should keep pre-desync fields only: %+v", addrs[0])
	}
	if addrs[1].Host != "5.6.7.8" || addrs[1].Login != "ok" {
		t.Fatalf("block after desync should parse: %+v", addrs[1])
	}
}

func TestSplitHostPort(t *testing.T) {
	cases := []struct {
		in   string
		host string
		port int
	}{
		{"192.168.88.1:8291", "192.168.88.1", 8291},
		{"192.168.88.1", "192.168.88.1", 0},
		{"[fe80::1]:8291", "fe80::1", 8291},
		{"fe80::1", "fe80::1", 0},
		{"  host.example  ", "host.example", 0},
		{"", "", 0},
	}
	for _, c := range cases {
		h, p := splitHostPort(c.in)
		if h != c.host || p != c.port {
			t.Fatalf("splitHostPort(%q) = %q,%d want %q,%d", c.in, h, p, c.host, c.port)
		}
	}
}
