package tui

import (
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/contreras-wk/kubeops/internal/kube"
)

// sidebar muestra la lista de deployments
type sidebar struct {
	deployments []kube.Deployment
	cursor      int
	cargando    bool
	err         error
}

func (s sidebar) Update(tecla tea.KeyPressMsg) sidebar {
	switch tecla.String() {
	case "up", "k":
		if s.cursor > 0 {
			s.cursor--
		}
	case "down", "j":
		if s.cursor < len(s.deployments)-1 {
			s.cursor++
		}
	}
	return s
}

// View dibuja el sidebar con el alto indicado, borde incluido
func (s sidebar) View(conFoco bool, alto int) string {
	texto := fmt.Sprintf("Deployments (%d)\n", len(s.deployments))

	// Filas disponibles: se restan el borde y el título
	filas := max(alto-4, 1)

	switch {
	case s.cargando:
		texto += "\nCargando..."
	case s.err != nil:
		texto += "\nError: " + s.err.Error()
	case len(s.deployments) == 0:
		texto += "\nSin deployments"
	default:
		inicio := max(s.cursor-filas+1, 0)
		fin := min(inicio+filas, len(s.deployments))

		for i := inicio; i < fin; i++ {
			d := s.deployments[i]
			marca := "  "
			if i == s.cursor {
				marca = "> "
			}
			texto += "\n" + marca + recortar(d.Nombre, 34)
		}
	}

	estilo := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Width(40).
		Height(alto)

	if conFoco {
		estilo = estilo.BorderForeground(lipgloss.Color("62"))
	}

	return estilo.Render(texto)
}

// recortar acorta un texto para que quepa en una línea
func recortar(texto string, largo int) string {
	r := []rune(texto)
	if len(r) <= largo {
		return texto
	}
	return string(r[:largo-1]) + "…"
}
