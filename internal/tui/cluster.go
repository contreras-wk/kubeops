package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/contreras-wk/kubeops/internal/kube"
)

// vistaCluster es el estado de la pantalla del cluster
type vistaCluster struct {
	abierta  bool
	datos    kube.Cluster
	cargando bool
	err      error
	cursor   int // nodo elegido
	ronda    int // ciclo de refresco vigente
}

type clusterMsg struct {
	ronda int
	datos kube.Cluster
	err   error
}

type clusterTickMsg struct{ ronda int }

// abrirCluster muestra la pantalla y empieza un ciclo de refresco nuevo
func (m model) abrirCluster() (model, tea.Cmd) {
	m.cluster = vistaCluster{abierta: true, cargando: true, ronda: m.cluster.ronda + 1}
	m.detalle.secret.revelada = false
	return m, m.cargarCluster()
}

func (m model) cargarCluster() tea.Cmd {
	k, ronda := *m.kube, m.cluster.ronda

	return func() tea.Msg {
		ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()

		datos, err := k.Cluster(ctx)
		return clusterMsg{ronda: ronda, datos: datos, err: err}
	}
}

// recibirCluster guarda la respuesta y programa la siguiente
func (m model) recibirCluster(msg clusterMsg) (model, tea.Cmd) {
	// Al cerrar la pantalla el ciclo termina solo
	if !m.cluster.abierta || msg.ronda != m.cluster.ronda {
		return m, nil
	}

	m.cluster.cargando = false
	m.cluster.err = errorAmigable(msg.err, m.kube.Contexto)
	// Si falla un refresco, se conservan los datos anteriores
	if msg.err == nil {
		m.cluster.datos = msg.datos
	}

	ronda := msg.ronda
	return m, tea.Tick(intervalo, func(time.Time) tea.Msg { return clusterTickMsg{ronda} })
}

func (m model) teclaCluster(tecla tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch tecla.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc", "n":
		m.cluster.abierta = false
	case "up", "k":
		m.cluster.cursor = max(m.cluster.cursor-1, 0)
	case "down", "j":
		m.cluster.cursor = min(m.cluster.cursor+1, max(len(m.cluster.datos.Nodos)-1, 0))
	}
	return m, nil
}

// porcentaje muestra una barra con el consumo, o un guion si no hay datos
func porcentaje(uso, capacidad int64) string {
	if uso == 0 || capacidad == 0 {
		return fmt.Sprintf("%-20s", "-")
	}
	return fmt.Sprintf("%s %3d%%", barraUso(uso, capacidad), uso*100/capacidad)
}

func (m model) vistaDelCluster() string {
	c := m.cluster
	titulo := tituloSeccion(" Cluster "+m.kube.Contexto+" ", true)
	pie := "↑/↓: mover · esc: volver · ctrl+c: salir"

	switch {
	case c.cargando:
		return titulo + "\n\nCargando...\n\n" + pie
	case c.err != nil && len(c.datos.Nodos) == 0:
		return titulo + "\n\nError: " + c.err.Error() + "\n\n" + pie
	}

	listos := 0
	for _, n := range c.datos.Nodos {
		if n.Salud != kube.Mal {
			listos++
		}
	}

	lineas := []string{
		titulo, "",
		"API server:  " + c.datos.Servidor,
		"Versión:     " + c.datos.Version,
		fmt.Sprintf("Nodos:       %d · sanos %d · con problemas %d", len(c.datos.Nodos), listos, len(c.datos.Nodos)-listos),
	}
	if c.err != nil {
		lineas = append(lineas, "Error al refrescar: "+c.err.Error())
	}
	if c.datos.ErrMetricas != nil {
		lineas = append(lineas, "Sin métricas (¿está metrics-server y tienes permiso?)")
	}

	// El nombre usa lo que dejan libre las demás columnas
	util := m.ancho - 4
	cols := []columna{
		{"NOMBRE", max(util-110, 16), false},
		{"IP", 15, false},
		{"ESTADO", 18, false},
		{"ROLES", 14, false},
		{"EDAD", 5, false},
		{"VERSIÓN", 9, false},
		{"CPU", 20, false},
		{"MEMORIA", 20, false},
	}
	lineas = append(lineas, "", encabezado(cols, anchoCursor))

	// Se restan el marco y las dos líneas del pie
	filas := max(m.alto-4-len(lineas), 1)
	cursor := min(c.cursor, max(len(c.datos.Nodos)-1, 0))
	inicio := max(cursor-filas+1, 0)

	for i := inicio; i < min(inicio+filas, len(c.datos.Nodos)); i++ {
		n := c.datos.Nodos[i]
		texto := celdas(cols, n.Nombre, n.IP, n.Estado, n.Roles, n.Edad, n.Version,
			porcentaje(n.Uso.CPU, n.Capacidad.CPU), porcentaje(n.Uso.Memoria, n.Capacidad.Memoria))
		lineas = append(lineas, recortar(filaSinPunto(i == cursor, texto, util), util))
	}

	return strings.Join(append(lineas, "", pie), "\n")
}
