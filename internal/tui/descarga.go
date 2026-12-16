package tui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"
)

// descargaMsg llega al terminar la descarga
type descargaMsg struct {
	pod   string
	ruta  string
	bytes int64
	err   error
}

func (m model) descargarLogs() tea.Cmd {
	k := *m.kube
	namespace := m.header.namespace.valor
	pod, contenedor := m.detalle.logsPod, m.detalle.logsContenedor
	anterior := m.detalle.anterior

	return func() tea.Msg {
		ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancelar()

		ruta, bytes, err := k.DescargarLogs(ctx, namespace, pod, contenedor, anterior)
		return descargaMsg{pod: pod, ruta: ruta, bytes: bytes, err: err}
	}
}
