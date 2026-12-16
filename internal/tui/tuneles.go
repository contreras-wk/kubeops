package tui

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/contreras-wk/kubeops/internal/kube"
)

// tunelActivo es un túnel junto con el lugar al que apunta
type tunelActivo struct {
	tunel     *kube.Tunel
	contexto  string
	namespace string
	pod       string
	estado    string // vacío mientras funciona
}

// vistaTuneles es el estado del diálogo para abrir y de la lista
type vistaTuneles struct {
	dialogo  bool
	lista    bool
	pod      string
	texto    string // puertos escritos en el diálogo
	abriendo bool
	err      error
	cursor   int
	activos  []tunelActivo
}

type tunelAbiertoMsg struct {
	activo tunelActivo
	err    error
}

type tunelCerradoMsg struct {
	tunel *kube.Tunel
	err   error
}

// puertosSugeridos propone el primer puerto del pod
func puertosSugeridos(pod kube.Pod) string {
	if len(pod.Puertos) == 0 {
		return ""
	}
	remoto := pod.Puertos[0]
	local := remoto
	// Los puertos menores a 1024 suelen requerir permisos de administrador
	if local < 1024 {
		local += 8000
	}
	return fmt.Sprintf("%d:%d", local, remoto)
}

func (m model) pedirTunel(pod kube.Pod) model {
	m.tuneles.dialogo, m.tuneles.abriendo, m.tuneles.err = true, false, nil
	m.tuneles.pod, m.tuneles.texto = pod.Nombre, puertosSugeridos(pod)
	return m
}

func (m model) abrirTunel(local, remoto int) tea.Cmd {
	k := *m.kube
	namespace, pod := m.header.namespace.valor, m.tuneles.pod

	return func() tea.Msg {
		t, err := k.AbrirTunel(namespace, pod, local, remoto)
		return tunelAbiertoMsg{tunelActivo{tunel: t, contexto: k.Contexto, namespace: namespace, pod: pod}, err}
	}
}

// vigilarTunel avisa cuando el túnel termina
func vigilarTunel(t *kube.Tunel) tea.Cmd {
	return func() tea.Msg { return tunelCerradoMsg{t, t.Esperar()} }
}

func (m model) tunelAbierto(msg tunelAbiertoMsg) (model, tea.Cmd) {
	m.tuneles.abriendo = false
	if msg.err != nil {
		m.tuneles.err = msg.err
		return m, nil
	}

	m.tuneles.activos = append(slices.Clone(m.tuneles.activos), msg.activo)
	m.tuneles.cursor = len(m.tuneles.activos) - 1
	// Se pasa del diálogo a la lista para ver el resultado
	if m.tuneles.dialogo {
		m.tuneles.dialogo, m.tuneles.lista = false, true
	}
	return m, vigilarTunel(msg.activo.tunel)
}

func (m model) tunelCerrado(msg tunelCerradoMsg) model {
	activos := slices.Clone(m.tuneles.activos)
	for i := range activos {
		if activos[i].tunel == msg.tunel {
			activos[i].estado = "caído"
			if msg.err != nil {
				activos[i].estado = "caído: " + msg.err.Error()
			}
		}
	}
	m.tuneles.activos = activos
	return m
}

func (m model) teclaTuneles(tecla tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	t := tecla.String()
	if t == "ctrl+c" {
		return m, tea.Quit
	}

	if m.tuneles.dialogo {
		switch t {
		case "esc":
			m.tuneles.dialogo = false
		case "backspace":
			if n := len(m.tuneles.texto); n > 0 {
				m.tuneles.texto = m.tuneles.texto[:n-1]
			}
		case "enter":
			if m.tuneles.abriendo {
				return m, nil
			}
			local, remoto, err := kube.LeerPuertos(m.tuneles.texto)
			if err != nil {
				m.tuneles.err = err
				return m, nil
			}
			m.tuneles.abriendo, m.tuneles.err = true, nil
			return m, m.abrirTunel(local, remoto)
		default:
			// Solo dígitos y el separador
			if r := []rune(tecla.Text); len(r) == 1 && (unicode.IsDigit(r[0]) && r[0] < 128 || r[0] == ':') {
				m.tuneles.texto += tecla.Text
			}
		}
		return m, nil
	}

	switch t {
	case "esc", "P":
		m.tuneles.lista = false
	case "up", "k":
		m.tuneles.cursor = max(m.tuneles.cursor-1, 0)
	case "down", "j":
		m.tuneles.cursor = min(m.tuneles.cursor+1, max(len(m.tuneles.activos)-1, 0))
	case "d":
		if i := m.tuneles.cursor; i < len(m.tuneles.activos) {
			m.tuneles.activos[i].tunel.Cerrar()
			m.tuneles.activos = slices.Delete(slices.Clone(m.tuneles.activos), i, i+1)
			m.tuneles.cursor = max(min(i, len(m.tuneles.activos)-1), 0)
		}
	}
	return m, nil
}

func (m model) vistaDeTuneles() string {
	v := m.tuneles

	if v.dialogo {
		s := "KubeOps · Nuevo port-forward\n\n" +
			"Context:    " + m.kube.Contexto + "\n" +
			"Namespace:  " + m.header.namespace.valor + "\n" +
			"Pod:        " + v.pod + "\n\n" +
			"Puertos (local:remoto): " + v.texto + "█\n"
		if v.abriendo {
			s += "\nAbriendo..."
		}
		if v.err != nil {
			s += "\nError: " + v.err.Error()
		}
		return s + "\n\nenter: abrir · esc: cancelar"
	}

	lineas := []string{fmt.Sprintf("KubeOps · Port-forward (%d)", len(v.activos)), ""}
	if len(v.activos) == 0 {
		lineas = append(lineas, "No hay túneles. En la pestaña Pods, presiona t sobre un pod.")
	}

	filas := max(m.alto-6, 1)
	inicio := max(v.cursor-filas+1, 0)
	for i := inicio; i < min(inicio+filas, len(v.activos)); i++ {
		a, marca := v.activos[i], " "
		if i == v.cursor {
			marca = ">"
		}
		estado, salud := a.estado, kube.Mal
		if estado == "" {
			estado, salud = "activo", kube.Bien
		}
		texto := fmt.Sprintf("localhost:%-5d → %d  %s/%s/%s  %s",
			a.tunel.Local, a.tunel.Remoto, a.contexto, a.namespace, a.pod, estado)
		lineas = append(lineas, marca+" "+punto(salud)+" "+recortar(texto, max(m.ancho-8, 20)))
	}

	lineas = append(lineas, "", "d: cerrar túnel · esc: volver (siguen abiertos) · ctrl+c: salir")
	return strings.Join(lineas, "\n")
}

// indicadorTuneles recuerda en el título que hay túneles abiertos
func (m model) indicadorTuneles() string {
	if len(m.tuneles.activos) == 0 {
		return ""
	}
	return fmt.Sprintf("   ⇄ %d port-forward (P)", len(m.tuneles.activos))
}
