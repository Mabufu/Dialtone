// Linux development harness. No actions are executed on the test host.
package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"sync/atomic"
)

var closed = make(chan os.Signal, 1)

func quit() { closed <- os.Interrupt }
func tray(url string, begin func()) error {
	begin()
	fmt.Println(url)
	signal.Notify(closed, os.Interrupt)
	<-closed
	return nil
}
func openDock() (dock, string, error) { return nil, "", offline }
func perform(s Step) error            { fmt.Println("Simulated", s.Kind); return nil }
func browse() (string, error)         { return "", nil }
func fatal(s string)                  { log.Fatal(s) }

// Windows shell icons are unavailable on the development host.
func fileIcon(string) string { return "" }

// Exercise the toggle in browser tests without editing host login settings.
var startupSimulated atomic.Bool

func startup(enabled *bool) (bool, error) {
	if enabled != nil {
		startupSimulated.Store(*enabled)
	}
	return startupSimulated.Load(), nil
}
