package tui

import (
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/contreras-wk/kubeops/internal/kube"
)

// grupo es el recuadro de un tipo de carga
type grupo struct {
	items    []kube.Item
	cargando bool
	err      error
	cursor   int // posición entre los elementos visibles
}

// sidebar son los recuadros apilados, uno por tipo
type sidebar struct {
	grupos [4]grupo // en el orden de kube.Tipos
	activo int      // recuadro donde está el cursor
	filtro filtro
}

func nuevoSidebar() sidebar {
	return sidebar{}.recargar()
}

// recargar vacía los recuadros conservando cuál estaba activo
func (s sidebar) recargar() sidebar {
	for i := range s.grupos {
		s.grupos[i] = grupo{cargando: true}
	}
	s.filtro = filtro{}
	return s
}

// visibles son los elementos de un recuadro que pasan el filtro
func (s sidebar) visibles(g int) []kube.Item {
	var items []kube.Item
	for _, item := range s.grupos[g].items {
		if s.filtro.coincide(item.Nombre) {
			items = append(items, item)
		}
	}
	return items
}

// elegido devuelve el elemento resaltado del recuadro activo
func (s sidebar) elegido() (kube.Tipo, string, bool) {
	items := s.visibles(s.activo)
	cursor := s.grupos[s.activo].cursor
	if cursor >= len(items) {
		return "", "", false
	}
	return kube.Tipos[s.activo], items[cursor].Nombre, true
}

// conItems actualiza un recuadro sin mover el cursor de lo que señalaba
func (s sidebar) conItems(tipo kube.Tipo, items []kube.Item, err error) sidebar {
	g := slices.Index(kube.Tipos, tipo)

	// Si falla un refresco, se conserva lo que ya había
	if err != nil && len(s.grupos[g].items) > 0 {
		return s
	}

	var nombre string
	if antes := s.visibles(g); s.grupos[g].cursor < len(antes) {
		nombre = antes[s.grupos[g].cursor].Nombre
	}

	cursor := s.grupos[g].cursor
	s.grupos[g] = grupo{items: items, err: err}

	despues := s.visibles(g)
	if i := slices.IndexFunc(despues, func(x kube.Item) bool { return x.Nombre == nombre }); i >= 0 {
		cursor = i
	}
	s.grupos[g].cursor = min(cursor, max(len(despues)-1, 0))
	return s
}

// primeroConItems busca desde un recuadro, en la dirección dada, uno no vacío
func (s sidebar) primeroConItems(desde, paso int) (int, bool) {
	for g := desde; g >= 0 && g < len(s.grupos); g += paso {
		if len(s.visibles(g)) > 0 {
			return g, true
		}
	}
	return 0, false
}

// mover baja o sube el cursor, y al llegar al borde pasa al recuadro vecino
func (s sidebar) mover(paso int) sidebar {
	nuevo := s.grupos[s.activo].cursor + paso
	if nuevo >= 0 && nuevo < len(s.visibles(s.activo)) {
		s.grupos[s.activo].cursor = nuevo
		return s
	}

	if g, ok := s.primeroConItems(s.activo+paso, paso); ok {
		s.activo = g
		s.grupos[g].cursor = 0
		if paso < 0 {
			s.grupos[g].cursor = len(s.visibles(g)) - 1
		}
	}
	return s
}

func (s sidebar) Update(tecla tea.KeyPressMsg) sidebar {
	if f, usada := s.filtro.Update(tecla); usada {
		cambio := f.texto != s.filtro.texto
		s.filtro = f
		if cambio {
			// Se salta al primer recuadro con coincidencias
			for i := range s.grupos {
				s.grupos[i].cursor = 0
			}
			if g, ok := s.primeroConItems(0, 1); ok {
				s.activo = g
			}
		}
		return s
	}

	switch tecla.String() {
	case "up", "k":
		return s.mover(-1)
	case "down", "j":
		return s.mover(1)
	case "left":
		s.activo = (s.activo + len(s.grupos) - 1) % len(s.grupos)
	case "right":
		s.activo = (s.activo + 1) % len(s.grupos)
	}
	return s
}

// filaElegida pinta el fondo de toda la fila. Cada tramo lleva el fondo, porque
// al terminar un color la terminal vuelve a su fondo normal
func filaElegida(marca string, salud kube.Salud, texto string) string {
	simbolo, color := simboloSalud(salud)
	return tramo(marca+" ", "231", colorAcento) + tramo(simbolo, color, colorAcento) + tramo(texto, "231", colorAcento)
}

// punto es el indicador de estado, con color
func punto(salud kube.Salud) string {
	simbolo, color := simboloSalud(salud)
	return lipgloss.NewStyle().Foreground(lipgloss.Color(color)).Render(simbolo)
}

