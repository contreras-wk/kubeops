package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/contreras-wk/kubeops/internal/kube"
)

// Si el contenido cabe, bajar no debe sacarlo de la vista
func TestBajarNoPasaDelFinal(t *testing.T) {
	m := modeloDePrueba()
	m.foco = focoDetalle
	m.detalle = detalle{nombre: "api", secciones: []kube.Seccion{{Titulo: "General", Lineas: []string{"imagen"}}}}

	for range 20 {
		nuevo, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
		m = nuevo.(model)
	}

	if m.detalle.inicio != 0 {
		t.Errorf("inicio = %d con contenido que cabe entero", m.detalle.inicio)
	}
}
