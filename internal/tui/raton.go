package tui

import (
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// zona es un rectángulo de la pantalla y la sección que ocupa
type zona struct {
	seccion     int // una de las constantes foco...
	recuadro    int // solo para focoSidebar
	x, y        int
	ancho, alto int
}

func (z zona) contiene(x, y int) bool {
	return x >= z.x && x < z.x+z.ancho && y >= z.y && y < z.y+z.alto
}

// zonas calcula dónde quedó cada sección, con las mismas medidas que View
func (m model) zonas() []zona {
	if m.completo {
		// Solo el panel, debajo del título
		return []zona{{seccion: focoDetalle, x: headerX, y: 1 + lipgloss.Height(m.barraEstado()), ancho: m.ancho - 4, alto: m.altoPanel()}}
	}

	var zonas []zona

	// El header: cada caja empieza donde termina la anterior, más un espacio
	cajas := []string{
		m.header.contexto.cerrado().View(false),
		m.header.namespace.cerrado().View(false),
		boton(textoBotonCluster, false),
		boton(textoBotonAyuda, false),
	}
	x := headerX
	for i, seccion := range []int{focoContexto, focoNamespace, focoCluster, focoAyuda} {
		ancho, alto := lipgloss.Size(cajas[i])
		zonas = append(zonas, zona{seccion: seccion, x: x, y: headerY, ancho: ancho, alto: alto})
		x += ancho + 1
	}

	// El cuerpo: recuadros a la izquierda y panel a la derecha
	arriba := m.cabecera()
	y := 1 + lipgloss.Height(arriba)
	alto := m.altoCuerpo(arriba)

	primera, altos := m.sidebar.distribucion(alto)
	for i, h := range altos {
		zonas = append(zonas, zona{seccion: focoSidebar, recuadro: m.sidebar.recuadroEn(i, altos),
			x: headerX, y: y + primera, ancho: anchoLista, alto: h})
		y += h
	}

	return append(zonas, zona{seccion: focoDetalle,
		x: headerX + anchoLista + 1, y: 1 + lipgloss.Height(arriba), ancho: m.anchoPanel(), alto: alto})
}

func (m model) zonaEn(x, y int) (zona, bool) {
	for _, z := range m.zonas() {
		if z.contiene(x, y) {
			return z, true
		}
	}
	return zona{}, false
}

// sobreLista indica si el puntero está en la lista desplegada de un selector
func (m model) sobreLista(x, y int) bool {
	caja, columna, ok := m.header.desplegado()
	if !ok {
		return false
	}
	ancho, alto := lipgloss.Size(caja)
	return zona{x: headerX + columna, y: headerY, ancho: ancho, alto: alto}.contiene(x, y)
}

// pantallaAparte indica que se ve la ayuda, el cluster o los port-forwards
func (m model) pantallaAparte() bool {
	return m.ayuda || m.cluster.abierta || m.tuneles.dialogo || m.tuneles.lista
}

func (m model) clic(msg tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	raton := msg.Mouse()
	if raton.Button != tea.MouseLeft || m.pantallaAparte() || m.sobreLista(raton.X, raton.Y) {
		return m, nil
	}

	// Un clic fuera de la lista desplegada la cierra
	m.header.contexto = m.header.contexto.cerrado()
	m.header.namespace = m.header.namespace.cerrado()
	m.sidebar.filtro.escribiendo = false
	m.detalle.config.filtro.escribiendo = false
	m.detalle.secret.filtro.escribiendo = false

	z, ok := m.zonaEn(raton.X, raton.Y)
	if !ok {
		return m, nil
	}

	m.foco = z.seccion
	switch z.seccion {
	case focoContexto:
		m.header.contexto = m.header.contexto.abrir()
	case focoNamespace:
		m.header.namespace = m.header.namespace.abrir()
	case focoSidebar:
		m.sidebar.activo = z.recuadro
	case focoCluster:
		return m.abrirCluster()
	case focoDetalle:
		// Con logs abiertos, un clic los detiene para poder leer
		if m.detalle.logsPod != "" {
			m.detalle = m.detalle.pausar()
		}
	case focoAyuda:
		m.ayuda, m.detalle.secret.revelada = true, false
	}
	return m, nil
}
