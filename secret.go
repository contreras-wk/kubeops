package main

import (
	"context"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Llave es una entrada de un secret
type Llave struct {
	Nombre string
	Bytes  int
	Vence  string   // solo en certificados
	Lineas []string // el valor, listo para mostrar
}

// Secret devuelve las llaves de un secret, ya decodificadas
func (k *Kube) Secret(ctx context.Context, namespace, nombre string, ancho int) ([]Llave, error) {
	client, err := k.cliente()
	if err != nil {
		return nil, err
	}

	secreto, err := client.CoreV1().Secrets(namespace).Get(ctx, nombre, metav1.GetOptions{})
	if err != nil {
		return nil, fmt.Errorf("obtener secret: %w", err)
	}

	var llaves []Llave
	for _, nombre := range slices.Sorted(maps.Keys(secreto.Data)) {
		valor := secreto.Data[nombre] // client-go ya lo decodificó de base64
		llaves = append(llaves, Llave{
			Nombre: nombre,
			Bytes:  len(valor),
			Vence:  vencimiento(valor, time.Now()),
			Lineas: lineasSeguras(valor, ancho),
		})
	}
	return llaves, nil
}

// lineasSeguras evita que un valor mande códigos de control a la terminal
func lineasSeguras(valor []byte, ancho int) []string {
	if !utf8.Valid(valor) {
		return []string{"(valor binario, no se puede mostrar)"}
	}

	texto := strings.ReplaceAll(ansi.Strip(string(valor)), "\t", "    ")
	texto = strings.Map(func(r rune) rune {
		if r != '\n' && unicode.IsControl(r) {
			return -1 // -1 elimina el carácter
		}
		return r
	}, texto)

	return strings.Split(ansi.Hardwrap(texto, ancho, true), "\n")
}

// vencimiento devuelve cuándo expira el valor si es un certificado
func vencimiento(valor []byte, ahora time.Time) string {
	bloque, _ := pem.Decode(valor)
	if bloque == nil || bloque.Type != "CERTIFICATE" {
		return ""
	}

	// En una cadena, el primero es el certificado del servidor
	cert, err := x509.ParseCertificate(bloque.Bytes)
	if err != nil {
		return ""
	}

	fecha := cert.NotAfter.Format("2006-01-02")
	if cert.NotAfter.Before(ahora) {
		return "VENCIDO el " + fecha
	}
	return fmt.Sprintf("vence %s (en %d días)", fecha, int(cert.NotAfter.Sub(ahora).Hours()/24))
}

// secretMsg es el contenido de un secret
type secretMsg struct {
	contexto  string
	namespace string
	nombre    string
	llaves    []Llave
	err       error
}

func (m model) cargarSecret(nombre string) tea.Cmd {
	k := *m.kube
	namespace := m.header.namespace.valor
	ancho := max(m.ancho-49, 40)

	return func() tea.Msg {
		ctx, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancelar()

		llaves, err := k.Secret(ctx, namespace, nombre, ancho)
		return secretMsg{contexto: k.Contexto, namespace: namespace, nombre: nombre, llaves: llaves, err: err}
	}
}

// visorSecret son los datos del secret abierto
type visorSecret struct {
	nombre   string // vacío si no hay ninguno abierto
	llaves   []Llave
	cursor   int
	filtro   filtro
	revelada bool // se muestra el valor de la llave resaltada
	inicio   int  // desplazamiento dentro del valor
	cargando bool
	err      error
}

// Update devuelve el visor vacío cuando se cierra, así no quedan valores en memoria
func (v visorSecret) Update(tecla tea.KeyPressMsg) visorSecret {
	// Con un valor a la vista, esc primero lo oculta
	if !v.revelada || tecla.String() != "esc" {
		if f, usada := v.filtro.Update(tecla); usada {
			// Al cambiar la búsqueda cambia la llave resaltada: se oculta
			if f.texto != v.filtro.texto {
				v.cursor, v.revelada, v.inicio = 0, false, 0
			}
			v.filtro = f
			return v
		}
	}

	visibles := v.filtro.aplicar(v.llaves)

	switch tecla.String() {
	case "v":
		if v.cursor < len(visibles) {
			v.revelada, v.inicio = !v.revelada, 0
		}
	case "up", "k":
		if v.revelada {
			v.inicio = max(v.inicio-1, 0)
		} else {
			v.cursor = max(v.cursor-1, 0)
		}
	case "down", "j":
		if v.revelada {
			v.inicio = min(v.inicio+1, len(visibles[v.cursor].Lineas)-1)
		} else {
			v.cursor = min(v.cursor+1, max(len(visibles)-1, 0))
		}
	case "esc":
		if v.revelada {
			v.revelada = false
		} else {
			return visorSecret{}
		}
	}
	return v
}

func (v visorSecret) lineas(filas int) []string {
	switch {
	case v.cargando:
		return []string{"Cargando..."}
	case v.err != nil:
		return []string{"Error: " + v.err.Error()}
	case len(v.llaves) == 0:
		return []string{"El secret está vacío"}
	}

	visibles := v.filtro.aplicar(v.llaves)

	if v.revelada && v.cursor < len(visibles) {
		llave := visibles[v.cursor]
		lineas := append([]string{"── " + llave.Nombre + " ──"}, llave.Lineas[v.inicio:]...)
		return lineas[:min(len(lineas), filas)]
	}

	var lineas []string
	for i, llave := range visibles {
		marca := "  "
		if i == v.cursor {
			marca = "> "
		}
		lineas = append(lineas, fmt.Sprintf("%s%s: ••••••  (%d bytes)  %s", marca, llave.Nombre, llave.Bytes, llave.Vence))
	}

	if len(lineas) == 0 {
		lineas = []string{"Sin coincidencias"}
	}

	// Se reserva la primera fila para el filtro
	inicio := max(v.cursor-filas+2, 0)
	lineas = append([]string{v.filtro.vista()}, lineas[inicio:]...)
	return lineas[:min(len(lineas), filas)]
}
