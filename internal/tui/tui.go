package tui

import (
	"context"
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/contreras-wk/kubeops/internal/kube"
	"github.com/go-logr/logr"
	"k8s.io/klog/v2"
)

// namespacesMsg es el resultado de consultar los namespaces
type namespacesMsg struct {
	contexto   string
	namespaces []string
	err        error
}

// cargasMsg es la lista de un tipo de carga de trabajo
type cargasMsg struct {
	contexto  string
	namespace string
	tipo      kube.Tipo
	items     []kube.Item
	err       error
}

// listaMsg avisa que toca refrescar la lista lateral
type listaMsg struct{}

func esperarLista() tea.Cmd {
	return tea.Tick(10*time.Second, func(time.Time) tea.Msg { return listaMsg{} })
}

// Posición del header en la pantalla
const (
	headerX = 2 // borde y padding del marco
	headerY = 4 // borde del marco y las tres filas de la barra
)

// resumenMsg son los recursos de una carga de trabajo
type resumenMsg struct {
	contexto  string
	namespace string
	tipo      kube.Tipo
	nombre    string
	secciones []kube.Seccion
	err       error
}

type model struct {
	actualizado time.Time // última vez que la lista llegó bien

	sinRaton bool // para seleccionar texto con la terminal

	tuneles vistaTuneles

	cluster vistaCluster

	ayuda       bool // se está viendo la documentación
	ayudaInicio int

	completo bool // el panel ocupa toda la pantalla
	estado   estadoConexion

	kube    *kube.Kube
	header  header
	sidebar sidebar
	detalle detalle
	ronda   int        // ciclo vigente de métricas
	flujo   *flujoLogs // logs abiertos; nil si no hay
	foco    int
	err     error

	ancho int // tamaño de la terminal
	alto  int
}

func nuevoModelo(k *kube.Kube, contextos []string) model {
	ns := k.NamespaceActual()

	return model{
		kube:    k,
		sidebar: nuevoSidebar(),
		header: header{
			contexto:  selector{titulo: "[1] Context", opciones: contextos, valor: k.Contexto},
			namespace: selector{titulo: "[2] Namespace", opciones: []string{ns}, valor: ns},
		},
	}
}

// Init se ejecuta una vez al arrancar
func (m model) Init() tea.Cmd {
	// Batch ejecuta varios comandos al mismo tiempo
	return tea.Batch(m.cargarNamespaces(), m.cargarCargas(), esperarLista(), latido())
}

// cargarCargas consulta los cuatro tipos a la vez; cada uno llega por separado
func (m model) cargarCargas() tea.Cmd {
	k := *m.kube
	namespace := m.header.namespace.valor

	var comandos []tea.Cmd
	for _, tipo := range kube.Tipos {
		comandos = append(comandos, func() tea.Msg {
			ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancelar()

			items, err := k.ListarCargas(ctx, namespace, tipo)
			return cargasMsg{contexto: k.Contexto, namespace: namespace, tipo: tipo, items: items, err: err}
		})
	}
	return tea.Batch(comandos...)
}

// cargarNamespaces consulta el cluster sin bloquear la interfaz
func (m model) cargarNamespaces() tea.Cmd {
	k := *m.kube // copia: CambiarContexto puede modificar el original

	return func() tea.Msg {
		ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()

		namespaces, err := k.ListarNamespaces(ctx)
		return namespacesMsg{contexto: k.Contexto, namespaces: namespaces, err: err}
	}
}

