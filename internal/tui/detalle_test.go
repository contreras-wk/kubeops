package tui

import (
	"slices"
	"testing"

	"github.com/contreras-wk/kubeops/internal/kube"
)

func TestVentanaLogs(t *testing.T) {
	logs := []string{"uno", "dos", "tres", "abcdefgh"}

	casos := []struct {
		nombre  string
		atras   int
		ajustar bool
		quiero  []string
	}{
		{"muestra el final", 0, false, []string{"tres", "abcdefgh"}},
		{"al subir", 2, false, []string{"uno", "dos"}},
		{"arriba del todo llena la vista", 3, false, []string{"uno", "dos"}},
		{"ajusta las líneas largas", 0, true, []string{"abcd", "efgh"}},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			d := detalle{logs: logs, atras: c.atras, ajustar: c.ajustar}
			if got := d.ventanaLogs(2, 4); !slices.Equal(got, c.quiero) {
				t.Errorf("ventanaLogs = %q, quiero %q", got, c.quiero)
			}
		})
	}
}

func TestFiltroAplicar(t *testing.T) {
	llaves := []kube.Llave{{Nombre: "DB_PASSWORD"}, {Nombre: "api-url"}, {Nombre: "db_host"}}

	got := filtro{texto: "db"}.aplicar(llaves)
	if len(got) != 2 || got[0].Nombre != "DB_PASSWORD" || got[1].Nombre != "db_host" {
		t.Errorf("filtro sin distinguir mayúsculas: %+v", got)
	}
}
