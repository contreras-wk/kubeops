package tui

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/contreras-wk/kubeops/internal/kube"
)

const (
	intervalo   = 5 * time.Second
	maxMuestras = 30
)

// metricasMsg es una muestra; ronda identifica el ciclo que la pidió
type metricasMsg struct {
	ronda int
	usos  map[string]kube.Uso
	err   error
}

// tickMsg avisa que toca pedir otra muestra
type tickMsg struct{ ronda int }

func (m model) cargarMetricas() tea.Cmd {
	k, ronda := *m.kube, m.ronda
	namespace := m.header.namespace.valor

	return func() tea.Msg {
		ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()

		usos, err := k.Metricas(ctx, namespace)
		return metricasMsg{ronda: ronda, usos: usos, err: err}
	}
}

func esperarTick(ronda int) tea.Cmd {
	return tea.Tick(intervalo, func(time.Time) tea.Msg {
		return tickMsg{ronda}
	})
}

// agregarMuestra guarda el consumo actual y su historial
func (d detalle) agregarMuestra(usos map[string]kube.Uso, err error) detalle {
	d.metricasErr = err
	if err != nil {
		return d
	}

	if d.historia == nil {
		d.historia = make(map[string][]kube.Uso)
	}
	for _, p := range d.pods() {
		if uso, ok := usos[p.Nombre]; ok {
			h := append(d.historia[p.Nombre], uso)
			d.historia[p.Nombre] = h[max(len(h)-maxMuestras, 0):]
		}
	}
	return d
}

// top dibuja el consumo de cada pod, del que más CPU usa al que menos
func (d detalle) top() []string {
	if d.metricasErr != nil {
		return []string{"", "Error: " + d.metricasErr.Error()}
	}
	if len(d.historia) == 0 {
		return []string{"", "Esperando métricas..."}
	}

	ultimo := func(p kube.Pod) kube.Uso {
		h := d.historia[p.Nombre]
		if len(h) == 0 {
			return kube.Uso{}
		}
		return h[len(h)-1]
	}

	// Se ordena una copia para no mover las filas de la pestaña Pods
	pods := slices.Clone(d.pods())
	slices.SortFunc(pods, func(a, b kube.Pod) int {
		return cmp.Compare(ultimo(b).CPU, ultimo(a).CPU)
	})

	var lineas []string
	for _, p := range pods {
		var cpus, memorias []int64
		for _, u := range d.historia[p.Nombre] {
			cpus = append(cpus, u.CPU)
			memorias = append(memorias, u.Memoria)
		}

		uso := ultimo(p)
		lineas = append(lineas, "", p.Nombre,
			fmt.Sprintf("  CPU %s %s  %s", barraUso(uso.CPU, p.LimiteCPU),
				textoUso(uso.CPU, p.LimiteCPU, "m", 1), grafica(cpus)),
			fmt.Sprintf("  MEM %s %s  %s", barraUso(uso.Memoria, p.LimiteMemoria),
				textoUso(uso.Memoria, p.LimiteMemoria, "Mi", 1<<20), grafica(memorias)))

		if p.GPUs > 0 {
			lineas = append(lineas, fmt.Sprintf("  GPU asignadas: %d", p.GPUs))
		}
	}
	return lineas
}

// barraUso dibuja qué parte del límite se está usando
func barraUso(uso, limite int64) string {
	const ancho = 15
	llenos := 0
	if limite > 0 {
		llenos = int(min(uso*ancho/limite, ancho))
	}
	return strings.Repeat("█", llenos) + strings.Repeat("░", ancho-llenos)
}

func textoUso(uso, limite int64, unidad string, divisor int64) string {
	if limite == 0 {
		return fmt.Sprintf("%d%s (sin límite)", uso/divisor, unidad)
	}
	return fmt.Sprintf("%d/%d%s %d%%", uso/divisor, limite/divisor, unidad, uso*100/limite)
}

// grafica dibuja el historial, escalado a su valor más alto
func grafica(valores []int64) string {
	if len(valores) == 0 {
		return ""
	}

	niveles := []rune("▁▂▃▄▅▆▇█")
	tope := max(slices.Max(valores), 1)

	var s strings.Builder
	for _, v := range valores {
		s.WriteRune(niveles[v*int64(len(niveles)-1)/tope])
	}
	return s.String()
}
