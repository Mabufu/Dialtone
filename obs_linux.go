package main

import "errors"

// The Linux editor harness supports session-only connections.
func sealOBS([]byte) ([]byte, error)   { return nil, errors.New("DPAPI requires Windows") }
func unsealOBS([]byte) ([]byte, error) { return nil, errors.New("DPAPI requires Windows") }
