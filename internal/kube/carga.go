package kube

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/duration"
	"k8s.io/client-go/kubernetes"
)

// Tipo es la clase de carga de trabajo; su valor es el "kind" de Kubernetes
type Tipo string

const (
	Deployment  Tipo = "Deployment"
	StatefulSet Tipo = "StatefulSet"
	DaemonSet   Tipo = "DaemonSet"
	CronJob     Tipo = "CronJob"
)

// Tipos en el orden en que los recorre la interfaz
var Tipos = []Tipo{Deployment, StatefulSet, DaemonSet, CronJob}

// carga reúne lo que necesitamos de cualquier tipo, ya con la misma forma
type carga struct {
	plantilla corev1.PodTemplateSpec
	selector  string   // de sus pods; vacío si todavía no tiene
	general   []string // líneas propias de cada tipo
	secciones []Seccion
	volumenes []string // PVC que un StatefulSet crea por réplica

	hijos    []string // ReplicaSets o Jobs, como "Kind/nombre"
	duenios  []string // nombres con los que empiezan sus pods
	errHijos error
}

func obtenerCarga(ctx context.Context, client kubernetes.Interface, namespace string, tipo Tipo, nombre string) (carga, error) {
	var c carga
	var selector *metav1.LabelSelector
	get := metav1.GetOptions{}

	switch tipo {
	case Deployment:
		d, err := client.AppsV1().Deployments(namespace).Get(ctx, nombre, get)
		if err != nil {
			return c, fmt.Errorf("obtener deployment: %w", err)
		}
		c.plantilla, selector = d.Spec.Template, d.Spec.Selector
		c.general = []string{fmt.Sprintf("Réplicas listas: %d de %d", d.Status.ReadyReplicas, d.Status.Replicas)}

	case StatefulSet:
		s, err := client.AppsV1().StatefulSets(namespace).Get(ctx, nombre, get)
		if err != nil {
			return c, fmt.Errorf("obtener statefulset: %w", err)
		}
		c.plantilla, selector = s.Spec.Template, s.Spec.Selector
		c.general = []string{fmt.Sprintf("Réplicas listas: %d de %d", s.Status.ReadyReplicas, s.Status.Replicas)}
		for _, v := range s.Spec.VolumeClaimTemplates {
			c.volumenes = append(c.volumenes, v.Name+" (uno por réplica)")
		}
		c.duenios = []string{nombre}

	case DaemonSet:
		d, err := client.AppsV1().DaemonSets(namespace).Get(ctx, nombre, get)
		if err != nil {
			return c, fmt.Errorf("obtener daemonset: %w", err)
		}
		c.plantilla, selector = d.Spec.Template, d.Spec.Selector
		c.general = []string{fmt.Sprintf("Nodos listos: %d de %d", d.Status.NumberReady, d.Status.DesiredNumberScheduled)}
		c.duenios = []string{nombre}

	case CronJob:
		return obtenerCronJob(ctx, client, namespace, nombre)

	default:
		return c, fmt.Errorf("tipo no soportado: %s", tipo)
	}

	s, err := metav1.LabelSelectorAsSelector(selector)
	if err != nil {
		return c, err
	}
	c.selector = s.String()

	// Un Deployment no crea sus pods directamente, sino por ReplicaSets
	if tipo == Deployment {
		lista, err := client.AppsV1().ReplicaSets(namespace).List(ctx, metav1.ListOptions{LabelSelector: c.selector})
		if err != nil {
			c.errHijos = fmt.Errorf("listar replicasets: %w", err)
			return c, nil
		}
		for _, rs := range lista.Items {
			c.hijos = append(c.hijos, "ReplicaSet/"+rs.Name)
			c.duenios = append(c.duenios, rs.Name)
		}
	}
	return c, nil
}

// obtenerCronJob: sus pods pertenecen a los Jobs que va creando
func obtenerCronJob(ctx context.Context, client kubernetes.Interface, namespace, nombre string) (carga, error) {
	var c carga

	cj, err := client.BatchV1().CronJobs(namespace).Get(ctx, nombre, metav1.GetOptions{})
	if err != nil {
		return c, fmt.Errorf("obtener cronjob: %w", err)
	}
	c.plantilla = cj.Spec.JobTemplate.Spec.Template

	estado := "activo"
	if cj.Spec.Suspend != nil && *cj.Spec.Suspend {
		estado = "SUSPENDIDO"
	}
	ultima := "nunca"
	if t := cj.Status.LastScheduleTime; t != nil {
		ultima = hace(t.Time)
	}
	c.general = []string{
		"Programación: " + cj.Spec.Schedule + "  (" + estado + ")",
		"Última ejecución: " + ultima,
		fmt.Sprintf("Jobs en curso: %d", len(cj.Status.Active)),
	}

	seccion := Seccion{Titulo: "Jobs"}
	lista, err := client.BatchV1().Jobs(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		seccion.Err, c.errHijos = err, fmt.Errorf("listar jobs: %w", err)
		c.secciones = []Seccion{seccion}
		return c, nil
	}

	jobs := slices.DeleteFunc(lista.Items, func(j batchv1.Job) bool {
		return !slices.ContainsFunc(j.OwnerReferences, func(o metav1.OwnerReference) bool {
			return o.Kind == string(CronJob) && o.Name == nombre
		})
	})
	// Los más recientes primero
	slices.SortFunc(jobs, func(a, b batchv1.Job) int {
		return b.CreationTimestamp.Compare(a.CreationTimestamp.Time)
	})

	for _, j := range jobs {
		seccion.Lineas = append(seccion.Lineas, fmt.Sprintf("%s  %s  %s", j.Name, estadoJob(j), hace(j.CreationTimestamp.Time)))
		c.hijos = append(c.hijos, "Job/"+j.Name)
		c.duenios = append(c.duenios, j.Name)
	}
	c.secciones = []Seccion{seccion}

	// Sin jobs no hay selector: uno vacío traería todos los pods del namespace
	if len(c.duenios) > 0 {
		c.selector = "job-name in (" + strings.Join(c.duenios, ",") + ")"
	}
	return c, nil
}

func estadoJob(j batchv1.Job) string {
	for _, cond := range j.Status.Conditions {
		if cond.Status != corev1.ConditionTrue {
			continue
		}
		switch cond.Type {
		case batchv1.JobComplete:
			return "completado"
		case batchv1.JobFailed:
			return "FALLIDO"
		}
	}
	return "en curso"
}

func hace(t time.Time) string {
	return "hace " + duration.HumanDuration(time.Since(t))
}

// esPodDe compara el nombre: el del dueño más un único sufijo
func esPodDe(pod, duenio string) bool {
	sufijo, ok := strings.CutPrefix(pod, duenio+"-")
	return ok && !strings.Contains(sufijo, "-")
}
