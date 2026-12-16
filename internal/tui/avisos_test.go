package tui

import (
	"context"
	"errors"
	"io"
	"os"
	"testing"

	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/klog/v2"
)

// Nada de lo que reporte client-go debe llegar a la terminal
func TestSilenciarAvisos(t *testing.T) {
	lectura, escritura, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	// Se sustituye stderr por una tubería para capturar lo que se escriba
	original := os.Stderr
	os.Stderr = escritura
	defer func() { os.Stderr = original }()

	silenciarAvisos()
	utilruntime.HandleErrorWithContext(context.Background(), errors.New("connection reset by peer"), "Error copying")
	klog.Error("otro aviso")
	klog.Flush()
	escritura.Close()

	salida, _ := io.ReadAll(lectura)
	if len(salida) > 0 {
		t.Errorf("se escribió en la terminal: %s", salida)
	}
}
