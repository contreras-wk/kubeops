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

// pestana es una tab del panel y las secciones que muestra
type pestana struct {
	nombre    string
	secciones []string // vacío en el diagrama, que usa todas
}

var pestanas = []pestana{
	{nombre: "Resumen", secciones: []string{"General", "Jobs", "Autoscaler"}},
	{nombre: "Diagrama"},
	{nombre: "Pods", secciones: []string{"Pods"}},
	{nombre: "Top"},
	{nombre: "Eventos"},
	{nombre: "Red", secciones: []string{"Services", "Ingresses"}},
	{nombre: "Config", secciones: []string{"ConfigMaps", "Secrets", "Volúmenes (PVC)"}},
}

// detalle muestra los recursos de la carga elegida
type detalle struct {
	tipo      kube.Tipo
	nombre    string // vacío mientras no se elige ninguno
	secciones []kube.Seccion
	tab       int // pestaña activa
	inicio    int // primera línea visible
	cargando  bool
	err       error

	historia    map[string][]kube.Uso // muestras de consumo por pod
	metricasErr error

	pod      int    // fila elegida en la tabla de pods
	logsPod  string // si no está vacío, se muestran sus logs
	cmCursor int    // configmap resaltado
	config   visorConfig

	eventos       []kube.Evento
	eventosListos bool // ya llegó la primera respuesta
	eventosErr    error

	secret visorSecret

	logsContenedor string
	anterior       bool   // logs de la ejecución previa al último reinicio
	aviso          string // resultado de la descarga
	pausado        bool
	congelado      []string // copia de los logs al pausar
	nuevas         int      // líneas recibidas durante la pausa
	ajustar        bool     // parte las líneas largas del log
	logs           []string
	logsFin        bool // el contenedor ya no envía más
	logsErr        error
	atras          int // líneas desplazadas desde el final del log
}

// podElegido devuelve el pod resaltado, si se está viendo la tabla
func (d detalle) podElegido() (kube.Pod, bool) {
	if pestanas[d.tab].nombre != "Pods" || d.logsPod != "" {
		return kube.Pod{}, false
	}
	pods := d.pods()
	if d.pod >= len(pods) {
		return kube.Pod{}, false
	}
	return pods[d.pod], true
}

func (d detalle) pods() []kube.Pod {
	for _, s := range d.secciones {
		if s.Titulo == "Pods" {
			return s.Pods
		}
	}
	return nil
}

// pausar congela lo que hay; los logs nuevos se siguen guardando aparte
func (d detalle) pausar() detalle {
	if !d.pausado {
		// Clone crea una copia independiente, que ya no cambia
		d.pausado, d.congelado, d.nuevas = true, slices.Clone(d.logs), 0
	}
	return d
}

func (d detalle) reanudar() detalle {
	d.pausado, d.congelado, d.nuevas, d.atras = false, nil, 0, 0
	return d
}

func (d detalle) subir(filas int) detalle {
	d = d.pausar()
	d.atras = min(d.atras+filas, max(len(d.congelado)-1, 0))
	return d
}

// actualizar cambia los datos sin perder lo que el usuario había elegido
func (d detalle) actualizar(secciones []kube.Seccion) detalle {
	var elegido string
	contenedores := make(map[string]string)
	for i, p := range d.pods() {
		contenedores[p.Nombre] = p.Contenedor
		if i == d.pod {
			elegido = p.Nombre
		}
	}

	d.secciones = secciones

	// Los pods pueden cambiar de posición, así que se buscan por nombre
	pods := d.pods()
	d.pod = min(d.pod, max(len(pods)-1, 0))
	for i, p := range pods {
		if c, ok := contenedores[p.Nombre]; ok {
			pods[i].Contenedor = c
		}
		if p.Nombre == elegido {
			d.pod = i
		}
	}
	d.cmCursor = min(d.cmCursor, max(d.elegibles()-1, 0))
	return d
}

// limitar evita desplazarse más allá de la última pantalla
func (d detalle) limitar(filas, ancho int) detalle {
	tope := func(total, visibles int) int { return max(total-visibles, 0) }

	switch {
	case d.logsPod != "":
		total := len(d.logs)
		if d.pausado {
			total = len(d.congelado)
		}
		d.atras = min(d.atras, tope(total, filas))
	case d.secret.nombre != "":
		if d.secret.revelada && d.secret.cursor < len(d.secret.llaves) {
			visibles := d.secret.filtro.aplicar(d.secret.llaves)
			if d.secret.cursor < len(visibles) {
				// Una fila es el nombre de la llave
				d.secret.inicio = min(d.secret.inicio, tope(len(visibles[d.secret.cursor].Lineas), filas-1))
			}
		}
	case d.config.nombre != "":
		// Una fila es la del filtro
		d.config.inicio = min(d.config.inicio, tope(len(d.config.contenido()), filas-1))
	default:
		d.inicio = min(d.inicio, tope(len(d.lineas(ancho)), filas))
	}
	return d
}

