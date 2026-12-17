package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// Colores compartidos por todas las secciones
const (
	colorAcento  = "62"  // morado, igual que la barra
	colorInactiv = "244" // gris
)

// marcoSeccion es la caja de una sección. El borde grueso mide lo mismo que el
// redondeado, así que cambiar el foco no mueve nada de lugar
func marcoSeccion(conFoco bool) lipgloss.Style {
	estilo := lipgloss.NewStyle().Padding(0, 1)
	if conFoco {
		return estilo.Border(lipgloss.ThickBorder()).BorderForeground(lipgloss.Color(colorAcento))
	}
	return estilo.Border(lipgloss.RoundedBorder()).BorderForeground(lipgloss.Color(colorInactiv))
}

// tituloSeccion resalta el título de la sección activa
func tituloSeccion(texto string, conFoco bool) string {
	estilo := lipgloss.NewStyle().Bold(true)
	if conFoco {
		estilo = estilo.Foreground(lipgloss.Color("231")).Background(lipgloss.Color(colorAcento))
	}
	return estilo.Render(texto)
}

// atajo es una tecla con lo que hace, para el pie de página
type atajo struct{ tecla, texto string }

// barraAtajos dibuja la tecla como una etiqueta resaltada y su función en gris.
// Siempre ocupa una línea: si no caben todos, se omiten los del medio y se
// conserva el último (salir)
func barraAtajos(atajos []atajo, ancho int) string {
	teclaEstilo := lipgloss.NewStyle().Bold(true).
		Foreground(lipgloss.Color("231")).Background(lipgloss.Color(colorAcento))
	textoEstilo := lipgloss.NewStyle().Foreground(lipgloss.Color(colorInactiv))

	dibujar := func(a atajo) string {
		return teclaEstilo.Render(" "+a.tecla+" ") + textoEstilo.Render(" "+a.texto)
	}
	const separador = "   "

	if len(atajos) == 0 {
		return ""
	}
	ultimo := dibujar(atajos[len(atajos)-1])
	usado := lipgloss.Width(ultimo)

	var partes []string
	for _, a := range atajos[:len(atajos)-1] {
		p := dibujar(a)
		if usado+lipgloss.Width(separador)+lipgloss.Width(p) > ancho {
			break
		}
		usado += lipgloss.Width(separador) + lipgloss.Width(p)
		partes = append(partes, p)
	}
	partes = append(partes, ultimo)
	return strings.Join(partes, separador)
}
