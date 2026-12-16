package tui

import (
	"charm.land/lipgloss/v2"
)

// Textos de los botones; el clic usa su ancho
const (
	textoBotonCluster = "◉ Cluster"
	textoBotonAyuda   = "? Ayuda"
)

// Elementos que pueden recibir el foco
const (
	focoContexto = iota
	focoNamespace
	focoCluster
	focoAyuda
	focoSidebar
	focoDetalle
	totalFocos
)

type header struct {
	contexto  selector
	namespace selector
}

func (h header) abierto() bool {
	return h.contexto.abierto || h.namespace.abierto
}

// desplegado devuelve la caja del selector abierto y su columna dentro del header
func (h header) desplegado() (caja string, x int, ok bool) {
	switch {
	case h.contexto.abierto:
		return h.contexto.View(true), 0, true
	case h.namespace.abierto:
		// Empieza después del selector de context y del espacio
		ancho := lipgloss.Width(h.contexto.View(false))
		return h.namespace.View(true), ancho + 1, true
	}
	return "", 0, false
}

// View dibuja el header siempre cerrado, para que su alto no cambie
func (h header) View(foco int) string {
	// h es una copia: cerrar aquí no afecta al modelo
	h.contexto.abierto = false
	h.namespace.abierto = false

	return lipgloss.JoinHorizontal(
		lipgloss.Top,
		h.contexto.View(foco == focoContexto),
		" ",
		h.namespace.View(foco == focoNamespace),
		" ",
		boton(textoBotonCluster, foco == focoCluster),
		" ",
		boton(textoBotonAyuda, foco == focoAyuda),
	)
}
