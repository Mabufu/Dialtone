package main

import "testing"

func TestBrowseKeepsShortcuts(t *testing.T) {
	const noDereferenceLinks = 0x00100000
	if browseFlags&noDereferenceLinks == 0 {
		t.Fatal("Browse would replace a shortcut with its target and drop its arguments")
	}
}
