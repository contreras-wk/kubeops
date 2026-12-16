package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// textoAyuda es la documentación; las comillas invertidas permiten varias líneas
const textoAyuda = `Ir a una sección
  1 / 2          context / namespace
  3 a 6          Deployments, StatefulSets, DaemonSets, CronJobs
  7              panel

Ratón
  clic           enfocar una sección
  clic en logs   pausar; espacio reanuda
  m              apagarlo para seleccionar texto

Generales
  tab            cambiar foco: context, namespace, cluster, ayuda, lista, panel
  enter          abrir o elegir
  esc            cerrar o volver
  f              panel en pantalla completa
  r              reintentar la conexión y recargar
  ?              abrir o cerrar esta ayuda
  n              ver el cluster y sus nodos
  ctrl+c         salir

Context y namespace
  enter          desplegar la lista; escribe para buscar

Lista
  ↑/↓            moverse; al llegar al borde pasa de recuadro
  ←/→            cambiar de recuadro
  enter          abrir
  /              buscar por nombre
  ● ○            verde bien, rojo con fallos, gris inactivo

Panel
  ←/→            cambiar de pestaña
  ↑/↓            desplazar o elegir

Pods
  l              ver logs
  p              logs anteriores al último reinicio
  e              abrir un shell (kubectl exec)
  c              cambiar de contenedor
  t              abrir un port-forward
  P              ver y cerrar port-forwards

Logs
  espacio        pausar o reanudar
  ↑/↓, pgup/dn   moverse (pausa)
  w              ajustar líneas largas
  s              guardar en ~/Downloads
  p              alternar actual / anterior
  c              cambiar de contenedor

Config
  enter          ver un ConfigMap o Secret
  /              filtrar por llave
  v              mostrar u ocultar el valor de un secret`

// boton dibuja un botón del header
func boton(texto string, conFoco bool) string {
	estilo := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	if conFoco {
		estilo = estilo.BorderForeground(lipgloss.Color("62"))
	}
	return estilo.Render(texto)
}

// teclaAyuda maneja las teclas mientras se ve la documentación
func (m model) teclaAyuda(tecla tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch tecla.String() {
	case "ctrl+c":
		return m, tea.Quit
	case "esc", "?", "enter":
		m.ayuda, m.ayudaInicio = false, 0
	case "up", "k":
		m.ayudaInicio = max(m.ayudaInicio-1, 0)
	case "down", "j":
		m.ayudaInicio = min(m.ayudaInicio+1, strings.Count(textoAyuda, "\n"))
	}
	return m, nil
}

// vistaAyuda muestra la documentación en lugar de la pantalla principal
func (m model) vistaAyuda() string {
	lineas := strings.Split(textoAyuda, "\n")
	// Se restan el marco, el título y el pie
	filas := max(m.alto-6, 1)
	lineas = lineas[min(m.ayudaInicio, len(lineas)-1):]
	lineas = lineas[:min(len(lineas), filas)]

	return "KubeOps · Ayuda\n\n" + strings.Join(lineas, "\n") + "\n\n↑/↓: desplazar · esc: volver"
}
