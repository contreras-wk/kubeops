package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/contreras-wk/kubeops/internal/kube"
)

func items(nombres ...string) []kube.Item {
	var res []kube.Item
	for _, n := range nombres {
		res = append(res, kube.Item{Nombre: n})
	}
	return res
}

func comprobar(t *testing.T, s sidebar, quiero string) {
	t.Helper()
	if _, nombre, _ := s.elegido(); nombre != quiero {
		t.Errorf("elegido = %q, quiero %q", nombre, quiero)
	}
}

func TestSidebarCursorPasaEntreRecuadros(t *testing.T) {
	s := nuevoSidebar().
		conItems(kube.Deployment, items("api"), nil).
		conItems(kube.DaemonSet, items("agente"), nil)

	s = s.mover(1) // salta StatefulSets, que está vacío
	comprobar(t, s, "agente")
	comprobar(t, s.mover(-1), "api")
}

func TestSidebarConservaLaSeleccionAlRefrescar(t *testing.T) {
	s := nuevoSidebar().conItems(kube.Deployment, items("web"), nil)
	s = s.conItems(kube.Deployment, items("api", "web"), nil)
	comprobar(t, s, "web")
}

func TestSidebarBuscaEnTodosLosRecuadros(t *testing.T) {
	s := nuevoSidebar().
		conItems(kube.Deployment, items("api"), nil).
		conItems(kube.CronJob, items("backup-db"), nil)

	for _, r := range "/back" {
		s = s.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	comprobar(t, s, "backup-db")
}

// La columna debe medir exactamente lo pedido, o descuadra la pantalla
func TestSidebarRespetaElTamano(t *testing.T) {
	muchos := strings.Fields(strings.Repeat("nombre-muy-largo-de-un-deployment-de-prueba ", 30))
	s := nuevoSidebar().conItems(kube.Deployment, items(muchos...), nil)

	for _, alto := range []int{10, 16, 30, 60} {
		vista := s.View(true, alto)
		if w, h := lipgloss.Size(vista); w != anchoLista || h != alto {
			t.Errorf("alto %d: mide %dx%d, quiero %dx%d", alto, w, h, anchoLista, alto)
		}
	}
}
