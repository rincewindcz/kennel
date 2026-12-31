package main

import "testing"

func TestAmbiguous(t *testing.T) {
	saves = map[string]string{}
	registerSave("nes", "Same")
	registerSave("gb", "same")
	registerSave("nes", "Same")
	registerSave("other", "New game")
	registerSave("other", "../bad")
	if len(saves) != 2 || saves["same.srm"] != "" || saves["new game.srm"] != "other\tNew game.srm" {
		t.Fatal(saves)
	}
}
