package kube

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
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

// Eventos devuelve los de la carga, sus ReplicaSets o Jobs y sus pods
func (k *Kube) Eventos(ctx context.Context, namespace string, tipo Tipo, nombre string, ancho int) ([]Evento, error) {
	client, err := k.cliente()
	if err != nil {
		return nil, err
	}

	c, err := obtenerCarga(ctx, client, namespace, tipo, nombre)
	if err != nil {
		return nil, err
	}
	if c.errHijos != nil {
		return nil, c.errHijos
	}

	lista, err := client.CoreV1().Events(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listar eventos: %w", err)
	}

	var eventos []Evento
	for _, e := range lista.Items {
		objeto := e.InvolvedObject
		referencia := objeto.Kind + "/" + objeto.Name
		propio := referencia == string(tipo)+"/"+nombre || slices.Contains(c.hijos, referencia)

		// Se compara por nombre para incluir también los pods ya borrados
		if objeto.Kind == "Pod" {
			propio = slices.ContainsFunc(c.duenios, func(d string) bool { return esPodDe(objeto.Name, d) })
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
