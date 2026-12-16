package kube

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"k8s.io/client-go/tools/portforward"
	"k8s.io/client-go/transport/spdy"
	"k8s.io/streaming/pkg/httpstream"
)

// Tunel es un puerto local conectado a un puerto de un pod
type Tunel struct {
	Local  int
	Remoto int

	parar chan struct{}
	fin   chan error
	una   sync.Once // cerrar dos veces un canal causa un panic
}

// Cerrar detiene el túnel; se puede llamar varias veces
func (t *Tunel) Cerrar() {
	t.una.Do(func() { close(t.parar) })
}

// Esperar bloquea hasta que el túnel termina
func (t *Tunel) Esperar() error {
	return <-t.fin
}

// usarSPDY indica si el error significa que el cluster no admite WebSocket.
// El tipo debe ser el de k8s.io/streaming, que es el que devuelve client-go
func usarSPDY(err error) bool {
	return httpstream.IsUpgradeFailure(err) || httpstream.IsHTTPSProxyError(err)
}

// LeerPuertos interpreta "local:remoto", o un solo número para ambos
func LeerPuertos(texto string) (local, remoto int, err error) {
	izquierda, derecha, hayDos := strings.Cut(texto, ":")
	if !hayDos {
		derecha = izquierda
	}

	local, errLocal := strconv.Atoi(izquierda)
	remoto, errRemoto := strconv.Atoi(derecha)
	if errLocal != nil || errRemoto != nil || local < 1 || local > 65535 || remoto < 1 || remoto > 65535 {
		return 0, 0, fmt.Errorf("puertos no válidos: %q (usa local:remoto, de 1 a 65535)", texto)
	}
	return local, remoto, nil
}

// AbrirTunel hace lo mismo que "kubectl port-forward" y regresa cuando está listo
func (k *Kube) AbrirTunel(namespace, pod string, local, remoto int) (*Tunel, error) {
	config, err := k.Config.ClientConfig()
	if err != nil {
		return nil, fmt.Errorf("cargar kubeconfig: %w", err)
	}
	client, err := k.cliente()
	if err != nil {
		return nil, err
	}

	url := client.CoreV1().RESTClient().Post().
		Resource("pods").Namespace(namespace).Name(pod).SubResource("portforward").URL()

	// Primero por WebSocket y, si el cluster no lo admite, por SPDY
	transporte, upgrader, err := spdy.RoundTripperFor(config)
	if err != nil {
		return nil, err
	}
	porSPDY := spdy.NewDialer(upgrader, &http.Client{Transport: transporte}, http.MethodPost, url)
	porWebSocket, err := portforward.NewSPDYOverWebsocketDialer(url, config)
	if err != nil {
		return nil, err
	}
	dialer := portforward.NewFallbackDialer(porWebSocket, porSPDY, usarSPDY)

	t := &Tunel{Local: local, Remoto: remoto, parar: make(chan struct{}), fin: make(chan error, 1)}
	listo := make(chan struct{})

	// Solo escucha en localhost: nadie más en tu red puede usar el túnel
	reenvio, err := portforward.NewOnAddresses(dialer, []string{"localhost"},
		[]string{fmt.Sprintf("%d:%d", local, remoto)}, t.parar, listo, io.Discard, io.Discard)
	if err != nil {
		return nil, err
	}

	go func() { t.fin <- reenvio.ForwardPorts() }()

	// Gana lo que ocurra primero
	select {
	case <-listo:
		return t, nil
	case err := <-t.fin:
		if err == nil {
			err = errors.New("el túnel se cerró al abrirse")
		}
		return nil, fmt.Errorf("abrir túnel: %w", err)
	case <-time.After(15 * time.Second):
		t.Cerrar()
		return nil, errors.New("abrir túnel: el cluster no respondió")
	}
}