// cargarResumen consulta la carga que está en el panel
func (m model) cargarResumen() tea.Cmd {
	k := *m.kube
	namespace, tipo, nombre := m.header.namespace.valor, m.detalle.tipo, m.detalle.nombre

	return func() tea.Msg {
		ctx, cancelar := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancelar()

		secciones, err := k.Resumen(ctx, namespace, tipo, nombre)
		return resumenMsg{contexto: k.Contexto, namespace: namespace, tipo: tipo, nombre: nombre, secciones: secciones, err: err}
	}
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	nuevo, cmd := m.actualizar(msg)
	m = nuevo.(model)

	// El desplazamiento nunca pasa del final, y así se puede regresar de inmediato.
	// Se restan bordes, título y pestañas
	if m.alto > 0 {
		filas := max(m.altoPanel()-4, 1)
		m.detalle = m.detalle.limitar(filas, max(m.anchoPanel()-4, 10))
	}

	// Al salir del panel se vuelve a ocultar el secret
	if m.foco != focoDetalle {
		m.detalle.secret.revelada = false
	}

	// Si ya no se ven los logs, se cierra la conexión, sin importar el motivo
	if m.flujo != nil && m.detalle.logsPod == "" {
		m.flujo.cancelar()
		m.flujo = nil
	}
	return m, cmd
}

