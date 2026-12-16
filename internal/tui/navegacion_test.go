package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func pulsar(m model, texto string) model {
	for _, r := range texto {
		nuevo, _ := m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
		m = nuevo.(model)
	}
	return m
}

func TestNumerosCambianDeSeccion(t *testing.T) {
	m := pulsar(model{sidebar: nuevoSidebar()}, "5")
	if m.foco != focoSidebar || m.sidebar.activo != 2 {
		t.Errorf("5: foco %d, recuadro %d", m.foco, m.sidebar.activo)
	}

	if m = pulsar(m, "7"); m.foco != focoDetalle {
		t.Errorf("7: foco %d", m.foco)
	}
}

// Dentro de un buscador los números son texto, no atajos
func TestNumerosEnUnBuscador(t *testing.T) {
	m := pulsar(model{sidebar: nuevoSidebar()}, "1")
	m = pulsar(m, "7")

	if m.foco != focoContexto || m.header.contexto.filtro != "7" {
		t.Errorf("foco %d, búsqueda %q", m.foco, m.header.contexto.filtro)
	}
}