func simboloSalud(salud kube.Salud) (simbolo, color string) {
	switch salud {
	case kube.Mal:
		return "●", "196" // rojo
	case kube.Inactivo:
		return "○", "250" // gris
	}
	return "●", "42" // verde
}

// repartir asigna el alto de cada recuadro según cuántos elementos tiene
func repartir(cantidades []int, alto int) []int {
	altos := make([]int, len(cantidades))
	libres := alto
	for i, n := range cantidades {
		altos[i] = 3 // bordes y una línea
		if n > 0 {
			altos[i] = 4 // bordes, encabezado y una fila
		}
		libres -= altos[i]
	}

	// Se reparte de una fila en una entre los que aún tienen elementos ocultos
	for repartida := true; repartida && libres > 0; {
		repartida = false
		for i, n := range cantidades {
			if libres > 0 && altos[i] < n+3 {
				altos[i]++
				libres--
				repartida = true
			}
		}
	}

	// Lo que sobra va al último, para llenar la columna
	altos[len(altos)-1] += max(libres, 0)
	return altos
}

// anchoLista es el ancho de cada recuadro, borde incluido
const anchoLista = 40

// recuadro dibuja el grupo g con el alto indicado
func (s sidebar) recuadro(g int, conFoco bool, alto int) string {
	grupo, items := s.grupos[g], s.visibles(g)
	activo := conFoco && g == s.activo

	cuenta := fmt.Sprint(len(items))
	switch {
	case grupo.cargando:
		cuenta = "…"
	case grupo.err != nil:
		cuenta = "error"
	}
	lineas := []string{tituloSeccion(fmt.Sprintf("[%d] %ss (%s)", g+3, kube.Tipos[g], cuenta), activo)}

	// Filas disponibles: sin los bordes ni el título
	filas := max(alto-3, 0)

	if grupo.err != nil && filas > 0 {
		lineas = append(lineas, recortar(grupo.err.Error(), 36))
	}

	inicio := max(grupo.cursor-filas+1, 0)
	for i := inicio; i < min(inicio+filas, len(items)); i++ {
		item, marca := items[i], " "
		if activo && i == grupo.cursor {
			marca = ">"
		}
		// 36 columnas: cursor, punto, nombre y la información a la derecha
		ancho := max(36-5-len([]rune(item.Info)), 8)
		nombre := fmt.Sprintf(" %-*s %s", ancho, recortar(item.Nombre, ancho), item.Info)

		if activo && i == grupo.cursor {
			lineas = append(lineas, filaElegida(marca, item.Salud, nombre))
			continue
		}
		lineas = append(lineas, marca+" "+punto(item.Salud)+nombre)
	}

	estilo := marcoSeccion(activo).
		Width(anchoLista).
		Height(alto)

	return estilo.Render(strings.Join(lineas, "\n"))
}

// View apila los recuadros
func (s sidebar) View(conFoco bool, altoTotal int) string {
	var busqueda string
	switch {
	case s.filtro.escribiendo:
		busqueda = "Buscar: " + s.filtro.texto + "█"
	case s.filtro.texto != "":
		busqueda = "Búsqueda: " + s.filtro.texto + "  (esc: quitar)"
	}
	if busqueda != "" {
		busqueda = recortar(busqueda, anchoLista) + "\n"
	}

	_, altos := s.distribucion(altoTotal)
	var cajas []string
	for i, h := range altos {
		cajas = append(cajas, s.recuadro(s.recuadroEn(i, altos), conFoco, h))
	}
	return busqueda + strings.Join(cajas, "\n")
}

// distribucion devuelve en qué fila empiezan los recuadros y el alto de cada uno
func (s sidebar) distribucion(alto int) (primera int, altos []int) {
	// La línea de búsqueda ocupa la primera fila
	if s.filtro.escribiendo || s.filtro.texto != "" {
		primera, alto = 1, alto-1
	}

	cantidades := make([]int, len(s.grupos))
	for g := range s.grupos {
		cantidades[g] = len(s.visibles(g))
	}

	// Si no caben los cuatro, solo se muestra el activo
	if alto < 4*len(s.grupos) {
		return primera, []int{max(alto, 4)}
	}
	return primera, repartir(cantidades, alto)
}

// recuadroEn traduce una posición dibujada al recuadro que corresponde
func (s sidebar) recuadroEn(posicion int, altos []int) int {
	if len(altos) == 1 {
		return s.activo
	}
	return posicion
}

// recortar acorta un texto para que quepa en una línea. Mide columnas, no
// caracteres: un emoji o un ideograma ocupan dos
func recortar(texto string, largo int) string {
	return ansi.Truncate(texto, largo, "…")
}
