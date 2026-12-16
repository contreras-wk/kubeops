package kube

import (
	"context"
	"fmt"
	"slices"
	"strings"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/kubernetes"
)

// Seccion es un grupo de recursos en la vista resumen
type Seccion struct {
	Titulo string
	Lineas []string
	Pods   []Pod // solo en la sección de pods
	Err    error // cada sección falla por separado, por ejemplo por permisos
}

// Resumen devuelve los recursos asociados a una carga de trabajo
func (k *Kube) Resumen(ctx context.Context, namespace string, tipo Tipo, nombre string) ([]Seccion, error) {
	client, err := k.cliente()
	if err != nil {
		return nil, err
	}
	return resumen(ctx, client, namespace, tipo, nombre)
}

// resumen recibe la interfaz del cliente para poder probarlo sin cluster
func resumen(ctx context.Context, client kubernetes.Interface, namespace string, tipo Tipo, nombre string) ([]Seccion, error) {
	c, err := obtenerCarga(ctx, client, namespace, tipo, nombre)
	if err != nil {
		return nil, err
	}
	plantilla := c.plantilla

	general := Seccion{Titulo: "General", Lineas: c.general}
	for _, contenedor := range plantilla.Spec.Containers {
		general.Lineas = append(general.Lineas, "Imagen: "+contenedor.Image)
	}

	pods := Seccion{Titulo: "Pods"}
	if c.selector != "" {
		lista, err := client.CoreV1().Pods(namespace).List(ctx, metav1.ListOptions{LabelSelector: c.selector})
		if err != nil {
			pods.Err = err
		} else {
			for _, p := range lista.Items {
				pod := nuevoPod(p)
				pods.Pods = append(pods.Pods, pod)
				pods.Lineas = append(pods.Lineas, pod.Nombre)
			}
		}
	}

	// Services: los que apuntan a las etiquetas de los pods
	services := Seccion{Titulo: "Services"}
	var nombresServices []string
	svcs, err := client.CoreV1().Services(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		services.Err = err
	} else {
		for _, s := range svcs.Items {
			// Un selector vacío coincidiría con todo, así que se omite
			if len(s.Spec.Selector) == 0 || !labels.SelectorFromSet(s.Spec.Selector).Matches(labels.Set(plantilla.Labels)) {
				continue
			}

			var puertos []string
			for _, p := range s.Spec.Ports {
				puertos = append(puertos, fmt.Sprintf("%d/%s", p.Port, p.Protocol))
			}
			nombresServices = append(nombresServices, s.Name)
			services.Lineas = append(services.Lineas, fmt.Sprintf("%s (%s) %s", s.Name, s.Spec.Type, strings.Join(puertos, ", ")))
		}
	}

	// Ingresses: los que envían tráfico a esos services
	ingresses := Seccion{Titulo: "Ingresses"}
	ings, err := client.NetworkingV1().Ingresses(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		ingresses.Err = err
	} else {
		for _, ing := range ings.Items {
			if b := ing.Spec.DefaultBackend; b != nil && b.Service != nil && slices.Contains(nombresServices, b.Service.Name) {
				ingresses.Lineas = append(ingresses.Lineas, ing.Name+" (backend por defecto)")
			}
			for _, regla := range ing.Spec.Rules {
				if regla.HTTP == nil {
					continue
				}
				for _, ruta := range regla.HTTP.Paths {
					if s := ruta.Backend.Service; s != nil && slices.Contains(nombresServices, s.Name) {
						ingresses.Lineas = append(ingresses.Lineas, fmt.Sprintf("%s: %s%s", ing.Name, regla.Host, ruta.Path))
					}
				}
			}
		}
	}

	// Autoscaler (HPA) que controla esta carga
	hpa := Seccion{Titulo: "Autoscaler"}
	hpas, err := client.AutoscalingV2().HorizontalPodAutoscalers(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		hpa.Err = err
	} else {
		for _, h := range hpas.Items {
			if h.Spec.ScaleTargetRef.Kind != string(tipo) || h.Spec.ScaleTargetRef.Name != nombre {
				continue
			}
			minimo := int32(1) // valor por defecto de Kubernetes
			if h.Spec.MinReplicas != nil {
				minimo = *h.Spec.MinReplicas
			}
			hpa.Lineas = append(hpa.Lineas, fmt.Sprintf("%s: %d a %d réplicas", h.Name, minimo, h.Spec.MaxReplicas))
		}
	}

	secciones := append([]Seccion{general}, c.secciones...)
	secciones = append(secciones, pods, services, ingresses, hpa)

	refs := referencias(plantilla.Spec)
	// La última sección son los volúmenes
	refs[len(refs)-1].Lineas = append(refs[len(refs)-1].Lineas, c.volumenes...)
	return append(secciones, refs...), nil
}

// referencias busca ConfigMaps, Secrets y volúmenes que usa el pod
func referencias(spec corev1.PodSpec) []Seccion {
	var configMaps, secrets, claims []string

	for _, v := range spec.Volumes {
		if v.ConfigMap != nil {
			configMaps = append(configMaps, v.ConfigMap.Name)
		}
		if v.Secret != nil {
			secrets = append(secrets, v.Secret.SecretName)
		}
		if v.PersistentVolumeClaim != nil {
			claims = append(claims, v.PersistentVolumeClaim.ClaimName)
		}
	}

	for _, c := range slices.Concat(spec.InitContainers, spec.Containers) {
		for _, origen := range c.EnvFrom {
			if origen.ConfigMapRef != nil {
				configMaps = append(configMaps, origen.ConfigMapRef.Name)
			}
			if origen.SecretRef != nil {
				secrets = append(secrets, origen.SecretRef.Name)
			}
		}
		for _, env := range c.Env {
			if env.ValueFrom == nil {
				continue
			}
			if ref := env.ValueFrom.ConfigMapKeyRef; ref != nil {
				configMaps = append(configMaps, ref.Name)
			}
			if ref := env.ValueFrom.SecretKeyRef; ref != nil {
				secrets = append(secrets, ref.Name)
			}
		}
	}

	for _, s := range spec.ImagePullSecrets {
		secrets = append(secrets, s.Name)
	}

	return []Seccion{
		{Titulo: "ConfigMaps", Lineas: unicos(configMaps)},
		{Titulo: "Secrets", Lineas: unicos(secrets)},
		{Titulo: "Volúmenes (PVC)", Lineas: unicos(claims)},
	}
}

// unicos ordena y quita repetidos
func unicos(nombres []string) []string {
	slices.Sort(nombres)
	return slices.Compact(nombres)
}