func (d detalle) Update(tecla tea.KeyPressMsg) detalle {
	// En la vista de logs las teclas solo desplazan o regresan
	if d.logsPod != "" {
		d.aviso = "" // cualquier tecla quita el aviso
		switch tecla.String() {
		case "space":
			if d.pausado {
				return d.reanudar()
			}
			d = d.pausar()
		case "up", "k":
			d = d.subir(1)
		case "pgup":
			d = d.subir(10)
		case "down", "j":
			// Bajar estando ya al final reanuda
			if d.atras == 0 {
				return d.reanudar()
			}
			d.atras--
		case "pgdown":
			d.atras = max(d.atras-10, 0)
		case "esc":
			d = d.reanudar()
			d.logsPod, d.logs = "", nil
		}
		return d
	}

	if d.config.nombre != "" {
		d.config = d.config.Update(tecla)
		return d
	}

	if d.secret.nombre != "" {
		d.secret = d.secret.Update(tecla)
		return d
	}

	enConfig := pestanas[d.tab].nombre == "Config"
	enPods := pestanas[d.tab].nombre == "Pods"

	switch tecla.String() {
	case "left":
		d.tab = (d.tab + len(pestanas) - 1) % len(pestanas)
		d.inicio = 0
	case "right":
		d.tab = (d.tab + 1) % len(pestanas)
		d.inicio = 0
	case "up", "k":
		if enPods {
			d.pod = max(d.pod-1, 0)
		} else if enConfig && d.inicio == 0 {
			d.cmCursor = max(d.cmCursor-1, 0)
		} else {
			d.inicio = max(d.inicio-1, 0)
		}
	case "down", "j":
		if enPods {
			d.pod = min(d.pod+1, max(len(d.pods())-1, 0))
		} else if enConfig && d.cmCursor < d.elegibles()-1 {
			d.cmCursor++
		} else if d.inicio < len(d.lineas(0))-1 {
			d.inicio++
		}
	}
	return d
}

// tabla dibuja los pods con sus acciones
func (d detalle) tabla(ancho int) []string {
	pods := d.pods()
	if len(pods) == 0 {
		return append([]string{""}, d.textoSecciones([]string{"Pods"})...)
	}

	// El nombre usa el espacio que dejan las demás columnas
	nombre := max(ancho-61, 12)
	fila := "%s%-*s %-16s %-18s %-6s %-5s %-4s %s"

	lineas := []string{"", fmt.Sprintf(fila, "  ", nombre, "POD", "CONTENEDOR", "ESTADO", "LISTOS", "REIN.", "LOGS", "EXEC")}
	for i, p := range pods {
		marca := "  "
		if i == d.pod {
			marca = "> "
		}
		lineas = append(lineas, fmt.Sprintf(fila, marca, nombre, recortar(p.Nombre, nombre), recortar(p.Contenedor, 16),
			recortar(p.Estado, 18), fmt.Sprintf("%d/%d", p.Listos, p.Total),
			fmt.Sprint(p.Reinicios), "[l]", "[e]"))
	}
	return lineas
}

// lineas devuelve el contenido de la pestaña activa
func (d detalle) lineas(ancho int) []string {
	switch {
	case d.nombre == "":
		return []string{"", "Selecciona un elemento de la lista y presiona enter"}
	case d.cargando:
		return []string{"", "Cargando..."}
	case d.err != nil:
		return []string{"", "Error: " + d.err.Error()}
	}

	switch pestanas[d.tab].nombre {
	case "Diagrama":
		return d.diagrama()
	case "Pods":
		return d.tabla(ancho)
	case "Config":
		return d.listaConfig()
	case "Eventos":
		return d.listaEventos()
	case "Top":
		return d.top()
	}
	return d.textoSecciones(pestanas[d.tab].secciones)
}

// textoSecciones convierte en texto las secciones indicadas
func (d detalle) textoSecciones(titulos []string) []string {
	var lineas []string
	for _, s := range d.secciones {
		if !slices.Contains(titulos, s.Titulo) {
			continue
		}

		lineas = append(lineas, "", s.Titulo)
		switch {
		case s.Err != nil:
			lineas = append(lineas, "  Error: "+s.Err.Error())
		case len(s.Lineas) == 0:
			lineas = append(lineas, "  Ninguno")
		}
		for _, l := range s.Lineas {
			lineas = append(lineas, "  "+l)
		}
	}
	return lineas
}

