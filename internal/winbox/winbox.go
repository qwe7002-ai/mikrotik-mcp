// Package winbox reads the WinBox "Addresses.cdb" address book so saved
// RouterOS connections (host, login, password) can be imported as mikrotik-mcp
// profiles instead of being retyped by hand.
//
// The .cdb file is an undocumented MikroTik binary blob. The layout parsed here
// is the classic, unencrypted address book written by WinBox 3.x, reverse
// engineered by the community:
//
//	signature  : 0x0d 0xf0 0x1d 0xc0                (4 bytes, file header)
//	then repeated records, each:
//	  block_size : uint32 little-endian             (bytes from the M2 marker on)
//	  M2 marker  : 0x4d 0x32 ("M2")                 (2 bytes)
//	  fields...  : until block_size bytes consumed
//
// Every field is: a 3-byte little-endian code, a 1-byte type, then a
// type-dependent payload:
//
//	0x00 bool false (no payload)   0x01 bool true (no payload)
//	0x08 dword      (4 bytes)      0x09 byte      (1 byte)
//	0x21 string     (1-byte length + UTF-8 bytes)
//	0x88 array      (uint16 count + count*4 bytes)
//
// Field codes we care about: 1=host, 2=login, 3=password, 4=note, 6=session
// (the saved connection's display name), 8=group.
package winbox

import (
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

// File header and per-record markers.
var (
	signature = []byte{0x0d, 0xf0, 0x1d, 0xc0}
	m2Marker  = []byte{0x4d, 0x32}
)

// MikroTik binary field type codes.
const (
	typeBoolFalse = 0x00
	typeBoolTrue  = 0x01
	typeDWord     = 0x08
	typeByte      = 0x09
	typeString    = 0x21
	typeArray     = 0x88
)

// Address book field codes (the 3-byte record code, low byte).
const (
	fieldHost     = 1
	fieldLogin    = 2
	fieldPassword = 3
	fieldNote     = 4
	fieldSession  = 6
	fieldGroup    = 8
)

// Address is one saved WinBox connection.
type Address struct {
	// Host is the address with any trailing WinBox port stripped off.
	Host string
	// WinboxPort is the port from the address field (WinBox's 8291, not the
	// RouterOS API port). Retained for reference; it is not the API port.
	WinboxPort int
	Login      string
	Password   string
	Note       string
	// Session is WinBox's display name for the saved entry, if any.
	Session string
	Group   string
}

// empty reports whether the entry carries no connection-relevant fields.
func (a Address) empty() bool {
	return a.Host == "" && a.Login == "" && a.Password == "" && a.Session == "" && a.Note == ""
}

// DisplayName returns the best human-readable name for the entry: the WinBox
// session name, falling back to the note, then the host.
func (a Address) DisplayName() string {
	for _, s := range []string{a.Session, a.Note, a.Host} {
		if s = strings.TrimSpace(s); s != "" {
			return s
		}
	}
	return ""
}

// ParseFile reads and parses an Addresses.cdb file at path.
func ParseFile(path string) ([]Address, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	addrs, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return addrs, nil
}

// Parse decodes the raw bytes of an Addresses.cdb file into address entries.
func Parse(data []byte) ([]Address, error) {
	if len(data) < len(signature) || string(data[:len(signature)]) != string(signature) {
		return nil, fmt.Errorf("bad signature: not a WinBox Addresses.cdb file")
	}
	ptr := len(signature)
	var out []Address
	for ptr+4 <= len(data) {
		blockSize := int(binary.LittleEndian.Uint32(data[ptr : ptr+4]))
		ptr += 4
		blockStart := ptr // position of the M2 marker
		end := blockStart + blockSize
		if blockSize < len(m2Marker) || end > len(data) {
			return out, fmt.Errorf("truncated block at offset %d", blockStart)
		}
		if string(data[ptr:ptr+len(m2Marker)]) != string(m2Marker) {
			return out, fmt.Errorf("bad block marker at offset %d", ptr)
		}
		addr, _ := parseBlock(data[ptr+len(m2Marker) : end])
		// Keep any block that yielded a usable entry, even if a later field in
		// it desynced (parseBlock returns what it gathered before the error).
		if !addr.empty() {
			out = append(out, addr)
		}
		// Even if a block is malformed, block_size lets us skip to the next one.
		ptr = end
	}
	return out, nil
}

// parseBlock decodes the field records of a single block (the bytes after the
// M2 marker up to block_size). A desync inside the block stops that block only.
func parseBlock(b []byte) (Address, error) {
	var a Address
	p := 0
	for p+4 <= len(b) {
		code := int(b[p]) | int(b[p+1])<<8 | int(b[p+2])<<16
		typ := b[p+3]
		p += 4
		switch typ {
		case typeBoolFalse, typeBoolTrue:
			// no payload
		case typeByte:
			p++
		case typeDWord:
			p += 4
		case typeArray:
			if p+2 > len(b) {
				return a, fmt.Errorf("truncated array length")
			}
			n := int(binary.LittleEndian.Uint16(b[p : p+2]))
			p += 2 + n*4
		case typeString:
			if p+1 > len(b) {
				return a, fmt.Errorf("truncated string length")
			}
			n := int(b[p])
			p++
			if p+n > len(b) {
				return a, fmt.Errorf("truncated string body")
			}
			val := string(b[p : p+n])
			p += n
			assignField(&a, code&0xff, val)
		default:
			// Unknown type: we cannot know its payload length, so stop here to
			// avoid desyncing. Return what was gathered so far in this block.
			return a, fmt.Errorf("unknown field type 0x%02x", typ)
		}
	}
	return a, nil
}

func assignField(a *Address, code int, val string) {
	switch code {
	case fieldHost:
		host, port := splitHostPort(val)
		a.Host = host
		a.WinboxPort = port
	case fieldLogin:
		a.Login = val
	case fieldPassword:
		a.Password = val
	case fieldNote:
		a.Note = val
	case fieldSession:
		a.Session = val
	case fieldGroup:
		a.Group = val
	}
}

// splitHostPort separates an "host:port" address, tolerating bare hosts and
// IPv6 literals. On any parse failure the whole value is treated as the host.
func splitHostPort(addr string) (host string, port int) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "", 0
	}
	if h, p, err := net.SplitHostPort(addr); err == nil {
		if n, err := strconv.Atoi(p); err == nil {
			return h, n
		}
		return h, 0
	}
	return addr, 0
}