// actualizar procesa cada mensaje
func (m model) actualizar(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	// Llega al arrancar y cada vez que se redimensiona la terminal
	case tea.WindowSizeMsg:
		m.ancho, m.alto = msg.Width, msg.Height

	case namespacesMsg:
		// Se ignora si ya se cambió a otro context
		if msg.contexto != m.kube.Contexto {
			return m, nil
		}
		// Si el cluster respondió, aunque sea con un error, hay conexión
		m.estado = conectado
		if esErrorDeRed(msg.err) {
			m.estado = sinConexion
		}
		m.err = errorAmigable(msg.err, msg.contexto)
		if msg.err == nil {
			m.header.namespace.opciones = msg.namespaces
		}

	case cargasMsg:
		// Se ignora si ya cambió el context o el namespace
		if msg.contexto == m.kube.Contexto && msg.namespace == m.header.namespace.valor {
			m.sidebar = m.sidebar.conItems(msg.tipo, msg.items, errorAmigable(msg.err, msg.contexto))

			// Cada refresco sirve también para saber si seguimos conectados
			if esErrorDeRed(msg.err) {
				m.estado = sinConexion
				return m, nil
			}
			volvio := m.estado == sinConexion
			m.estado = conectado
			if msg.err == nil {
				m.actualizado = time.Now()
			}
			if volvio {
				// Recupera los namespaces y quita el aviso de error
				return m, m.cargarNamespaces()
			}
		}

	case relojMsg:
		return m, latido()

	case listaMsg:
		return m, tea.Batch(m.cargarCargas(), esperarLista())

	case resumenMsg:
		// Solo se acepta si sigue siendo la carga elegida
		if msg.contexto != m.kube.Contexto || msg.namespace != m.header.namespace.valor ||
			msg.tipo != m.detalle.tipo || msg.nombre != m.detalle.nombre {
			return m, nil
		}

		// Un refresco solo cambia los datos; la vista se queda como está
		if !m.detalle.cargando {
			if msg.err == nil && m.detalle.err == nil {
				m.detalle = m.detalle.actualizar(msg.secciones)
			}
			return m, nil
		}

		m.detalle = detalle{tipo: msg.tipo, nombre: msg.nombre, secciones: msg.secciones, err: errorAmigable(msg.err, msg.contexto)}
		// Arranca el ciclo de refresco
		if msg.err == nil {
			m.ronda++
			return m, tea.Batch(m.cargarMetricas(), m.cargarEventos())
		}

	case logsMsg:
		// Se ignoran los flujos que ya se cerraron
		if msg.flujo != m.flujo || m.flujo == nil {
			return m, nil
		}
		m.detalle = m.detalle.agregarLogs(msg.lineas)
		if msg.fin {
			m.detalle.logsFin, m.detalle.logsErr = true, m.flujo.err
			return m, nil
		}
		return m, esperarLogs(m.flujo)

	case metricasMsg:
		// El ciclo termina si ya no se está viendo esa carga
		if msg.ronda == m.ronda && m.detalle.nombre != "" && !m.detalle.cargando {
			m.detalle = m.detalle.agregarMuestra(msg.usos, msg.err)
			return m, esperarTick(m.ronda)
		}

	case eventosMsg:
		if msg.ronda == m.ronda && m.detalle.nombre != "" && !m.detalle.cargando {
			m.detalle.eventosListos = true
			m.detalle.eventosErr = errorAmigable(msg.err, m.kube.Contexto)
			// Si falla un refresco, se conservan los que ya había
			if msg.err == nil {
				m.detalle.eventos = msg.eventos
			}
		}

	case tickMsg:
		if msg.ronda == m.ronda && m.detalle.nombre != "" && !m.detalle.cargando {
			return m, tea.Batch(m.cargarResumen(), m.cargarMetricas(), m.cargarEventos())
		}

	case descargaMsg:
		if msg.pod == m.detalle.logsPod {
			m.detalle.aviso = fmt.Sprintf("Guardado en %s (%d KB)", msg.ruta, msg.bytes/1024)
			if msg.err != nil {
				m.detalle.aviso = "Error: " + msg.err.Error()
			}
		}

	case configMsg:
		// Solo si ese configmap sigue abierto
		if msg.contexto == m.kube.Contexto && msg.namespace == m.header.namespace.valor && msg.nombre == m.detalle.config.nombre {
			m.detalle.config.llaves, m.detalle.config.cargando = msg.llaves, false
			m.detalle.config.err = errorAmigable(msg.err, msg.contexto)
		}

	case secretMsg:
		// Solo si ese secret sigue abierto
		if msg.contexto == m.kube.Contexto && msg.namespace == m.header.namespace.valor && msg.nombre == m.detalle.secret.nombre {
			m.detalle.secret.llaves, m.detalle.secret.cargando = msg.llaves, false
			m.detalle.secret.err = errorAmigable(msg.err, msg.contexto)
		}

	case clusterMsg:
		return m.recibirCluster(msg)

	case clusterTickMsg:
		if m.cluster.abierta && msg.ronda == m.cluster.ronda {
			return m, m.cargarCluster()
		}

	case tunelAbiertoMsg:
		return m.tunelAbierto(msg)

	case tunelCerradoMsg:
		return m.tunelCerrado(msg), nil

	case execMsg:
		m.err = msg.err

	case tea.MouseClickMsg:
		return m.clic(msg)

	case tea.KeyPressMsg:
		// Mientras se escribe un filtro, letras como "r" o "f" son texto
		if m.foco == focoDetalle && m.detalle.escribiendo() && msg.String() != "ctrl+c" {
			m.detalle = m.detalle.Update(msg)
			return m, nil
		}

		if m.foco == focoSidebar && m.sidebar.filtro.escribiendo && msg.String() != "ctrl+c" {
			m.sidebar = m.sidebar.Update(msg)
			return m, nil
		}

		if m.ayuda {
			return m.teclaAyuda(msg)
		}
		if m.tuneles.dialogo || m.tuneles.lista {
			return m.teclaTuneles(msg)
		}
		if msg.String() == "m" && !m.header.abierto() {
			m.sinRaton = !m.sinRaton
			return m, nil
		}
		if msg.String() == "P" && !m.header.abierto() {
			m.tuneles.lista, m.detalle.secret.revelada = true, false
			return m, nil
		}
		if m.cluster.abierta {
			return m.teclaCluster(msg)
		}
		if msg.String() == "n" && !m.header.abierto() {
			return m.abrirCluster()
		}
		if msg.String() == "?" && !m.header.abierto() {
			m.ayuda, m.detalle.secret.revelada = true, false
			return m, nil
		}

		// Con un selector abierto, los números son parte de la búsqueda
		if !m.header.abierto() {
			if nuevo, ok := m.irASeccion(msg.String()); ok {
				return nuevo, nil
			}
		}

		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit

		case "r":
			// Con un selector abierto, "r" es parte de la búsqueda
			if !m.header.abierto() {
				return m.reintentar()
			}

		case "f":
			if !m.header.abierto() {
				m.completo = !m.completo
				if m.completo {
					m.foco = focoDetalle // es lo único visible
				}
				return m, nil
			}

		case "s":
			if m.detalle.logsPod != "" && m.foco == focoDetalle {
				m.detalle.aviso = "Descargando..."
				return m, m.descargarLogs()
			}

		case "w":
			if m.detalle.logsPod != "" && m.foco == focoDetalle {
				m.detalle.ajustar = !m.detalle.ajustar
				return m, nil
			}

		case "tab":
			// En pantalla completa no hay a dónde mover el foco
			if m.completo {
				return m, nil
			}
			if !m.header.abierto() {
				m.foco = (m.foco + 1) % totalFocos
			}
			return m, nil
		}

		switch m.foco {
		case focoSidebar:
			if tipo, nombre, ok := m.sidebar.elegido(); ok && msg.String() == "enter" {
				m.detalle = detalle{tipo: tipo, nombre: nombre, cargando: true}
				return m, m.cargarResumen()
			}
			m.sidebar = m.sidebar.Update(msg)
			return m, nil

		case focoDetalle:
			// Dentro de los logs, "c" reabre con el siguiente contenedor
			if m.detalle.logsPod != "" && msg.String() == "c" {
				if pod, ok := m.detalle.cambiarContenedor(m.detalle.logsPod); ok {
					return m.abrirLogs(pod)
				}
				return m, nil
			}

			// Dentro de los logs, "p" alterna entre la ejecución actual y la anterior
			if m.detalle.logsPod != "" && msg.String() == "p" {
				for _, pod := range m.detalle.pods() {
					if pod.Nombre == m.detalle.logsPod {
						m.detalle.anterior = !m.detalle.anterior
						return m.abrirLogs(pod)
					}
				}
			}

			if nombre, esSecret, ok := m.detalle.recursoElegido(); ok && msg.String() == "enter" {
				if esSecret {
					m.detalle.secret = visorSecret{nombre: nombre, cargando: true}
					return m, m.cargarSecret(nombre)
				}
				m.detalle.config = visorConfig{nombre: nombre, cargando: true}
				return m, m.cargarConfigMap(nombre)
			}
			if pod, ok := m.detalle.podElegido(); ok {
				switch msg.String() {
				case "l", "p":
					m.detalle.anterior = msg.String() == "p"
					return m.abrirLogs(pod)
				case "t":
					return m.pedirTunel(pod), nil
				case "c":
					m.detalle.cambiarContenedor(pod.Nombre)
					return m, nil
				case "e":
					m.err = nil
					return m, m.abrirShell(pod)
				}
			}
			m.detalle = m.detalle.Update(msg)
			return m, nil
		}
		return m.teclaHeader(msg)
	}

	return m, nil
}

