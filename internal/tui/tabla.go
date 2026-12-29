package tui

import (
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/contreras-wk/kubeops/internal/kube"
)

// columna describe una columna de las tablas: su título, su ancho y su alineación
type columna struct {
	titulo  string
	ancho   int
	derecha bool
}

// anchoMarca son las columnas que ocupan, antes de la primera celda, el cursor
// ">", el punto de estado y sus espacios: "> ● "
const anchoMarca = 4

// celda recorta o rellena el texto hasta el ancho de la columna
func celda(texto string, c columna) string {
	texto = recortar(texto, c.ancho)
	relleno := strings.Repeat(" ", max(c.ancho-lipgloss.Width(texto), 0))
	if c.derecha {
		return relleno + texto
	}
	return texto + relleno
}

// celdas une los valores de una fila, una celda por columna
func celdas(cols []columna, valores ...string) string {
	partes := make([]string, len(cols))
	for i, c := range cols {
		if i < len(valores) {
			partes[i] = celda(valores[i], c)
		} else {
			partes[i] = celda("", c)
		}
	}
	return strings.Join(partes, " ")
}

// encabezado dibuja los títulos de las columnas, en gris y negritas, alineados
// con las celdas de las filas. sangria son las columnas que ocupa el cursor (y el
// punto, si la tabla lo lleva) antes de la primera celda
func encabezado(cols []columna, sangria int) string {
	titulos := make([]string, len(cols))
	for i, c := range cols {
		titulos[i] = c.titulo
	}
	return encabezadoGris(strings.Repeat(" ", sangria) + celdas(cols, titulos...))
}

// encabezadoGris es el estilo de la fila de títulos de cualquier tabla
func encabezadoGris(texto string) string {
	return lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color(colorInactiv)).Render(texto)
}

// filaTabla dibuja una fila con su punto de estado. La elegida lleva el cursor y
// el fondo de acento en todo el ancho, igual que en las listas laterales
func filaTabla(elegida bool, salud kube.Salud, texto string, ancho int) string {
	// El cursor y el punto ya ocupan las primeras columnas
	texto = " " + texto
	texto += strings.Repeat(" ", max(ancho-anchoMarca+1-lipgloss.Width(texto), 0))

	if elegida {
		return filaElegida(">", salud, texto)
	}
	return "  " + punto(salud) + texto
}

// anchoCursor son las columnas del cursor "> " en las tablas sin punto de estado
const anchoCursor = 2

// filaSinPunto dibuja una fila con solo el cursor. La elegida lleva el fondo de
// acento en todo el ancho
func filaSinPunto(elegida bool, texto string, ancho int) string {
	if !elegida {
		return "  " + texto
	}
	texto = "> " + texto
	texto += strings.Repeat(" ", max(ancho-lipgloss.Width(texto), 0))
	return tramo(texto, "231", colorAcento)
}
