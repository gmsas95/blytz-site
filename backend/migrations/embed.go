package migrations

import (
	"embed"
	"sort"
)

//go:embed *.sql
var files embed.FS

func Names() []string {
	entries, err := files.ReadDir(".")
	if err != nil {
		panic(err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names
}

func SQL(name string) string {
	content, err := files.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return string(content)
}

func Initial() string {
	return SQL("001_initial.sql")
}
