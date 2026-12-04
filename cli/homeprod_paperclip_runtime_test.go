package main

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestPaperclipSeccompKeepsMobyDenyAndOnlyAddsSandboxRules(t *testing.T) {
	patched, err := paperclipSeccompProfile()
	if err != nil {
		t.Fatal(err)
	}
	var base, got map[string]any
	if err := json.Unmarshal(paperclipDefaultSeccomp, &base); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(patched, &got); err != nil {
		t.Fatal(err)
	}
	rules := base["syscalls"].([]any)
	all := got["syscalls"].([]any)
	if got["defaultAction"] != "SCMP_ACT_ERRNO" || len(all) != len(rules)+2 || !reflect.DeepEqual(all[:len(rules)], rules) {
		t.Fatal("o perfil mudou as restrições padrão do Docker")
	}
	var exceptions []any
	if err := json.Unmarshal([]byte(`[
	  {"names":["clone","unshare"],"action":"SCMP_ACT_ALLOW","args":[{"index":0,"value":268435456,"valueTwo":268435456,"op":"SCMP_CMP_MASKED_EQ"}]},
	  {"names":["mount","umount2","pivot_root"],"action":"SCMP_ACT_ALLOW"}
	]`), &exceptions); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(all[len(rules):], exceptions) {
		t.Fatalf("exceções inesperadas: %#v", all[len(rules):])
	}
}