// barra dibuja los nombres de las pestañas y resalta la activa
func (d detalle) barra() string {
	var partes []string
	for i, p := range pestanas {
		estilo := lipgloss.NewStyle().Padding(0, 1)
		if i == d.tab {
			estilo = estilo.Bold(true).Reverse(true)
		}
		partes = append(partes, estilo.Render(p.nombre))
	}
	return strings.Join(partes, " ")
}

// ventanaLogs devuelve las filas visibles del log
func (d detalle) ventanaLogs(filas, ancho int) []string {
	logs := d.logs
	if d.pausado {
		logs = d.congelado
	}

	// fin es la línea que sigue a la última visible, según lo que se haya subido
	fin := max(len(logs)-d.atras, 0)

	if !d.ajustar {
		fin = max(fin, min(filas, len(logs)))
		return logs[max(fin-filas, 0):fin]
	}

	partir := func(linea string) []string {
		return strings.Split(ansi.Hardwrap(linea, ancho, true), "\n")
	}

	// Una línea puede ocupar varias filas: se llena de abajo hacia arriba
	var vista []string
	for i := fin - 1; i >= 0 && len(vista) < filas; i-- {
		vista = append(partir(logs[i]), vista...)
	}
	vista = vista[max(len(vista)-filas, 0):]

	// Al inicio del log se completa con las líneas siguientes
	for i := fin; i < len(logs) && len(vista) < filas; i++ {
		vista = append(vista, partir(logs[i])...)
	}
	return vista[:min(len(vista), filas)]
}

// escribiendo indica si las teclas van a un filtro y no son atajos
func (d detalle) escribiendo() bool {
	return d.config.filtro.escribiendo || d.secret.filtro.escribiendo
}

func (d detalle) estadoLogs() string {
	switch {
	case d.logsPod == "":
		return ""
	case d.logsFin:
		return "  ■ terminado"
	case d.pausado:
		return fmt.Sprintf("  ‖ en pausa (+%d nuevas, espacio: reanudar)", d.nuevas)
	}
	return "  ● en vivo"
}

func (d detalle) View(conFoco bool, ancho, alto int) string {
	titulo := "Resumen"
	if d.nombre != "" {
		titulo = d.nombre
	}

	// Se restan bordes y padding para que ninguna línea se parta
	util := max(ancho-4, 10)

	// Filas para el contenido: sin bordes, título ni pestañas
	filas := max(alto-4, 1)

	var lineas []string
	if d.logsPod != "" {
		origen := "Logs: "
		if d.anterior {
			origen = "Logs ANTERIORES: "
		}
		titulo = origen + d.logsPod + " [" + d.logsContenedor + "]  (espacio: pausa · c: contenedor · p: anterior/actual · w: ajustar · s: guardar · f: pantalla · esc: volver)"

		if d.aviso != "" {
			titulo = d.aviso
		}

		lineas = d.ventanaLogs(filas, util)

		switch {
		case d.logsErr != nil:
			lineas = []string{"Error: " + d.logsErr.Error()}
		case len(d.logs) == 0 && d.logsFin:
			lineas = []string{"Sin logs"}
		case len(d.logs) == 0:
			lineas = []string{"Esperando líneas..."}
		}
	} else if d.secret.nombre != "" {
		titulo = "Secret: " + d.secret.nombre + "  (v: mostrar/ocultar · ↑/↓ · esc: volver)"
		lineas = d.secret.lineas(filas)
	} else if d.config.nombre != "" {
		titulo = "ConfigMap: " + d.config.nombre + "  (↑/↓ · pgup/pgdown · esc: volver)"
		lineas = d.config.lineas(filas)
	} else {
		lineas = d.lineas(util)
		inicio := d.inicio
		if pestanas[d.tab].nombre == "Pods" {
			inicio = d.pod + 3 - filas // mantiene visible el pod elegido
		}
		if pestanas[d.tab].nombre == "Config" {
			inicio = max(inicio, d.filaCursor()+1-filas)
		}
		inicio = max(min(inicio, len(lineas)-1), 0)
		lineas = lineas[inicio:]
		lineas = lineas[:min(len(lineas), filas)]
	}

	visibles := []string{
		recortar("[7] "+titulo, util),
		lipgloss.NewStyle().MaxWidth(util).Render(d.barra() + d.estadoLogs()),
	}
	for _, l := range lineas {
		visibles = append(visibles, recortar(l, util))
	}

	estilo := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Width(ancho).
		Height(alto)

	if conFoco {
		estilo = estilo.BorderForeground(lipgloss.Color("62"))
	}

	return estilo.Render(strings.Join(visibles, "\n"))
}
