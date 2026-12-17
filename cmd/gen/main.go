package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	modulePath := flag.String("module", "github.com/paulvollmer/solidcraft-go", "module path used in generated imports")
	schemasPath := flag.String("schemas", "commands.json", "JSON from `solidcraft-cli commands --schemas`")
	commandsDir := flag.String("commands-dir", "commands", "directory of per-group param packages, relative to the module root")
	methodsDir := flag.String("methods-dir", "design", "directory for design_<group>.gen.go method files")
	prefix := flag.String("prefix", "", "optional command filter prefix (e.g. 'solid.' or 'sketch.')")
	flag.Parse()

	raw, errReadSchemasFile := os.ReadFile(*schemasPath)
	if errReadSchemasFile != nil {
		log.Fatalf("read schemas %s: %v", *schemasPath, errReadSchemasFile)
	}

	commands, errParseCommands := parseCommands(raw)
	if errParseCommands != nil {
		log.Fatalf("parse schemas: %v", errParseCommands)
	}

	importBase, errImportBase := importBaseFor(*modulePath, *commandsDir)
	if errImportBase != nil {
		log.Fatal(errImportBase)
	}

	files, errGenerate := generate(commands, *prefix, *modulePath, importBase)
	if errGenerate != nil {
		log.Fatal(errGenerate)
	}

	errWriteGenerated := writeGenerated(*commandsDir, *methodsDir, files)
	if errWriteGenerated != nil {
		log.Fatal(errWriteGenerated)
	}

	if *prefix == "" {
		if err := removeStale(*commandsDir, *methodsDir, files); err != nil {
			log.Fatal(err)
		}
	}

	fmt.Printf("Generated %d command packages and %d method files\n", len(files.TypeFiles), len(files.Methods))
}
