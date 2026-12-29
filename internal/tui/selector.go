package tui

import (
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// selector es una lista desplegable reutilizable
type selector struct {
	titulo   string
	opciones []string
	valor    string // opción seleccionada
	cursor   int    // opción resaltada mientras está abierto
	abierto  bool
	filtro   string // texto de búsqueda
}

// abrir despliega la lista con el cursor sobre el valor actual
func (s selector) abrir() selector {
	s.abierto = true
	s.filtro = ""
	s.cursor = max(slices.Index(s.opciones, s.valor), 0)
	return s
}

// filtradas devuelve las opciones que contienen el texto buscado
func (s selector) filtradas() []string {
	var resultado []string
	for _, opcion := range s.opciones {
		if strings.Contains(strings.ToLower(opcion), strings.ToLower(s.filtro)) {
			resultado = append(resultado, opcion)
		}
	}
	return resultado
}

// cerrado devuelve una copia sin desplegar
func (s selector) cerrado() selector {
	s.abierto = false
	return s
}

// Update devuelve el selector actualizado y si cambió el valor
func (s selector) Update(tecla tea.KeyPressMsg) (selector, bool) {
	if !s.abierto {
		if tecla.String() == "enter" {
			return s.abrir(), false
		}
		return s, false
	}

	lista := s.filtradas()

	switch tecla.String() {
	case "up":
		if s.cursor > 0 {
			s.cursor--
		}
	case "down":
		if s.cursor < len(lista)-1 {
			s.cursor++
		}
	case "esc":
		s.abierto = false
	case "enter":
		// Sin coincidencias, la lista sigue abierta
		if s.cursor < len(lista) {
			s.abierto = false
			if lista[s.cursor] != s.valor {
				s.valor = lista[s.cursor]
				return s, true
			}
		}
	case "backspace":
		// Se usan runes para no partir letras como la ñ
		if r := []rune(s.filtro); len(r) > 0 {
			s.filtro = string(r[:len(r)-1])
			s.cursor = 0
		}
	default:
		// Text solo tiene valor en teclas que escriben algo
		if tecla.Text != "" {
			s.filtro += tecla.Text
			s.cursor = 0
		}
	}
	return s, false
}

// maxVisibles limita el alto de la lista desplegada
const maxVisibles = 10

func (s selector) View(conFoco bool) string {
	texto := tituloSeccion(s.titulo, conFoco) + " " + s.valor + " ▾"

	if s.abierto {
		lista := s.filtradas()
		texto += "\nBuscar: " + s.filtro + "█"
		if len(lista) == 0 {
			texto += "\n  Sin resultados"
		}

		// Ventana de opciones que siempre incluye al cursor
		inicio := max(s.cursor-maxVisibles+1, 0)
		fin := min(inicio+maxVisibles, len(lista))

		for i := inicio; i < fin; i++ {
			opcion := "  " + recortar(lista[i], 34)
			if i == s.cursor {
				// Rellena hasta el borde para que el fondo cubra toda la fila
				opcion = "> " + recortar(lista[i], 34)
				opcion = tramo(opcion+strings.Repeat(" ", max(36-lipgloss.Width(opcion), 0)), "231", colorAcento)
			}
			texto += "\n" + opcion
		}
	}

	estilo := marcoSeccion(conFoco).
		Width(40)

	return estilo.Render(texto)
}
