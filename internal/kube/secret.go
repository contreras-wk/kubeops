package kube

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
