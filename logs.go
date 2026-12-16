package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
)

const (
	lineasIniciales = 200  // las que se piden al abrir
	maxLineas       = 2000 // las que se conservan en memoria
)

// flujoLogs es una conexión abierta con los logs de un contenedor
type flujoLogs struct {
	lineas   chan string
	cancelar context.CancelFunc
	err      error // se lee solo después de que se cierra el canal
}

// seguirLogs lee los logs en una goroutine y los manda por el canal
func seguirLogs(k Kube, namespace, pod, contenedor string, anterior bool) *flujoLogs {
	ctx, cancelar := context.WithCancel(context.Background())
	f := &flujoLogs{lineas: make(chan string, 100), cancelar: cancelar}

	go func() {
		defer close(f.lineas)
		defer cancelar()
		f.err = k.SeguirLogs(ctx, namespace, pod, contenedor, anterior, f.lineas)
	}()

	return f
}

// SeguirLogs envía cada línea a salida, como "kubectl logs -f"
func (k *Kube) SeguirLogs(ctx context.Context, namespace, pod, contenedor string, anterior bool, salida chan<- string) error {
	client, err := k.cliente()
	if err != nil {
		return err
	}

	ultimas := int64(lineasIniciales)
	flujo, err := client.CoreV1().Pods(namespace).GetLogs(pod, &corev1.PodLogOptions{
		Container: contenedor,
		TailLines: &ultimas,
		// La ejecución anterior ya terminó: no hay nada que seguir
		Follow:   !anterior,
		Previous: anterior,
	}).Stream(ctx)
	// El API responde BadRequest si el contenedor nunca se ha reiniciado
	if anterior && apierrors.IsBadRequest(err) {
		return fmt.Errorf("no hay una ejecución anterior: %w", err)
	}
	if err != nil {
		return fmt.Errorf("abrir logs: %w", err)
	}
	defer flujo.Close()

	limpiar := strings.NewReplacer("\r", "", "\n", "", "\t", "    ")
	lector := bufio.NewReader(flujo)

	for {
		linea, err := lector.ReadString('\n')
		if linea != "" {
			// Se quitan colores y caracteres que desacomodan la pantalla
			select {
			case salida <- limpiar.Replace(ansi.Strip(linea)):
			case <-ctx.Done(): // se cerró la vista
				return nil
			}
		}

		if errors.Is(err, io.EOF) || ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return fmt.Errorf("leer logs: %w", err)
		}
	}
}

// logsMsg trae las líneas nuevas de un flujo
type logsMsg struct {
	flujo  *flujoLogs
	lineas []string
	fin    bool
}

// esperarLogs bloquea hasta que haya al menos una línea
func esperarLogs(f *flujoLogs) tea.Cmd {
	return func() tea.Msg {
		linea, abierto := <-f.lineas
		if !abierto {
			return logsMsg{flujo: f, fin: true}
		}

		// Junta las que ya estén esperando para no redibujar por cada una
		lineas := []string{linea}
		for len(lineas) < lineasIniciales {
			select {
			case linea, abierto = <-f.lineas:
				if !abierto {
					return logsMsg{flujo: f, lineas: lineas, fin: true}
				}
				lineas = append(lineas, linea)
			default:
				return logsMsg{flujo: f, lineas: lineas}
			}
		}
		return logsMsg{flujo: f, lineas: lineas}
	}
}

// abrirLogs cierra el flujo anterior y abre el del contenedor elegido
func (m model) abrirLogs(pod Pod) (model, tea.Cmd) {
	if m.flujo != nil {
		m.flujo.cancelar()
	}

	m.detalle.logsPod, m.detalle.logsContenedor = pod.Nombre, pod.Contenedor
	m.detalle = m.detalle.reanudar()
	m.detalle.logs, m.detalle.logsErr, m.detalle.logsFin = nil, nil, false

	m.flujo = seguirLogs(*m.kube, m.header.namespace.valor, pod.Nombre, pod.Contenedor, m.detalle.anterior)
	return m, esperarLogs(m.flujo)
}

// agregarLogs guarda las líneas recibidas
func (d detalle) agregarLogs(nuevas []string) detalle {
	d.logs = append(d.logs, nuevas...)
	d.logs = d.logs[max(len(d.logs)-maxLineas, 0):]

	if d.pausado {
		d.nuevas += len(nuevas)
	}
	return d
}

// cambiarContenedor pasa al siguiente contenedor del pod indicado
func (d detalle) cambiarContenedor(nombre string) (Pod, bool) {
	pods := d.pods()
	for i, p := range pods {
		if p.Nombre != nombre || len(p.Contenedores) < 2 {
			continue
		}
		siguiente := (slices.Index(p.Contenedores, p.Contenedor) + 1) % len(p.Contenedores)
		// pods comparte memoria con las secciones, así que el cambio se conserva
		pods[i].Contenedor = p.Contenedores[siguiente]
		return pods[i], true
	}
	return Pod{}, false
}
