package tui

import (
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/contreras-wk/kubeops/internal/kube"
)

func TestBarraEstadoLlegaAlBordeDerecho(t *testing.T) {
	for _, m := range []model{{ancho: 160}, {ancho: 120, sinRaton: true, estado: sinConexion}} {
		if got := lipgloss.Width(m.barraEstado()); got != m.ancho-4 {
			t.Errorf("mide %d, quiero %d", got, m.ancho-4)
		}
	}
}

func TestFallosSoloAfirmaTodoBienSiVioTodo(t *testing.T) {
	s := nuevoSidebar().conItems(kube.Deployment, []kube.Item{{Nombre: "api", Salud: kube.Mal}}, nil)

	if cantidad, completo := s.fallos(); cantidad != 1 || completo {
		t.Errorf("cantidad %d, completo %v; aún faltan tres tipos", cantidad, completo)
	}
}

// En pantalla completa el clic también debe caer donde se dibuja el panel
func TestClicEnPantallaCompleta(t *testing.T) {
	m := modeloDePrueba()
	m.completo = true
	x, y := buscar(t, m, "[7] Resumen")

	if z, ok := m.zonaEn(x, y-1); !ok || z.seccion != focoDetalle || z.y != y-1 {
		t.Errorf("zona %+v, el panel empieza en la fila %d", z, y-1)
	}
}
