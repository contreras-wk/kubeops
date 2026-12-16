package kube

import (
	"context"
	"slices"
	"testing"

	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes/fake"
)

func meta(nombre string, etiquetas map[string]string) metav1.ObjectMeta {
	return metav1.ObjectMeta{Namespace: "ns", Name: nombre, Labels: etiquetas}
}

// seccion busca por título entre los resultados
func seccion(secciones []Seccion, titulo string) []string {
	for _, s := range secciones {
		if s.Titulo == titulo {
			return s.Lineas
		}
	}
	return nil
}

// El cliente falso responde como un cluster con los objetos que le demos
func TestResumenPorTipo(t *testing.T) {
	etiquetas := map[string]string{"app": "db"}
	jobPropio := &batchv1.Job{ObjectMeta: meta("backup-1", nil)}
	jobPropio.OwnerReferences = []metav1.OwnerReference{{Kind: "CronJob", Name: "backup"}}

	cliente := fake.NewClientset(
		&appsv1.StatefulSet{ObjectMeta: meta("db", nil), Spec: appsv1.StatefulSetSpec{
			Selector: &metav1.LabelSelector{MatchLabels: etiquetas},
		}},
		&corev1.Pod{ObjectMeta: meta("db-0", etiquetas)},
		&batchv1.CronJob{ObjectMeta: meta("backup", nil)},
		&batchv1.CronJob{ObjectMeta: meta("sin-jobs", nil)},
		jobPropio,
		&batchv1.Job{ObjectMeta: meta("ajeno", nil)},
		&corev1.Pod{ObjectMeta: meta("backup-1-abcde", map[string]string{"job-name": "backup-1"})},
	)

	casos := []struct {
		tipo   Tipo
		nombre string
		pods   []string
	}{
		{StatefulSet, "db", []string{"db-0"}},
		{CronJob, "backup", []string{"backup-1-abcde"}},
		{CronJob, "sin-jobs", nil}, // no debe traer los pods de otros
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			secciones, err := resumen(context.Background(), cliente, "ns", c.tipo, c.nombre)
			if err != nil {
				t.Fatal(err)
			}
			if got := seccion(secciones, "Pods"); !slices.Equal(got, c.pods) {
				t.Errorf("pods = %q, quiero %q", got, c.pods)
			}
		})
	}
}

func TestEsPodDe(t *testing.T) {
	if !esPodDe("web-0", "web") || esPodDe("web-api-0", "web") {
		t.Error("esPodDe confunde cargas con nombres parecidos")
	}
}
