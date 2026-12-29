package tui

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/contreras-wk/kubeops/internal/kube"
)

// Todas las filas, elegida o no, deben medir lo mismo que el encabezado, o el
// fondo de la fila elegida se desalinea
func TestFilasDeLaTablaMidenLoMismo(t *testing.T) {
	cols := []columna{{"POD", 20, false}, {"LISTOS", 6, true}}
	const ancho = 40

	filas := []string{
		encabezado(cols, anchoMarca),
		filaTabla(false, kube.Bien, celdas(cols, "api-0", "1/1"), ancho),
		filaTabla(true, kube.Mal, celdas(cols, "un-nombre-muy-largo-que-no-cabe-en-la-columna", "0/1"), ancho),
		filaTabla(false, kube.Inactivo, celdas(cols, "日本語-pod", "0/0"), ancho),
	}
	// El encabezado no se rellena hasta el borde: se compara solo su contenido
	base := lipgloss.Width(filas[1])
	for i, f := range filas[1:] {
		if got := lipgloss.Width(f); got != base {
			t.Errorf("fila %d mide %d, y la primera %d: %q", i+1, got, base, ansi.Strip(f))
		}
	}
	if base != ancho {
		t.Errorf("las filas miden %d; se esperaban %d", base, ancho)
	}
}

func TestEncabezadoAlineadoConLasCeldas(t *testing.T) {
	cols := []columna{{"POD", 10, false}, {"LISTOS", 6, true}}
	cab := ansi.Strip(encabezado(cols, anchoMarca))
	fila := ansi.Strip(filaTabla(false, kube.Bien, celdas(cols, "api", "1/1"), 30))

	// Una columna alineada a la derecha termina donde termina su título
	// Las posiciones se miden en columnas de pantalla, no en bytes: el punto ocupa 3
	fin := func(texto, buscado string) int {
		return lipgloss.Width(texto[:strings.Index(texto, buscado)+len(buscado)])
	}
	if fin(cab, "LISTOS") != fin(fila, "1/1") {
		t.Errorf("la columna derecha no cuadra:\n%q\n%q", cab, fila)
	}
	if !strings.HasPrefix(fila, "  ● api") {
		t.Errorf("la fila debería empezar con el punto: %q", fila)
	}
}

// En la tabla sin punto, la fila elegida y las demás miden lo mismo y el
// encabezado cuadra con las celdas
func TestFilaSinPunto(t *testing.T) {
	cols := []columna{{"POD", 10, false}, {"LISTOS", 6, true}}
	const ancho = 30

	normal := filaSinPunto(false, celdas(cols, "api", "1/1"), ancho)
	elegida := filaSinPunto(true, celdas(cols, "api", "1/1"), ancho)
	if lipgloss.Width(elegida) != ancho {
		t.Errorf("la fila elegida mide %d; se esperaban %d", lipgloss.Width(elegida), ancho)
	}
	if !strings.HasPrefix(ansi.Strip(elegida), "> api") || !strings.HasPrefix(normal, "  api") {
		t.Errorf("cursor mal dibujado: %q / %q", ansi.Strip(elegida), normal)
	}
	if strings.Contains(ansi.Strip(elegida), "●") || strings.Contains(ansi.Strip(normal), "●") {
		t.Error("la tabla sin punto no debe dibujarlo")
	}

	cab := ansi.Strip(encabezado(cols, anchoCursor))
	if strings.Index(cab, "LISTOS")+len("LISTOS") != strings.Index(ansi.Strip(normal), "1/1")+len("1/1") {
		t.Errorf("la columna derecha no cuadra:\n%q\n%q", cab, ansi.Strip(normal))
	}
}

// En Config, los títulos van en mayúsculas y la fila elegida (ConfigMap o Secret)
// ocupa todo el ancho
func TestListaConfigConFormatoDeTabla(t *testing.T) {
	tab := 0
	for i, p := range pestanas {
		if p.nombre == "Config" {
			tab = i
		}
	}
	d := detalle{nombre: "api", tab: tab, secciones: []kube.Seccion{
		{Titulo: "ConfigMaps", Lineas: []string{"app-conf", "otro-conf"}},
		{Titulo: "Secrets", Lineas: []string{"db-secret"}},
		{Titulo: "Volúmenes (PVC)", Lineas: []string{"datos-pvc"}},
	}}
	const ancho = 50

	for cursor, esperado := range []string{"app-conf", "otro-conf", "db-secret"} {
		d.cmCursor = cursor
		var elegida []string
		for _, l := range d.listaConfig(ancho) {
			if strings.HasPrefix(ansi.Strip(l), "> ") {
				elegida = append(elegida, l)
			}
		}
		if len(elegida) != 1 || !strings.Contains(ansi.Strip(elegida[0]), esperado) {
			t.Fatalf("cursor %d: se esperaba una fila elegida con %q, hay %q", cursor, esperado, elegida)
		}
		if lipgloss.Width(elegida[0]) != ancho {
			t.Errorf("cursor %d: la fila elegida mide %d; se esperaban %d", cursor, lipgloss.Width(elegida[0]), ancho)
		}
	}

	texto := ansi.Strip(strings.Join(d.listaConfig(ancho), "\n"))
	for _, titulo := range []string{"CONFIGMAPS", "SECRETS", "VOLÚMENES (PVC)"} {
		if !strings.Contains(texto, titulo) {
			t.Errorf("falta el título %q:\n%s", titulo, texto)
		}
	}
}

// La pantalla del cluster muestra la IP de cada nodo, una sola fila elegida y
// ninguna línea más ancha que la pantalla
func TestVistaDelClusterConIP(t *testing.T) {
	m := modeloDePrueba()
	m.ancho, m.alto = 140, 30
	m.kube = &kube.Kube{Contexto: "prueba"}
	m.cluster = vistaCluster{abierta: true, cursor: 1, datos: kube.Cluster{
		Servidor: "https://10.0.0.1", Version: "v1.30.0",
		Nodos: []kube.Nodo{
			{Nombre: "nodo-a", IP: "10.0.0.11", Estado: "Ready", Roles: "control-plane", Edad: "5d", Version: "v1.30.0"},
			{Nombre: "nodo-b", IP: "10.0.0.12", Estado: "Ready", Roles: "<none>", Edad: "5d", Version: "v1.30.0"},
		},
	}}

	vista := ansi.Strip(m.vistaDelCluster())
	for _, esperado := range []string{"IP", "10.0.0.11", "10.0.0.12", "> nodo-b"} {
		if !strings.Contains(vista, esperado) {
			t.Errorf("falta %q en:\n%s", esperado, vista)
		}
	}
	if strings.Contains(vista, "> nodo-a") {
		t.Error("el cursor está en el segundo nodo, no en el primero")
	}
	for _, l := range strings.Split(vista, "\n") {
		if lipgloss.Width(l) > m.ancho-4 {
			t.Errorf("la línea mide %d y la pantalla %d: %q", lipgloss.Width(l), m.ancho-4, l)
		}
	}
}
