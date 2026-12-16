package kube

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

// contenedor crea un contenedor con límite de CPU; vacío significa sin límite
func contenedor(nombre, cpu string) corev1.Container {
	c := corev1.Container{Name: nombre}
	if cpu != "" {
		c.Resources.Limits = corev1.ResourceList{corev1.ResourceCPU: resource.MustParse(cpu)}
	}
	return c
}

// Prueba de tabla: cada caso es una fila y todos comparten la comprobación
func TestNuevoPodLimiteCPU(t *testing.T) {
	casos := []struct {
		nombre       string
		contenedores []corev1.Container
		quiero       int64
	}{
		{"suma los límites", []corev1.Container{contenedor("a", "500m"), contenedor("b", "1")}, 1500},
		{"uno sin límite", []corev1.Container{contenedor("a", "500m"), contenedor("b", "")}, 0},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			pod := nuevoPod(corev1.Pod{Spec: corev1.PodSpec{Containers: c.contenedores}})
			if pod.LimiteCPU != c.quiero {
				t.Errorf("LimiteCPU = %d, quiero %d", pod.LimiteCPU, c.quiero)
			}
		})
	}
}

func TestNuevoPodEstado(t *testing.T) {
	pod := nuevoPod(corev1.Pod{
		Spec: corev1.PodSpec{Containers: []corev1.Container{contenedor("app", "")}},
		Status: corev1.PodStatus{Phase: corev1.PodRunning, ContainerStatuses: []corev1.ContainerStatus{{
			RestartCount: 3,
			State:        corev1.ContainerState{Waiting: &corev1.ContainerStateWaiting{Reason: "CrashLoopBackOff"}},
		}}},
	})

	if pod.Estado != "CrashLoopBackOff" || pod.Reinicios != 3 || pod.Listos != 0 || pod.Contenedor != "app" {
		t.Errorf("pod inesperado: %+v", pod)
	}
}