// teclaHeader entrega la tecla al selector que tiene el foco
func (m model) teclaHeader(tecla tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	var cambio bool

	switch m.foco {
	case focoCluster:
		if tecla.String() == "enter" {
			return m.abrirCluster()
		}

	case focoAyuda:
		if tecla.String() == "enter" {
			m.ayuda = true
		}

	case focoContexto:
		m.header.contexto, cambio = m.header.contexto.Update(tecla)
		if !cambio {
			return m, nil
		}

		if err := m.kube.CambiarContexto(m.header.contexto.valor); err != nil {
			m.err = err
			m.header.contexto.valor = m.kube.Contexto // regresa al anterior
			return m, nil
		}

		// El namespace por defecto depende del context
		m.estado = conectando
		ns := m.kube.NamespaceActual()
		m.header.namespace.valor = ns
		m.header.namespace.opciones = []string{ns}
		m.err = nil
		m.sidebar, m.detalle = m.sidebar.recargar(), detalle{}
		m.actualizado = time.Time{}
		return m, tea.Batch(m.cargarNamespaces(), m.cargarCargas())

	case focoNamespace:
		m.header.namespace, cambio = m.header.namespace.Update(tecla)
		if cambio {
			m.sidebar, m.detalle = m.sidebar.recargar(), detalle{}
			m.actualizado = time.Time{}
			return m, m.cargarCargas()
		}
	}

	return m, nil
}

// anchoPanel es lo que queda: menos el marco exterior (4) y la separación (1)
func (m model) anchoPanel() int {
	return max(m.ancho-anchoLista-5, 30)
}

// cabecera es todo lo que va encima del cuerpo
func (m model) cabecera() string {
	arriba := m.barraEstado() + "\n" + m.header.View(m.foco)
	if m.err != nil {
		arriba += "\nError: " + m.err.Error()
	}
	return arriba
}

