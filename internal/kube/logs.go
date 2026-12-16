package kube

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"

	"github.com/charmbracelet/x/ansi"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
)

// sinControl elimina retrocesos, campanas y demás caracteres de control
func sinControl(r rune) rune {
	if unicode.IsControl(r) {
		return -1
	}
	return r
}

// LineasIniciales son las líneas anteriores que se piden al abrir los logs
const LineasIniciales = 200

// SeguirLogs envía cada línea a salida, como "kubectl logs -f"
func (k *Kube) SeguirLogs(ctx context.Context, namespace, pod, contenedor string, anterior bool, salida chan<- string) error {
	client, err := k.cliente()
	if err != nil {
		return err
	}

	ultimas := int64(LineasIniciales)
	flujo, err := client.CoreV1().Pods(namespace).GetLogs(pod, &corev1.PodLogOptions{
		Container: contenedor,
		TailLines: &ultimas,
		// La ejecución anterior ya terminó: no hay nada que seguir
		Follow:   !anterior,
		Previous: anterior,
	}).Stream(ctx)
	// El API responde BadRequest si el contenedor nunca se ha reiniciado
	if anterior && apierrors.IsBadRequest(err) {
		return fmt.Errorf("no hay una ejecución anterior: %w", err)
	}
	if err != nil {
		return fmt.Errorf("abrir logs: %w", err)
	}
	defer flujo.Close()

	limpiar := strings.NewReplacer("\r", "", "\n", "", "\t", "    ")
	lector := bufio.NewReader(flujo)

	for {
		linea, err := lector.ReadString('\n')
		if linea != "" {
			// Se quitan colores y caracteres que desacomodan la pantalla
			select {
			case salida <- strings.Map(sinControl, limpiar.Replace(ansi.Strip(linea))):
			case <-ctx.Done(): // se cerró la vista
				return nil
			}
		}

		if errors.Is(err, io.EOF) || ctx.Err() != nil {
			return nil
		}
		if err != nil {
			return fmt.Errorf("leer logs: %w", err)
		}
	}
}
