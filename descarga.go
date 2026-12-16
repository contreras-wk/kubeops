package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	tea "charm.land/bubbletea/v2"
	corev1 "k8s.io/api/core/v1"
)

// DescargarLogs guarda el log completo en ~/Downloads y devuelve la ruta
func (k *Kube) DescargarLogs(ctx context.Context, namespace, pod, contenedor string, anterior bool) (string, int64, error) {
	client, err := k.cliente()
	if err != nil {
		return "", 0, err
	}

	// Sin TailLines se pide todo lo que el nodo conserva
	flujo, err := client.CoreV1().Pods(namespace).GetLogs(pod, &corev1.PodLogOptions{
		Container: contenedor,
		Previous:  anterior,
	}).Stream(ctx)
	if err != nil {
		return "", 0, fmt.Errorf("abrir logs: %w", err)
	}
	defer flujo.Close()

	home, err := os.UserHomeDir()
	if err != nil {
		return "", 0, err
	}
	carpeta := filepath.Join(home, "Downloads")
	if err := os.MkdirAll(carpeta, 0o755); err != nil {
		return "", 0, err
	}

	// La fecha evita sobrescribir descargas anteriores
	nombre := fmt.Sprintf("%s_%s_%s.log", pod, contenedor, time.Now().Format("20060102-150405"))
	if anterior {
		nombre = "anterior_" + nombre
	}
	ruta := filepath.Join(carpeta, nombre)

	// 0600: solo tu usuario puede leerlo, porque un log puede tener datos sensibles
	archivo, err := os.OpenFile(ruta, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		return "", 0, err
	}

	// Copia por partes, sin cargar todo el log en memoria
	bytes, err := io.Copy(archivo, flujo)
	if errCierre := archivo.Close(); err == nil {
		err = errCierre
	}
	if err != nil {
		os.Remove(ruta) // no dejar un archivo a medias
		return "", 0, fmt.Errorf("guardar logs: %w", err)
	}

	return ruta, bytes, nil
}

// descargaMsg llega al terminar la descarga
type descargaMsg struct {
	pod   string
	ruta  string
	bytes int64
	err   error
}

func (m model) descargarLogs() tea.Cmd {
	k := *m.kube
	namespace := m.header.namespace.valor
	pod, contenedor := m.detalle.logsPod, m.detalle.logsContenedor
	anterior := m.detalle.anterior

	return func() tea.Msg {
		ctx, cancelar := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancelar()

		ruta, bytes, err := k.DescargarLogs(ctx, namespace, pod, contenedor, anterior)
		return descargaMsg{pod: pod, ruta: ruta, bytes: bytes, err: err}
	}
}
