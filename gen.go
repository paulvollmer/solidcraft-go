package solidcraft

// Refresh the command registry, then generate bindings from that file.
//go:generate sh -c "solidcraft-cli commands --schemas > commands.json"
//go:generate go run ./cmd/gen -schemas commands.json -module github.com/paulvollmer/solidcraft-go
