package daemon

import (
	"sort"
	"wgshift/internal/state"
)

// FR-031: never persist a history of DNS names in session.json or the log.
func (d *Daemon) writeRoutes(id string) error {
	var rows []state.DomainRoute
	d.mu.Lock()
	if d.domains != nil {
		for name, l := range d.domains.leases {
			row := state.DomainRoute{Name: name, Status: "active"}
			if !l.next.IsZero() {
				row.Refresh = state.FormatTime(l.next)
			}
			switch {
			case l.busy:
				row.Status = "refreshing"
			case l.failure != "":
				row.Status = l.failure
			case len(l.expires) == 0:
				row.Status = "pending"
			}
			if len(l.expires) == 0 {
				rows = append(rows, row)
			}
			for ip, end := range l.expires {
				item := row
				item.IP = ip.String()
				if end.IsZero() {
					item.Status = "mapped"
				} else {
					item.Expires = state.FormatTime(end)
				}
				rows = append(rows, item)
			}
		}
	}
	d.mu.Unlock()
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Name == rows[j].Name {
			return rows[i].IP < rows[j].IP
		}
		return rows[i].Name < rows[j].Name
	})
	return state.WriteRoutes(state.RulesDir(d.dataDir, id), rows)
}
