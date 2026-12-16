package tui

import (
	"context"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/contreras-wk/kubeops/internal/kube"
)

// secretMsg es el contenido de un secret
type secretMsg struct {
	contexto  string
	namespace string
	nombre    string
	llaves    []kube.Llave
	err       error
}

func (m model) cargarSecret(nombre string) tea.Cmd {
	k := *m.kube
	namespace := m.header.namespace.valor
	ancho := max(m.anchoPanel()-4, 40)

	return func() tea.Msg {
		ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()

		llaves, err := k.Secret(ctx, namespace, nombre, ancho)
		return secretMsg{contexto: k.Contexto, namespace: namespace, nombre: nombre, llaves: llaves, err: err}
	}
}

// visorSecret son los datos del secret abierto
type visorSecret struct {
	nombre   string // vacío si no hay ninguno abierto
	llaves   []kube.Llave
	cursor   int
	filtro   filtro
	revelada bool // se muestra el valor de la llave resaltada
	inicio   int  // desplazamiento dentro del valor
	cargando bool
	err      error
}

// Update devuelve el visor vacío cuando se cierra, así no quedan valores en memoria
func (v visorSecret) Update(tecla tea.KeyPressMsg) visorSecret {
	// Con un valor a la vista, esc primero lo oculta
	if !v.revelada || tecla.String() != "esc" {
		if f, usada := v.filtro.Update(tecla); usada {
			// Al cambiar la búsqueda cambia la llave resaltada: se oculta
			if f.texto != v.filtro.texto {
				v.cursor, v.revelada, v.inicio = 0, false, 0
			}
			v.filtro = f
			return v
		}
	}

	visibles := v.filtro.aplicar(v.llaves)

	switch tecla.String() {
	case "v":
		if v.cursor < len(visibles) {
			v.revelada, v.inicio = !v.revelada, 0
		}
	case "up", "k":
		if v.revelada {
			v.inicio = max(v.inicio-1, 0)
		} else {
			v.cursor = max(v.cursor-1, 0)
		}
	case "down", "j":
		if v.revelada {
			v.inicio = min(v.inicio+1, len(visibles[v.cursor].Lineas)-1)
		} else {
			v.cursor = min(v.cursor+1, max(len(visibles)-1, 0))
		}
	case "esc":
		if v.revelada {
			v.revelada = false
		} else {
			return visorSecret{}
		}
	}
	return v
}

func (v visorSecret) lineas(filas int) []string {
	switch {
	case v.cargando:
		return []string{"Cargando..."}
	case v.err != nil:
		return []string{"Error: " + v.err.Error()}
	case len(v.llaves) == 0:
		return []string{"El secret está vacío"}
	}

	visibles := v.filtro.aplicar(v.llaves)

	if v.revelada && v.cursor < len(visibles) {
		llave := visibles[v.cursor]
		lineas := append([]string{"── " + llave.Nombre + " ──"}, llave.Lineas[v.inicio:]...)
		return lineas[:min(len(lineas), filas)]
	}

	var lineas []string
	for i, llave := range visibles {
		marca := "  "
		if i == v.cursor {
			marca = "> "
		}
		lineas = append(lineas, fmt.Sprintf("%s%s: ••••••  (%d bytes)  %s", marca, llave.Nombre, llave.Bytes, llave.Vence))
	}

	if len(lineas) == 0 {
		lineas = []string{"Sin coincidencias"}
	}

	// Se reserva la primera fila para el filtro
	inicio := max(v.cursor-filas+2, 0)
	lineas = append([]string{v.filtro.vista()}, lineas[inicio:]...)
	return lineas[:min(len(lineas), filas)]
}
