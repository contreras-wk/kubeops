package main

import (
	"context"
	"fmt"
	"sort"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
)

// Kube agrupa las operaciones sobre el kubeconfig
type Kube struct {
	Config   clientcmd.ClientConfig
	Contexto string
}

func cargarConfig(contexto string) clientcmd.ClientConfig {
	return clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		clientcmd.NewDefaultClientConfigLoadingRules(),
		&clientcmd.ConfigOverrides{CurrentContext: contexto},
	)
}

func New() (*Kube, error) {

	cfg := cargarConfig("")

	rawConfig, err := cfg.RawConfig()
	if err != nil {
		return nil, fmt.Errorf("cargar kubecofig: %w", err)
	}

	return &Kube{Config: cfg, Contexto: rawConfig.CurrentContext}, nil
}

func (k *Kube) cliente() (*kubernetes.Clientset, error) {
	restConfig, err := k.Config.ClientConfig()
	if err != nil {
		return nil, fmt.Errorf("Cargar Kubeconfig; %w", err)
	}
	return kubernetes.NewForConfig(restConfig)
}

func (k *Kube) CambiarContexto(nombre string) error {
	cfg := cargarConfig(nombre)

	if _, err := cfg.ClientConfig(); err != nil {
		return fmt.Errorf("context %q: %w", nombre, err)
	}
	k.Config, k.Contexto = cfg, nombre
	return nil
}

// ListarContextos devuelve los nombres de los contexts, ordenados, y el actual
func (k *Kube) ListarContextos() ([]string, string, error) {
	rawConfig, err := k.Config.RawConfig()
	if err != nil {
		return nil, "", fmt.Errorf("cargar kubeconfig: %w", err)
	}

	nombres := make([]string, 0, len(rawConfig.Contexts))
	for nombre := range rawConfig.Contexts {
		nombres = append(nombres, nombre)
	}
	sort.Strings(nombres)

	return nombres, rawConfig.CurrentContext, nil
}

// NamespaceActual devuelve el namespace por defecto del context elegido
func (k *Kube) NamespaceActual() string {
	ns, _, err := k.Config.Namespace()
	if err != nil {
		return "default"
	}
	return ns
}

// ListarNamespaces consulta los namespaces del cluster
func (k *Kube) ListarNamespaces(ctx context.Context) ([]string, error) {
	client, err := k.cliente()
	if err != nil {
		return nil, err
	}

	lista, err := client.CoreV1().Namespaces().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listar namespaces: %w", err)
	}

	nombres := make([]string, 0, len(lista.Items))
	for _, ns := range lista.Items {
		nombres = append(nombres, ns.Name)
	}
	return nombres, nil
}

// Deployment tiene los datos que muestra el sidebar
type Deployment struct {
	Nombre   string
	Listas   int32
	Deseadas int32
}

// ListarDeployments consulta los deployments de un namespace
func (k *Kube) ListarDeployments(ctx context.Context, namespace string) ([]Deployment, error) {
	client, err := k.cliente()
	if err != nil {
		return nil, err
	}

	lista, err := client.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listar deployments: %w", err)
	}

	deployments := make([]Deployment, 0, len(lista.Items))
	for _, d := range lista.Items {
		// Replicas es un puntero: puede venir vacío
		var deseadas int32
		if d.Spec.Replicas != nil {
			deseadas = *d.Spec.Replicas
		}

		deployments = append(deployments, Deployment{
			Nombre:   d.Name,
			Listas:   d.Status.ReadyReplicas,
			Deseadas: deseadas,
		})
	}
	return deployments, nil
}
