package main

import "testing"

func TestBarcode(t *testing.T) {
	for code, want := range map[string]bool{"3017620422003": true, "036000291452": true, "96385074": true, "3017620422004": false, "abcdef12": false, "123": false} {
		if validCode(code) != want {
			t.Errorf("barcode %s", code)
		}
	}
}
