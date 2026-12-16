package kube

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
)

func TestNuevoNodoEstado(t *testing.T) {
	cond := func(tipo corev1.NodeConditionType, estado corev1.ConditionStatus) corev1.NodeCondition {
		return corev1.NodeCondition{Type: tipo, Status: estado}
	}
	listo := cond(corev1.NodeReady, corev1.ConditionTrue)

	casos := []struct {
		estado      string
		salud       Salud
		cordon      bool
		condiciones []corev1.NodeCondition
	}{
		{"Ready", Bien, false, []corev1.NodeCondition{listo}},
		{"NotReady", Mal, false, []corev1.NodeCondition{cond(corev1.NodeReady, corev1.ConditionUnknown)}},
		{"Ready,Cordoned", Inactivo, true, []corev1.NodeCondition{listo}},
		{"Ready,DiskPressure", Mal, false, []corev1.NodeCondition{listo, cond(corev1.NodeDiskPressure, corev1.ConditionTrue)}},
	}

	for _, c := range casos {
		nodo := nuevoNodo(corev1.Node{
			Spec:   corev1.NodeSpec{Unschedulable: c.cordon},
			Status: corev1.NodeStatus{Conditions: c.condiciones},
		})
		if nodo.Estado != c.estado || nodo.Salud != c.salud {
			t.Errorf("estado %q salud %d, quiero %q %d", nodo.Estado, nodo.Salud, c.estado, c.salud)
		}
	}
}
