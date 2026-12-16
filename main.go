package main

import (
	"fmt"
	"os"

	"github.com/contreras-wk/kubeops/internal/kube"
	"github.com/contreras-wk/kubeops/internal/tui"
)

func main() {
	if err := run(); err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
}

func run() error {
	k, err := kube.New()
	if err != nil {
		return err
	}
	return tui.Ejecutar(k)
}
