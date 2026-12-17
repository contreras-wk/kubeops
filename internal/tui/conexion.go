package tui

import (
	"context"
	"errors"
	"fmt"
	"net"

	tea "charm.land/bubbletea/v2"
)

// estadoConexion indica si el cluster está respondiendo
type estadoConexion int

const (
	conectando estadoConexion = iota // valor inicial
	conectado
	sinConexion
)

// indicador devuelve el texto y su color
func (e estadoConexion) indicador() (texto, color string) {
	switch e {
	case conectado:
		return "● conectado", "42" // verde
	case sinConexion:
		return "● sin conexión", "196" // rojo
	}
	return "● conectando", "214" // amarillo
}

// esErrorDeRed distingue "no llegué al cluster" de "el cluster respondió un error"
func esErrorDeRed(err error) bool {
	var errRed *net.OpError // conexión rechazada, sin ruta, DNS...
	return errors.Is(err, context.DeadlineExceeded) || errors.As(err, &errRed)
}

// errorAmigable acorta los errores de red y deja los demás como están
func errorAmigable(err error, contexto string) error {
	if err == nil || !esErrorDeRed(err) {
		return err
	}
	return fmt.Errorf("sin conexión con %s. Revisa tu VPN y presiona r para reintentar", contexto)
}

// reintentar vuelve a consultar el cluster
func (m model) reintentar() (model, tea.Cmd) {
	m.estado, m.err = conectando, nil
	m.sidebar = m.sidebar.recargar()
	comandos := []tea.Cmd{m.cargarNamespaces(), m.cargarCargas()}

	// El resumen solo se vuelve a pedir si había fallado
	if m.detalle.err != nil {
		m.detalle = detalle{tipo: m.detalle.tipo, nombre: m.detalle.nombre, cargando: true}
		comandos = append(comandos, m.cargarResumen())
	}

	return m, tea.Batch(comandos...)
}
