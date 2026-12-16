package kube

import (
	"context"
	"fmt"
	"slices"
	"strings"

	batchv1 "k8s.io/api/batch/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// Salud resume de un vistazo cómo está una carga
type Salud int

const (
	Bien     Salud = iota
	Mal            // faltan réplicas o el último job falló
	Inactivo       // escalada a cero o suspendida
)

// Item es un elemento de la lista lateral
type Item struct {
	Nombre string
	Info   string // réplicas o última ejecución
	Salud  Salud
}

// ListarCargas devuelve los elementos de un tipo en el namespace
func (k *Kube) ListarCargas(ctx context.Context, namespace string, tipo Tipo) ([]Item, error) {
	client, err := k.cliente()
	if err != nil {
		return nil, err
	}
	return listarCargas(ctx, client, namespace, tipo)
}

func replicas(nombre string, listas, deseadas int32) Item {
	item := Item{Nombre: nombre, Info: fmt.Sprintf("%d/%d", listas, deseadas)}
	switch {
	case deseadas == 0:
		item.Salud = Inactivo
	case listas < deseadas:
		item.Salud = Mal
	}
	return item
}

// deseadas trata el puntero vacío como lo hace Kubernetes: una réplica
func deseadas(r *int32) int32 {
	if r == nil {
		return 1
	}
	return *r
}

func listarCargas(ctx context.Context, client kubernetes.Interface, namespace string, tipo Tipo) ([]Item, error) {
	var items []Item
	var err error
	opciones := metav1.ListOptions{}

	switch tipo {
	case Deployment:
		lista, e := client.AppsV1().Deployments(namespace).List(ctx, opciones)
		if err = e; e == nil {
			for _, x := range lista.Items {
				item := replicas(x.Name, x.Status.ReadyReplicas, deseadas(x.Spec.Replicas))
				items = append(items, item)
			}
		}
	case StatefulSet:
		lista, e := client.AppsV1().StatefulSets(namespace).List(ctx, opciones)
		if err = e; e == nil {
			for _, x := range lista.Items {
				item := replicas(x.Name, x.Status.ReadyReplicas, deseadas(x.Spec.Replicas))
				items = append(items, item)
			}
		}
	case DaemonSet:
		lista, e := client.AppsV1().DaemonSets(namespace).List(ctx, opciones)
		if err = e; e == nil {
			for _, x := range lista.Items {
				item := replicas(x.Name, x.Status.NumberReady, x.Status.DesiredNumberScheduled)
				items = append(items, item)
			}
		}
	case CronJob:
		items, err = listarCronJobs(ctx, client, namespace)
	}

	if err != nil {
		return nil, fmt.Errorf("listar %ss: %w", tipo, err)
	}
	slices.SortFunc(items, func(a, b Item) int { return strings.Compare(a.Nombre, b.Nombre) })
	return items, nil
}

func listarCronJobs(ctx context.Context, client kubernetes.Interface, namespace string) ([]Item, error) {
	lista, err := client.BatchV1().CronJobs(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	// El último job de cada cronjob. Sin permiso para verlos, no se marca fallo
	ultimos := make(map[string]batchv1.Job)
	if jobs, err := client.BatchV1().Jobs(namespace).List(ctx, metav1.ListOptions{}); err == nil {
		for _, j := range jobs.Items {
			for _, o := range j.OwnerReferences {
				previo, hay := ultimos[o.Name]
				if o.Kind == string(CronJob) && (!hay || previo.CreationTimestamp.Before(&j.CreationTimestamp)) {
					ultimos[o.Name] = j
				}
			}
		}
	}

	var items []Item
	for _, x := range lista.Items {
		item := Item{Nombre: x.Name, Info: "nunca"}
		if t := x.Status.LastScheduleTime; t != nil {
			item.Info = hace(t.Time)
		}
		if j, ok := ultimos[x.Name]; ok && estadoJob(j) == "FALLIDO" {
			item.Salud = Mal
		}
		if x.Spec.Suspend != nil && *x.Spec.Suspend {
			item.Info, item.Salud = "suspendido", Inactivo
		}
		items = append(items, item)
	}
	return items, nil
}
