package tui

import (
	"os/exec"

	tea "charm.land/bubbletea/v2"
	"github.com/contreras-wk/kubeops/internal/kube"
)

// execMsg llega al cerrar el shell
type execMsg struct{ err error }

// abrirShell pausa la interfaz y ejecuta kubectl exec en la terminal
func (m model) abrirShell(pod kube.Pod) tea.Cmd {
	comando := exec.Command("kubectl",
		"--context", m.kube.Contexto,
		"--namespace", m.header.namespace.valor,
		"exec", "-it", pod.Nombre,
		"--container", pod.Contenedor,
		"--", "sh")

	return tea.ExecProcess(comando, func(err error) tea.Msg {
		return execMsg{err}
	})
}
