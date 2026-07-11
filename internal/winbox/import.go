package winbox

import (
	"fmt"
	"strings"

	"github.com/qwe7002/mikrotik-mcp/internal/config"
)

// Profile converts a WinBox address into a mikrotik-mcp connection profile with
// the given name. The RouterOS API port is left at its default: WinBox's port
// (8291) drives the WinBox protocol, not the binary API, so it is not carried
// over.
func (a Address) Profile(name string) config.Profile {
	return config.Profile{
		Name:     name,
		Host:     a.Host,
		User:     a.Login,
		Password: a.Password,
	}
}

// ImportResult summarises what Import did, for reporting to the user.
type ImportResult struct {
	Added   []string
	Updated []string
	Skipped []string // "<name>: <reason>"
}

// Import merges WinBox addresses into cfg as profiles. Entries missing a host
// or login are skipped. When a profile name already exists, the entry is
// updated if overwrite is true, otherwise skipped. Duplicate names produced by
// distinct entries are de-conflicted with a numeric suffix.
func Import(cfg *config.Config, addrs []Address, overwrite bool) ImportResult {
	var res ImportResult
	used := map[string]bool{}
	for _, p := range cfg.Profiles {
		used[strings.ToLower(p.Name)] = true
	}

	for _, a := range addrs {
		if strings.TrimSpace(a.Host) == "" || strings.TrimSpace(a.Login) == "" {
			label := a.DisplayName()
			if label == "" {
				label = "(unnamed)"
			}
			res.Skipped = append(res.Skipped, fmt.Sprintf("%s: missing host or login", label))
			continue
		}

		base := sanitizeName(a.DisplayName())
		if base == "" {
			base = sanitizeName(a.Host)
		}
		if base == "" {
			base = "winbox"
		}

		// If the exact name already exists, either overwrite it or skip.
		if _, exists := cfg.Get(base); exists {
			if !overwrite {
				res.Skipped = append(res.Skipped, fmt.Sprintf("%s: profile already exists", base))
				continue
			}
			cfg.Upsert(a.Profile(base))
			res.Updated = append(res.Updated, base)
			continue
		}

		// New name; de-conflict against names claimed earlier in this run.
		name := uniqueName(base, used)
		used[strings.ToLower(name)] = true
		cfg.Upsert(a.Profile(name))
		res.Added = append(res.Added, name)
	}
	return res
}

// sanitizeName trims and collapses whitespace so a WinBox display name is a
// tidy profile name.
func sanitizeName(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func uniqueName(base string, used map[string]bool) string {
	if !used[strings.ToLower(base)] {
		return base
	}
	for i := 2; ; i++ {
		cand := fmt.Sprintf("%s-%d", base, i)
		if !used[strings.ToLower(cand)] {
			return cand
		}
	}
}
