package main

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/duration"
)

// Evento es algo que Kubernetes registró sobre un recurso
type Evento struct {
	Fecha   time.Time
	Alerta  bool // tipo Warning
	Objeto  string
	Motivo  string
	Veces   int32
	Mensaje []string // ya partido en líneas
}

// Eventos devuelve los del deployment, sus ReplicaSets y sus pods
func (k *Kube) Eventos(ctx context.Context, namespace, nombre string, ancho int) ([]Evento, error) {
	client, err := k.cliente()
	if err != nil {
		return nil, err
	}

	d, err := client.AppsV1().Deployments(namespace).Get(ctx, nombre, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("obtener deployment: %w", err)
	}
	selector, err := metav1.LabelSelectorAsSelector(d.Spec.Selector)
	if err != nil {
		return nil, err
	}

	replicaSets, err := client.AppsV1().ReplicaSets(namespace).List(ctx, metav1.ListOptions{LabelSelector: selector.String()})
	if err != nil {
		return nil, fmt.Errorf("listar replicasets: %w", err)
	}

	lista, err := client.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listar eventos: %w", err)
	}

	var eventos []Evento
	for _, e := range lista.Items {
		objeto := e.InvolvedObject
		propio := objeto.Kind == "Deployment" && objeto.Name == nombre

		// Los pods se llaman como su ReplicaSet más un sufijo,
		// así se incluyen también los que ya se borraron
		for _, rs := range replicaSets.Items {
			propio = propio ||
				(objeto.Kind == "ReplicaSet" && objeto.Name == rs.Name) ||
				(objeto.Kind == "Pod" && strings.HasPrefix(objeto.Name, rs.Name+"-"))
		}
		if !propio {
			continue
		}

		mensaje := ansi.Wordwrap(ansi.Strip(e.Message), ancho, "")
		eventos = append(eventos, Evento{
			Fecha:   fechaEvento(e),
			Alerta:  e.Type == corev1.EventTypeWarning,
			Objeto:  objeto.Kind + "/" + objeto.Name,
			Motivo:  e.Reason,
			Veces:   vecesEvento(e),
			Mensaje: strings.Split(ansi.Hardwrap(mensaje, ancho, true), "\n"),
		})
	}

	// Los más recientes primero
	slices.SortFunc(eventos, func(a, b Evento) int { return b.Fecha.Compare(a.Fecha) })
	return eventos, nil
}

// Kubernetes guarda la fecha y el conteo en campos distintos según quién emite
func fechaEvento(e corev1.Event) time.Time {
	switch {
	case e.Series != nil:
		return e.Series.LastObservedTime.Time
	case !e.LastTimestamp.IsZero():
		return e.LastTimestamp.Time
	case !e.EventTime.IsZero():
		return e.EventTime.Time
	}
	return e.CreationTimestamp.Time
}

func vecesEvento(e corev1.Event) int32 {
	if e.Series != nil {
		return e.Series.Count
	}
	return max(e.Count, 1)
}

// eventosMsg trae los eventos; ronda identifica el ciclo que los pidió
type eventosMsg struct {
	ronda   int
	eventos []Evento
	err     error
}

func (m model) cargarEventos() tea.Cmd {
	k, ronda := *m.kube, m.ronda
	namespace, nombre := m.header.namespace.valor, m.detalle.nombre
	ancho := max(m.ancho-53, 40)

	return func() tea.Msg {
		ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()

		eventos, err := k.Eventos(ctx, namespace, nombre, ancho)
		return eventosMsg{ronda: ronda, eventos: eventos, err: err}
	}
}

// listaEventos dibuja la pestaña Eventos
func (d detalle) listaEventos() []string {
	switch {
	case d.eventosErr != nil:
		return []string{"", "Error: " + d.eventosErr.Error()}
	case d.eventos == nil && !d.eventosListos:
		return []string{"", "Cargando eventos..."}
	case len(d.eventos) == 0:
		return []string{"", "Sin eventos recientes"}
	}

	var lineas []string
	for _, e := range d.eventos {
		marca := " "
		if e.Alerta {
			marca = "⚠"
		}

		titulo := fmt.Sprintf("%s hace %s  %s  %s", marca, duration.HumanDuration(time.Since(e.Fecha)), e.Motivo, e.Objeto)
		if e.Veces > 1 {
			titulo += fmt.Sprintf("  (x%d)", e.Veces)
		}

		lineas = append(lineas, "", titulo)
		for _, l := range e.Mensaje {
			lineas = append(lineas, "    "+l)
		}
	}
	return lineas
}
