package kube

import "testing"

func TestSaludPorReplicas(t *testing.T) {
	casos := []struct {
		listas, deseadas int32
		quiero           Salud
	}{{3, 3, Bien}, {1, 3, Mal}, {0, 0, Inactivo}}

	for _, c := range casos {
		if got := replicas("x", c.listas, c.deseadas).Salud; got != c.quiero {
			t.Errorf("%d/%d: salud %d, quiero %d", c.listas, c.deseadas, got, c.quiero)
		}
	}
}
