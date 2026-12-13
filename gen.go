package solidcraft

// Refresh the command registry, then generate bindings from that file.
//go:generate make gen-version
//go:generate make gen-commands-json
//go:generate go run ./cmd/gen -schemas commands.json -module github.com/paulvollmer/solidcraft-go
