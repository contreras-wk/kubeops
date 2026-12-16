package kube

import (
	"errors"
	"testing"

	"k8s.io/streaming/pkg/httpstream"
)

func TestLeerPuertos(t *testing.T) {
	casos := []struct {
		texto         string
		local, remoto int
		valido        bool
	}{
		{"8080:80", 8080, 80, true},
		{"5432", 5432, 5432, true},
		{"", 0, 0, false},
		{"80:", 0, 0, false},
		{"70000:80", 0, 0, false},
		{"1:2:3", 0, 0, false},
	}

	for _, c := range casos {
		local, remoto, err := LeerPuertos(c.texto)
		if local != c.local || remoto != c.remoto || (err == nil) != c.valido {
			t.Errorf("%q = %d, %d, %v", c.texto, local, remoto, err)
		}
	}
}

func TestUsarSPDY(t *testing.T) {
	if !usarSPDY(&httpstream.UpgradeFailureError{Cause: errors.New("sin websocket")}) {
		t.Error("debe usar SPDY cuando falla el cambio a WebSocket")
	}
	if usarSPDY(errors.New("prohibido")) {
		t.Error("otros errores no deben reintentarse")
	}
}