var atajosGenerales = []atajo{
	{"1-7", "sección"},
	{"tab", "foco"},
	{"←/→", "recuadro/pestaña"},
	{"/", "buscar"},
	{"enter", "elegir"},
	{"esc", "cerrar"},
	{"f", "completa"},
	{"m", "ratón"},
	{"r", "reintentar"},
	{"?", "ayuda"},
	{"ctrl+c", "salir"},
}

var atajosCompleta = []atajo{
	{"f", "salir de pantalla completa"},
	{"←/→", "pestañas"},
	{"ctrl+c", "salir"},
}

// altoPie es el alto del pie de página: siempre una línea
const altoPie = 1

// pie es la barra de atajos, ajustada al ancho útil dentro del marco
func (m model) pie(atajos []atajo) string {
	return barraAtajos(atajos, max(m.ancho-4, 20))
}

// altoCuerpo es lo que sobra: se restan el marco (2), la cabecera y el pie
func (m model) altoCuerpo(arriba string) int {
	return max(m.alto-2-lipgloss.Height(arriba)-altoPie, 6)
}

// altoPanel es el alto del panel, normal o en pantalla completa
func (m model) altoPanel() int {
	if m.completo {
		// Marco (2), barra y pie (1)
		return max(m.alto-3-lipgloss.Height(m.barraEstado()), 6)
	}
	return m.altoCuerpo(m.cabecera())
}

func (m model) View() tea.View {
	arriba := m.cabecera()
	ayuda := m.pie(atajosGenerales)
	altoSidebar := m.altoCuerpo(arriba)

	s := lipgloss.JoinVertical(
		lipgloss.Left,
		arriba,
		lipgloss.JoinHorizontal(
			lipgloss.Top,
			m.sidebar.View(m.foco == focoSidebar, altoSidebar),
			" ",
			m.detalle.View(m.foco == focoDetalle, m.anchoPanel(), altoSidebar),
		),
		ayuda,
	)

	if m.completo {
		titulo := m.barraEstado()
		ayuda = m.pie(atajosCompleta)
		alto := max(m.alto-2-lipgloss.Height(titulo)-lipgloss.Height(ayuda), 6)

		s = lipgloss.JoinVertical(lipgloss.Left, titulo, m.detalle.View(true, max(m.ancho-4, 30), alto), ayuda)
	}

	if m.ayuda {
		s = m.vistaAyuda()
	}
	if m.cluster.abierta {
		s = m.vistaDelCluster()
	}
	if m.tuneles.dialogo || m.tuneles.lista {
		s = m.vistaDeTuneles()
	}

	// Contorno de la app: en lipgloss v2, Width y Height incluyen el borde
	marco := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Width(m.ancho).
		Height(m.alto)

	pantalla := marco.Render(s)

	// La lista desplegada se dibuja en una capa por encima del resto
	if caja, x, ok := m.header.desplegado(); ok {
		pantalla = lipgloss.NewCompositor(
			lipgloss.NewLayer(pantalla),
			lipgloss.NewLayer(caja).X(headerX+x).Y(headerY).Z(1),
		).Render()
	}

	v := tea.NewView(pantalla)
	v.AltScreen = true // usa la pantalla completa y la restaura al salir
	if !m.sinRaton {
		v.MouseMode = tea.MouseModeCellMotion // clics; la rueda se ignora
	}
	return v
}

// silenciarAvisos evita que client-go escriba encima de la pantalla
func silenciarAvisos() {
	// Cambiar la salida no basta: los errores se siguen copiando a stderr.
	// Por eso se reemplaza el logger completo por uno que descarta todo
	klog.SetLogger(logr.Discard())
}

// Ejecutar arranca la interfaz y regresa cuando el usuario sale
func Ejecutar(k *kube.Kube) error {
	silenciarAvisos()

	contextos, _, err := k.ListarContextos()
	if err != nil {
		return err
	}

	if _, err := tea.NewProgram(nuevoModelo(k, contextos)).Run(); err != nil {
		return fmt.Errorf("construir la vista: %w", err)
	}
	return nil
}
