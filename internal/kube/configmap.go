package kube

import (
	"context"
	"fmt"
	"maps"
	"slices"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ConfigMap devuelve el contenido de sus archivos como llaves
func (k *Kube) ConfigMap(ctx context.Context, namespace, nombre string, ancho int) ([]Llave, error) {
	client, err := k.cliente()
	if err != nil {
		return nil, err
	}

	cm, err := client.CoreV1().ConfigMaps(namespace).Get(ctx, nombre, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("obtener configmap: %w", err)
	}

	var llaves []Llave

	// Un map no tiene orden, así que se ordenan las llaves
	for _, llave := range slices.Sorted(maps.Keys(cm.Data)) {
		valor := []byte(cm.Data[llave])
		llaves = append(llaves, Llave{Nombre: llave, Bytes: len(valor), Lineas: lineasSeguras(valor, ancho)})
	}

	// Los archivos binarios no se pueden mostrar, solo su tamaño
	for _, llave := range slices.Sorted(maps.Keys(cm.BinaryData)) {
		tamano := len(cm.BinaryData[llave])
		aviso := fmt.Sprintf("(binario, %d bytes)", tamano)
		llaves = append(llaves, Llave{Nombre: llave, Bytes: tamano, Lineas: []string{aviso}})
	}

	return llaves, nil
}
