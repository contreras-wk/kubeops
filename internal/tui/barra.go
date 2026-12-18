package tui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/contreras-wk/kubeops/internal/kube"
)

// version es la que se muestra en la barra. Vale "dev" al compilar a mano; en
// los releases se inyecta el tag de git con -ldflags "-X ...tui.version=v1.1.0"
var version = "dev"

// relojMsg redibuja cada segundo para que "hace 3s" avance
type relojMsg struct{}

func latido() tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return relojMsg{} })
}

// fallos cuenta las cargas con problemas; completo es false si falta algún tipo
func (s sidebar) fallos() (cantidad int, completo bool) {
	completo = true
	for _, g := range s.grupos {
		if g.cargando || g.err != nil {
			completo = false
		}
		// Se cuentan todas, aunque haya una búsqueda activa
		for _, item := range g.items {
			if item.Salud == kube.Mal {
				cantidad++
			}
		}
	}
	return cantidad, completo
}

const fondoBarra = "236" // gris oscuro

// tramo pinta un pedazo de la barra. Todos llevan fondo, incluidos los espacios:
// al terminar cada color la terminal vuelve a su fondo normal
func tramo(texto, color, fondo string) string {
	return lipgloss.NewStyle().
		Foreground(lipgloss.Color(color)).
		Background(lipgloss.Color(fondo)).
		Render(texto)
}

// etiqueta es un bloque de color con texto en negritas
func etiqueta(texto, color, fondo string) string {
	return lipgloss.NewStyle().
		Bold(true).
		Padding(0, 1).
		Foreground(lipgloss.Color(color)).
		Background(lipgloss.Color(fondo)).
		Render(texto)
}

// barraEstado ocupa las tres primeras filas: el título a la izquierda y los estados a la derecha
func (m model) barraEstado() string {
	ancho := m.ancho - 4 // sin el marco

	izquierda := etiqueta("⎈ KubeOps", "231", "62") + etiqueta(version, "252", "239")
	if n := len(m.tuneles.activos); n > 0 {
		izquierda += tramo(" ", "231", fondoBarra) + etiqueta(fmt.Sprintf("⇄ %d port-forward (P)", n), "16", "214")
	}

	var fallos string
	switch cantidad, completo := m.sidebar.fallos(); {
	case cantidad > 0:
		fallos = etiqueta(fmt.Sprintf("✗ %d con fallos", cantidad), "231", "160")
	case completo:
		// Solo se afirma que todo va bien si se pudieron ver todos los tipos
		fallos = etiqueta("✓ sin fallos", "16", "42")
	}

	texto, color := m.estado.indicador()
	conexion := tramo("  "+texto, color, fondoBarra)
	if !m.actualizado.IsZero() {
		segundos := int(time.Since(m.actualizado).Seconds())
		conexion += tramo(fmt.Sprintf(" · hace %ds", segundos), "246", fondoBarra)
	}

	raton, colorRaton := "ratón activo (m)", "246"
	if m.sinRaton {
		raton, colorRaton = "ratón apagado (m)", "214"
	}
	separador := tramo("  │  ", "240", fondoBarra)

	derecha := fallos + conexion + separador + tramo(raton+" ", colorRaton, fondoBarra)
	// En una terminal angosta se omite lo menos importante
	if lipgloss.Width(izquierda)+lipgloss.Width(derecha) >= ancho {
		derecha = fallos + conexion + tramo(" ", "246", fondoBarra)
	}

	// lipgloss.Width no cuenta los códigos de color
	espacio := max(ancho-lipgloss.Width(izquierda)-lipgloss.Width(derecha), 1)

	linea := izquierda + tramo(strings.Repeat(" ", espacio), "246", fondoBarra) + derecha

	// Medio bloque arriba y abajo: la barra se ve más alta sin ocupar dos filas más
	borde := lipgloss.NewStyle().Foreground(lipgloss.Color(fondoBarra))
	ancho = max(lipgloss.Width(linea), 0)

	return borde.Render(strings.Repeat("▄", ancho)) + "\n" + linea + "\n" + borde.Render(strings.Repeat("▀", ancho))
}
