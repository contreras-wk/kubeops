package main

import (
	"context"
	"errors"
	"fmt"
	"net"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// estadoConexion indica si el cluster está respondiendo
type estadoConexion int

const (
	conectando estadoConexion = iota // valor inicial
	conectado
	sinConexion
)

// vista devuelve el indicador con su color
func (e estadoConexion) vista() string {
	texto, color := "● conectando", "214" // amarillo

	switch e {
	case conectado:
		texto, color = "● conectado", "42" // verde
	case sinConexion:
		texto, color = "● sin conexión", "196" // rojo
	}

	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(texto)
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
	m.sidebar = sidebar{cargando: true}
	comandos := []tea.Cmd{m.cargarNamespaces(), m.cargarDeployments()}

	// El resumen solo se vuelve a pedir si había fallado
	if m.detalle.err != nil {
		nombre := m.detalle.nombre
		m.detalle = detalle{nombre: nombre, cargando: true}
		comandos = append(comandos, m.cargarResumen(nombre))
	}

	return m, tea.Batch(comandos...)
}
