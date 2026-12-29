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

func TestDireccionNodo(t *testing.T) {
	dir := func(tipo corev1.NodeAddressType, ip string) corev1.NodeAddress {
		return corev1.NodeAddress{Type: tipo, Address: ip}
	}
	casos := []struct {
		nombre      string
		direcciones []corev1.NodeAddress
		quiero      string
	}{
		{"interna primero", []corev1.NodeAddress{dir(corev1.NodeExternalIP, "34.1.1.1"), dir(corev1.NodeInternalIP, "10.0.0.5")}, "10.0.0.5"},
		{"solo externa", []corev1.NodeAddress{dir(corev1.NodeExternalIP, "34.1.1.1")}, "34.1.1.1"},
		{"ignora el hostname", []corev1.NodeAddress{dir(corev1.NodeHostName, "nodo-1")}, "-"},
		{"sin direcciones", nil, "-"},
	}
	for _, c := range casos {
		if got := nuevoNodo(corev1.Node{Status: corev1.NodeStatus{Addresses: c.direcciones}}).IP; got != c.quiero {
			t.Errorf("%s: IP = %q, quiero %q", c.nombre, got, c.quiero)
		}
	}
}