// DefaultPaths returns the likely locations of Addresses.cdb for the current
// user and OS, in preference order. Missing files are not filtered out.
func DefaultPaths() []string {
	var paths []string
	seen := map[string]bool{}
	add := func(p string) {
		if p == "" || seen[p] {
			return
		}
		seen[p] = true
		paths = append(paths, p)
	}

	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		if appData := os.Getenv("APPDATA"); appData != "" {
			add(filepath.Join(appData, "Mikrotik", "Winbox", "Addresses.cdb"))
			add(filepath.Join(appData, "Mikrotik", "Winbox", "Addresses.cdb.bak"))
		}
	default:
		// WinBox under Wine, or WinBox for Linux/macOS bundles.
		if home != "" {
			add(filepath.Join(home, ".wine", "drive_c", "users", currentUser(),
				"AppData", "Roaming", "Mikrotik", "Winbox", "Addresses.cdb"))
			add(filepath.Join(home, ".local", "share", "MikroTik", "WinBox", "Addresses.cdb"))
			add(filepath.Join(home, ".local", "share", "Mikrotik", "Winbox", "Addresses.cdb"))
		}
	}
	if home != "" {
		add(filepath.Join(home, "Addresses.cdb"))
	}
	return paths
}

func currentUser() string {
	if u := os.Getenv("USER"); u != "" {
		return u
	}
	return "root"
}

// FindDefault returns the first existing path from DefaultPaths, or "" if none
// exist.
func FindDefault() string {
	for _, p := range DefaultPaths() {
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
			return p
		}
	}
	return ""
}
