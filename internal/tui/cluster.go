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
	inicio   int // primer nodo visible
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
		m.cluster.inicio = max(m.cluster.inicio-1, 0)
	case "down", "j":
		m.cluster.inicio = min(m.cluster.inicio+1, max(len(m.cluster.datos.Nodos)-1, 0))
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
	titulo := "KubeOps · Cluster " + m.kube.Contexto
	pie := "↑/↓: desplazar · esc: volver · ctrl+c: salir"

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
	nombre := max(util-96, 16)
	columnas := "%-*s %-18s %-14s %-5s %-9s "
	lineas = append(lineas, "", "  "+fmt.Sprintf(columnas, nombre, "NOMBRE", "ESTADO", "ROLES", "EDAD", "VERSIÓN")+
		fmt.Sprintf("%-20s %s", "CPU", "MEMORIA"))

	// Se restan el marco y las dos líneas del pie
	filas := max(m.alto-4-len(lineas), 1)
	inicio := min(c.inicio, max(len(c.datos.Nodos)-filas, 0))

	for _, n := range c.datos.Nodos[inicio:min(inicio+filas, len(c.datos.Nodos))] {
		fila := fmt.Sprintf(columnas, nombre, recortar(n.Nombre, nombre), recortar(n.Estado, 18),
			recortar(n.Roles, 14), n.Edad, n.Version) +
			porcentaje(n.Uso.CPU, n.Capacidad.CPU) + " " + porcentaje(n.Uso.Memoria, n.Capacidad.Memoria)
		lineas = append(lineas, punto(n.Salud)+" "+recortar(fila, max(util-2, 10)))
	}

	return strings.Join(append(lineas, "", pie), "\n")
}
