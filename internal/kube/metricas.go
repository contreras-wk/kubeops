package kube

import (
	"context"
	"encoding/json"
	"fmt"

	"k8s.io/apimachinery/pkg/api/resource"
)

// Uso es el consumo de un pod en un momento dado
type Uso struct {
	CPU     int64 // milicores
	Memoria int64 // bytes
}

// respuestaMetricas refleja solo los campos del JSON que se usan
type respuestaMetricas struct {
	Items []struct {
		Metadata struct {
			Name string `json:"name"`
		} `json:"metadata"`
		Containers []struct {
			Usage map[string]resource.Quantity `json:"usage"`
		} `json:"containers"`
	} `json:"items"`
}

// Metricas devuelve el consumo de los pods, como "kubectl top pods"
func (k *Kube) Metricas(ctx context.Context, namespace string) (map[string]Uso, error) {
	client, err := k.cliente()
	if err != nil {
		return nil, err
	}

	datos, err := client.CoreV1().RESTClient().Get().
		AbsPath("/apis/metrics.k8s.io/v1beta1/namespaces/" + namespace + "/pods").
		DoRaw(ctx)
	if err != nil {
		return nil, fmt.Errorf("leer métricas (¿está metrics-server?): %w", err)
	}

	var respuesta respuestaMetricas
	if err := json.Unmarshal(datos, &respuesta); err != nil {
		return nil, fmt.Errorf("interpretar métricas: %w", err)
	}

	usos := make(map[string]Uso)
	for _, pod := range respuesta.Items {
		var uso Uso
		for _, c := range pod.Containers {
			cpu, memoria := c.Usage["cpu"], c.Usage["memory"]
			uso.CPU += cpu.MilliValue()
			uso.Memoria += memoria.Value()
		}
		usos[pod.Metadata.Name] = uso
	}
	return usos, nil
}
