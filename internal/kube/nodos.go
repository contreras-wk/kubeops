package kube

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/duration"
)

// Nodo es una fila de la tabla de nodos
type Nodo struct {
	Nombre  string
	IP      string // la interna; si no tiene, la externa
	Estado  string
	Salud   Salud
	Roles   string
	Edad    string
	Version string

	Capacidad Uso // lo que se puede asignar a pods
	Uso       Uso // consumo actual; cero si no hay métricas
}

// Cluster es la información general y sus nodos
type Cluster struct {
	Servidor    string
	Version     string
	Nodos       []Nodo
	ErrMetricas error // sin métricas la tabla se muestra igual
}

// Cluster consulta la versión, los nodos y su consumo
func (k *Kube) Cluster(ctx context.Context) (Cluster, error) {
	var c Cluster

	config, err := k.Config.ClientConfig()
	if err != nil {
		return c, fmt.Errorf("cargar kubeconfig: %w", err)
	}
	c.Servidor = config.Host

	client, err := k.cliente()
	if err != nil {
		return c, err
	}

	lista, err := client.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return c, fmt.Errorf("listar nodos: %w", err)
	}

	c.Version = "desconocida"
	if v, err := client.Discovery().ServerVersion(); err == nil {
		c.Version = v.GitVersion
	}

	var usos map[string]Uso
	datos, err := client.CoreV1().RESTClient().Get().AbsPath("/apis/metrics.k8s.io/v1beta1/nodes").DoRaw(ctx)
	if err == nil {
		usos, err = usoNodos(datos)
	}
	c.ErrMetricas = err

	for _, n := range lista.Items {
		nodo := nuevoNodo(n)
		nodo.Uso = usos[n.Name]
		c.Nodos = append(c.Nodos, nodo)
	}
	slices.SortFunc(c.Nodos, func(a, b Nodo) int { return strings.Compare(a.Nombre, b.Nombre) })
	return c, nil
}

// usoNodos interpreta la respuesta de la API de métricas
func usoNodos(datos []byte) (map[string]Uso, error) {
	var respuesta struct {
		Items []struct {
			Metadata struct {
				Name string `json:"name"`
			} `json:"metadata"`
			Usage map[string]resource.Quantity `json:"usage"`
		} `json:"items"`
	}
	if err := json.Unmarshal(datos, &respuesta); err != nil {
		return nil, fmt.Errorf("interpretar métricas: %w", err)
	}

	usos := make(map[string]Uso)
	for _, n := range respuesta.Items {
		cpu, memoria := n.Usage["cpu"], n.Usage["memory"]
		usos[n.Metadata.Name] = Uso{CPU: cpu.MilliValue(), Memoria: memoria.Value()}
	}
	return usos, nil
}

// direccionNodo elige la IP interna del nodo y, si no hay, la externa
func direccionNodo(direcciones []corev1.NodeAddress) string {
	for _, tipo := range []corev1.NodeAddressType{corev1.NodeInternalIP, corev1.NodeExternalIP} {
		for _, d := range direcciones {
			if d.Type == tipo {
				return d.Address
			}
		}
	}
	return "-"
}

func nuevoNodo(n corev1.Node) Nodo {
	nodo := Nodo{
		Nombre:  n.Name,
		Version: n.Status.NodeInfo.KubeletVersion,
		Edad:    duration.HumanDuration(time.Since(n.CreationTimestamp.Time)),
		Capacidad: Uso{
			CPU:     n.Status.Allocatable.Cpu().MilliValue(),
			Memoria: n.Status.Allocatable.Memory().Value(),
		},
	}

	nodo.IP = direccionNodo(n.Status.Addresses)

	// Los roles vienen como etiquetas: node-role.kubernetes.io/<rol>
	var roles []string
	for etiqueta := range n.Labels {
		if rol, ok := strings.CutPrefix(etiqueta, "node-role.kubernetes.io/"); ok {
			roles = append(roles, rol)
		}
	}
	slices.Sort(roles)
	nodo.Roles = strings.Join(roles, ",")
	if nodo.Roles == "" {
		nodo.Roles = "<none>"
	}

	// Ready debe ser verdadero; las demás condiciones son problemas si lo son
	listo := false
	var problemas []string
	for _, c := range n.Status.Conditions {
		activa := c.Status == corev1.ConditionTrue
		if c.Type == corev1.NodeReady {
			listo = activa
		} else if activa {
			problemas = append(problemas, string(c.Type))
		}
	}

	nodo.Estado = "Ready"
	if !listo {
		nodo.Estado = "NotReady"
	}
	if !listo || len(problemas) > 0 {
		nodo.Salud = Mal
	}
	if n.Spec.Unschedulable {
		nodo.Estado += ",Cordoned"
		if nodo.Salud == Bien {
			nodo.Salud = Inactivo
		}
	}
	if len(problemas) > 0 {
		nodo.Estado += "," + strings.Join(problemas, ",")
	}
	return nodo
}
