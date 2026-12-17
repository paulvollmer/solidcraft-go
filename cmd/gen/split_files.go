package main

import (
	"fmt"
	"sort"
	"strings"
)

const sharedFileName = "shared.gen.go"

// renderTypeFiles writes one file per command struct. A helper type used by
// more than one command in the package is written once, to shared.gen.go,
// sorted by type name. Hand-written commands are left out.
func renderTypeFiles(pkg, modulePath string, items []genItem) (map[string]string, error) {
	shared := sharedTypeNames(helperUsers(items))
	out := map[string]string{}
	if len(shared) > 0 {
		src, err := renderSharedFile(pkg, modulePath, items, shared)
		if err != nil {
			return nil, err
		}
		out[sharedFileName] = src
	}

	for _, it := range items {
		if it.structName == "" || it.cmd.HandStruct != "" {
			continue
		}
		fileName, err := commandFileName(it.cmd.ID)
		if err != nil {
			return nil, err
		}
		if _, ok := out[fileName]; ok {
			return nil, fmt.Errorf("file %s/%s is used by more than one command", pkg, fileName)
		}
		out[fileName] = renderCommandFile(pkg, modulePath, it, shared)
	}
	return out, nil
}

func commandFileName(id string) (string, error) {
	_, rest, err := splitID(id)
	if err != nil {
		return "", err
	}
	name := strings.NewReplacer(".", "_", "-", "_").Replace(rest)
	fileName := name + ".gen.go"
	if name == "" || fileName == sharedFileName {
		return "", fmt.Errorf("command id %q has no file name", id)
	}
	return fileName, nil
}

func renderCommandFile(pkg, modulePath string, it genItem, shared map[string]bool) string {
	var b strings.Builder
	writeFileHeader(&b, pkg, modulePath, commandNeedsExpr(it.cmd.Params, shared))
	written := make(map[string]bool, len(shared))
	for name := range shared {
		written[name] = true
	}
	writeAliases(&b, it.cmd.Params, written)
	writeRefStructs(&b, it.cmd.Params, written)
	writeStruct(&b, it.structName, it.cmd, written)
	return b.String()
}

func renderSharedFile(pkg, modulePath string, items []genItem, shared map[string]bool) (string, error) {
	blocks := map[string]string{}
	for _, it := range items {
		if it.structName == "" || it.cmd.HandStruct != "" {
			continue
		}
		collectSharedBlocks(it.cmd.ID, it.cmd.Params, shared, blocks)
	}
	if len(blocks) != len(shared) {
		return "", fmt.Errorf("package %s: %d shared types, emitted %d", pkg, len(shared), len(blocks))
	}

	names := make([]string, 0, len(blocks))
	for name := range blocks {
		names = append(names, name)
	}
	sort.Strings(names)

	var b strings.Builder
	writeFileHeader(&b, pkg, modulePath, sharedNeedsExpr(items, shared))
	for _, name := range names {
		b.WriteString(blocks[name])
	}
	return b.String(), nil
}

func collectSharedBlocks(id string, params []genParam, shared map[string]bool, blocks map[string]string) {
	for i := range params {
		p := &params[i]
		if p.Enum != nil {
			typeName := baseTypeName(p.GoType)
			if shared[typeName] && blocks[typeName] == "" {
				blocks[typeName] = enumSource(typeName, id, *p)
			}
		}
		if p.Alias != nil && shared[p.Alias.Name] && blocks[p.Alias.Name] == "" {
			blocks[p.Alias.Name] = aliasSource(*p)
		}
		if p.Struct == nil {
			continue
		}
		nestedID := p.Struct.ForID
		if nestedID == "" {
			nestedID = p.Struct.Name
		}
		collectSharedBlocks(nestedID, p.Struct.Fields, shared, blocks)
		if shared[p.Struct.Name] && blocks[p.Struct.Name] == "" {
			blocks[p.Struct.Name] = objectStructSource(p.Struct)
		}
	}
}

func enumSource(typeName, id string, p genParam) string {
	var b strings.Builder
	writeEnum(&b, typeName, id, p)
	return b.String()
}

func aliasSource(p genParam) string {
	var b strings.Builder
	written := map[string]bool{}
	writeAliases(&b, []genParam{p}, written)
	return b.String()
}

func objectStructSource(st *genStruct) string {
	var b strings.Builder
	writeObjectStructBody(&b, st)
	return b.String()
}

// helperUsers maps a helper type name to the command ids whose trees name it.
// The command struct itself is not a helper.
func helperUsers(items []genItem) map[string]map[string]bool {
	users := map[string]map[string]bool{}
	var walk func(id string, params []genParam)
	walk = func(id string, params []genParam) {
		for i := range params {
			p := &params[i]
			if p.Struct != nil {
				addHelperUser(users, p.Struct.Name, id)
				walk(id, p.Struct.Fields)
			}
			if p.Alias != nil {
				addHelperUser(users, p.Alias.Name, id)
			}
			if p.Enum != nil {
				addHelperUser(users, baseTypeName(p.GoType), id)
			}
		}
	}
	for _, it := range items {
		if it.structName == "" || it.cmd.HandStruct != "" {
			continue
		}
		walk(it.cmd.ID, it.cmd.Params)
	}
	return users
}

func addHelperUser(users map[string]map[string]bool, name, id string) {
	if name == "" || strings.Contains(name, ".") {
		return
	}
	if users[name] == nil {
		users[name] = map[string]bool{}
	}
	users[name][id] = true
}

func sharedTypeNames(users map[string]map[string]bool) map[string]bool {
	shared := map[string]bool{}
	for name, ids := range users {
		if len(ids) > 1 {
			shared[name] = true
		}
	}
	return shared
}

// commandNeedsExpr reports whether this command file names an expr type.
// A shared helper's fields live in shared.gen.go, so they do not count.
func commandNeedsExpr(params []genParam, shared map[string]bool) bool {
	for i := range params {
		p := &params[i]
		if p.Struct != nil && !shared[p.Struct.Name] && commandNeedsExpr(p.Struct.Fields, shared) {
			return true
		}
		if p.Struct != nil && shared[p.Struct.Name] {
			continue
		}
		if p.Alias != nil && shared[p.Alias.Name] {
			continue
		}
		if p.Expr || strings.Contains(p.GoType, "expr.") {
			return true
		}
	}
	return false
}

func sharedNeedsExpr(items []genItem, shared map[string]bool) bool {
	var walk func([]genParam) bool
	walk = func(params []genParam) bool {
		for i := range params {
			p := &params[i]
			if p.Alias != nil && shared[p.Alias.Name] && strings.Contains(p.Alias.Underlying, "expr.") {
				return true
			}
			if p.Struct != nil {
				if shared[p.Struct.Name] && paramsUseExpr(p.Struct.Fields) {
					return true
				}
				if walk(p.Struct.Fields) {
					return true
				}
			}
		}
		return false
	}
	for _, it := range items {
		if it.structName == "" || it.cmd.HandStruct != "" {
			continue
		}
		if walk(it.cmd.Params) {
			return true
		}
	}
	return false
}
