package main

import (
	"strings"
	"testing"
)

func TestParseRegistryKeepsOutput(t *testing.T) {
	raw := []byte(`[{
		"id": "sketch.finish",
		"label": "Finish Sketch",
		"icon": "finish",
		"panel": "FINISH SKETCH",
		"tab": "SKETCH",
		"enabled": false,
		"disabled_reason": "no sketch is being edited",
		"shortcut": null,
		"state": {"checked": null, "pressed": false},
		"planned": "4816",
		"params": "restore_marker?: bool",
		"input": {
			"$schema": "https://json-schema.org/draft/2020-12/schema",
			"title": "ExitParams",
			"type": "object",
			"properties": {}
		},
		"output": {
			"$schema": "https://json-schema.org/draft/2020-12/schema",
			"title": "FinishResult",
			"description": "Finish keeps the model reply."
		}
	}]`)

	docs, err := parseRegistry(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 1 {
		t.Fatalf("got %d commands", len(docs))
	}
	doc := docs[0]
	if doc.ID != "sketch.finish" || doc.Label != "Finish Sketch" || doc.Icon != "finish" {
		t.Fatalf("identity: %+v", doc)
	}
	if doc.Panel != "FINISH SKETCH" || doc.Tab != "SKETCH" || doc.Enabled {
		t.Fatalf("placement: %+v", doc)
	}
	if doc.DisabledReason == nil || *doc.DisabledReason != "no sketch is being edited" {
		t.Fatalf("disabled_reason: %v", doc.DisabledReason)
	}
	if doc.Shortcut != nil || doc.State == nil || doc.State.Checked != nil || doc.State.Pressed {
		t.Fatalf("state: shortcut=%v state=%+v", doc.Shortcut, doc.State)
	}
	if doc.Planned != "4816" || string(doc.Params) != `"restore_marker?: bool"` {
		t.Fatalf("planned=%q params=%s", doc.Planned, doc.Params)
	}
	if doc.Input == nil || doc.Input.Schema == "" || doc.Input.Title != "ExitParams" {
		t.Fatalf("input: %+v", doc.Input)
	}
	if doc.Output == nil || doc.Output.Title != "FinishResult" || !strings.Contains(doc.Output.Description, "model reply") {
		t.Fatalf("output: %+v", doc.Output)
	}

	cmds, err := parseCommands(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(cmds) != 1 || !cmds[0].NoParams || cmds[0].MapParams {
		t.Fatalf("lowered: %+v", cmds)
	}
}

func TestParseRegistryWrapped(t *testing.T) {
	raw := []byte(`{"commands":[{"id":"solid.box","label":"Box","params":{"w":{"type":"number","required":true}}}]}`)
	docs, err := parseRegistry(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(docs) != 1 || docs[0].ID != "solid.box" || docs[0].Input != nil || docs[0].Output != nil {
		t.Fatalf("wrapped: %+v", docs)
	}

	cmds, err := parseCommands(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(cmds) != 1 || len(cmds[0].Params) != 1 || cmds[0].Params[0].GoType != "any" || !cmds[0].Params[0].Required {
		t.Fatalf("lowered legacy: %+v", cmds)
	}
}
