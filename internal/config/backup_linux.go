package config

import "os"

func publishBackup(tmp, path string) error { return os.Link(tmp, path) }
