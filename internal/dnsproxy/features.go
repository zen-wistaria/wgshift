package dnsproxy

// FR-023. Wildcards apply only below the named suffix, never its apex.
func (r rules) blocks(name string) bool {
	if r.blocked[name] {
		return true
	}
	for i := range len(name) {
		if name[i] == '.' && r.blocked["*"+name[i:]] {
			return true
		}
	}
	return false
}
