package tui

import (
	"context"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/contreras-wk/kubeops/internal/kube"
)

// configMsg es el contenido de un configmap
type configMsg struct {
	contexto  string
	namespace string
	nombre    string
	llaves    []kube.Llave
	err       error
}

func (m model) cargarConfigMap(nombre string) tea.Cmd {
	k := *m.kube
	namespace := m.header.namespace.valor
	// Las líneas largas se parten según el ancho actual del panel
	ancho := max(m.anchoPanel()-4, 40)

	return func() tea.Msg {
		ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()

		llaves, err := k.ConfigMap(ctx, namespace, nombre, ancho)
		return configMsg{contexto: k.Contexto, namespace: namespace, nombre: nombre, llaves: llaves, err: err}
	}
}

// visorConfig son los datos del configmap abierto
type visorConfig struct {
	nombre   string // vacío si no hay ninguno abierto
	llaves   []kube.Llave
	filtro   filtro
	inicio   int
	cargando bool
	err      error
}

func (v visorConfig) Update(tecla tea.KeyPressMsg) visorConfig {
	f, usada := v.filtro.Update(tecla)
	if usada {
		if f.texto != v.filtro.texto {
			v.inicio = 0
		}
		v.filtro = f
		return v
	}

	ultimo := max(len(v.contenido())-1, 0)
	switch tecla.String() {
	case "up", "k":
		v.inicio = max(v.inicio-1, 0)
	case "down", "j":
		v.inicio = min(v.inicio+1, ultimo)
	case "pgup":
		v.inicio = max(v.inicio-10, 0)
	case "pgdown":
		v.inicio = min(v.inicio+10, ultimo)
	case "esc":
		return visorConfig{}
	}
	return v
}

// contenido une los archivos que pasan el filtro
func (v visorConfig) contenido() []string {
	var lineas []string
	for _, l := range v.filtro.aplicar(v.llaves) {
		lineas = append(lineas, "── "+l.Nombre+" ──")
		lineas = append(lineas, l.Lineas...)
		lineas = append(lineas, "")
	}
	return lineas
}

func (v visorConfig) lineas(filas int) []string {
	switch {
	case v.cargando:
		return []string{"Cargando..."}
	case v.err != nil:
		return []string{"Error: " + v.err.Error()}
	}

	contenido := v.contenido()
	if len(contenido) == 0 {
		contenido = []string{"Sin llaves que mostrar"}
	}
	contenido = contenido[min(v.inicio, len(contenido)-1):]

	// La primera fila es siempre el filtro
	lineas := append([]string{v.filtro.vista()}, contenido...)
	return lineas[:min(len(lineas), filas)]
}

// configMaps devuelve los nombres que referencia el deployment
func (d detalle) configMaps() []string {
	for _, s := range d.secciones {
		if s.Titulo == "ConfigMaps" {
			return s.Lineas
		}
	}
	return nil
}

// secretos devuelve los nombres que referencia el deployment
func (d detalle) secretos() []string {
	for _, s := range d.secciones {
		if s.Titulo == "Secrets" {
			return s.Lineas
		}
	}
	return nil
}

// elegibles es cuántos recursos recorre el cursor: configmaps y después secrets
func (d detalle) elegibles() int {
	return len(d.configMaps()) + len(d.secretos())
}

// recursoElegido devuelve el recurso resaltado en la pestaña Config
func (d detalle) recursoElegido() (nombre string, esSecret, ok bool) {
	if pestanas[d.tab].nombre != "Config" || d.config.nombre != "" || d.secret.nombre != "" || d.cmCursor >= d.elegibles() {
		return "", false, false
	}
	if n := len(d.configMaps()); d.cmCursor >= n {
		return d.secretos()[d.cmCursor-n], true, true
	}
	return d.configMaps()[d.cmCursor], false, true
}

// filaCursor es la línea donde queda el recurso resaltado
func (d detalle) filaCursor() int {
	n := len(d.configMaps())
	if d.cmCursor < n {
		return 2 + d.cmCursor // espacio y título de ConfigMaps
	}
	// Se saltan los configmaps (o "Ninguno"), un espacio y el título de Secrets
	return 4 + max(n, 1) + d.cmCursor - n
}

// listaConfig dibuja la pestaña Config con el mismo formato de las tablas: títulos
// en gris y la fila elegida con el fondo de acento en todo el ancho
func (d detalle) listaConfig(ancho int) []string {
	lineas := d.textoSecciones(pestanas[d.tab].secciones)

	// Los títulos de sección son las únicas líneas sin sangría
	for i, l := range lineas {
		if l != "" && !strings.HasPrefix(l, " ") {
			lineas[i] = encabezadoGris("  " + strings.ToUpper(l))
		}
	}

	if fila := d.filaCursor(); d.cmCursor < d.elegibles() && fila < len(lineas) {
		texto := strings.TrimPrefix(lineas[fila], "  ") + "  [enter: ver]"
		lineas[fila] = filaSinPunto(true, texto, ancho)
	}
	return lineas
}
