package tui

import (
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/contreras-wk/kubeops/internal/kube"
)

func modeloDePrueba() model {
	return model{
		ancho: 160, alto: 45,
		header: header{
			contexto:  selector{titulo: "[1] Context", valor: "uno"},
			namespace: selector{titulo: "[2] Namespace", valor: "default"},
		},
		sidebar: nuevoSidebar().
			conItems(kube.Deployment, items("api", "web"), nil).
			conItems(kube.StatefulSet, nil, nil),
	}
}

// buscar devuelve dónde se dibujó un texto en la pantalla
func buscar(t *testing.T, m model, texto string) (x, y int) {
	t.Helper()
	for y, linea := range strings.Split(ansi.Strip(m.View().Content), "\n") {
		if i := strings.Index(linea, texto); i >= 0 {
			return utf8.RuneCountInString(linea[:i]), y
		}
	}
	t.Fatalf("no se encontró %q", texto)
	return 0, 0
}

// Se hace clic donde View dibujó cada cosa: así las zonas no se desfasan
func TestClicEnfocaLaSeccionDibujada(t *testing.T) {
	casos := []struct {
		texto    string
		foco     int
		recuadro int
	}{
		{"[1] Context", focoContexto, 0},
		{"[2] Namespace", focoNamespace, 0},
		{"[3] Deployments", focoSidebar, 0},
		{"[4] StatefulSets", focoSidebar, 1},
		{"[6] CronJobs", focoSidebar, 3},
		{"[7] Resumen", focoDetalle, 0},
	}

	for _, c := range casos {
		m := modeloDePrueba()
		x, y := buscar(t, m, c.texto)

		nuevo, _ := m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
		got := nuevo.(model)

		if got.foco != c.foco || got.sidebar.activo != c.recuadro {
			t.Errorf("%s: foco %d recuadro %d, quiero %d y %d", c.texto, got.foco, got.sidebar.activo, c.foco, c.recuadro)
		}
	}
}
