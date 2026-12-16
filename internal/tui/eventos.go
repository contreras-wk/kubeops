package tui

import (
	"context"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/contreras-wk/kubeops/internal/kube"
	"k8s.io/apimachinery/pkg/util/duration"
)

// eventosMsg trae los eventos; ronda identifica el ciclo que los pidió
type eventosMsg struct {
	ronda   int
	eventos []kube.Evento
	err     error
}

func (m model) cargarEventos() tea.Cmd {
	k, ronda := *m.kube, m.ronda
	namespace, tipo, nombre := m.header.namespace.valor, m.detalle.tipo, m.detalle.nombre
	ancho := max(m.anchoPanel()-8, 40)

	return func() tea.Msg {
		ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()

		eventos, err := k.Eventos(ctx, namespace, tipo, nombre, ancho)
		return eventosMsg{ronda: ronda, eventos: eventos, err: err}
	}
}

// listaEventos dibuja la pestaña Eventos
func (d detalle) listaEventos() []string {
	switch {
	case d.eventosErr != nil:
		return []string{"", "Error: " + d.eventosErr.Error()}
	case d.eventos == nil && !d.eventosListos:
		return []string{"", "Cargando eventos..."}
	case len(d.eventos) == 0:
		return []string{"", "Sin eventos recientes"}
	}

	var lineas []string
	for _, e := range d.eventos {
		marca := " "
		if e.Alerta {
			marca = "!"
		}

		titulo := fmt.Sprintf("%s hace %s  %s  %s", marca, duration.HumanDuration(time.Since(e.Fecha)), e.Motivo, e.Objeto)
		if e.Veces > 1 {
			titulo += fmt.Sprintf("  (x%d)", e.Veces)
		}

		lineas = append(lineas, "", titulo)
		for _, l := range e.Mensaje {
			lineas = append(lineas, "    "+l)
		}
	}
	return lineas
}
