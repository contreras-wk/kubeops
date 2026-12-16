package tui

import (
	"strings"

	"charm.land/lipgloss/v2/tree"
)

// diagrama dibuja el camino del tráfico: ingress → service → deployment
func (d detalle) diagrama() []string {
	// Indexa las secciones por título para buscarlas directo
	porTitulo := make(map[string][]string)
	for _, s := range d.secciones {
		porTitulo[s.Titulo] = s.Lineas
		if s.Err != nil {
			porTitulo[s.Titulo] = []string{"(sin acceso)"}
		}
	}

	var lineas []string

	// Cada nivel de tráfico solo aparece si tiene recursos
	for _, titulo := range []string{"Ingresses", "Services"} {
		if len(porTitulo[titulo]) == 0 {
			continue
		}
		lineas = append(lineas, "", titulo)
		for _, l := range porTitulo[titulo] {
			lineas = append(lineas, "  "+l)
		}
		lineas = append(lineas, "    │", "    ▼")
	}

	raiz := tree.Root(string(d.tipo) + " " + d.nombre)

	for _, titulo := range []string{"Autoscaler", "Jobs", "Pods", "ConfigMaps", "Secrets", "Volúmenes (PVC)"} {
		if len(porTitulo[titulo]) == 0 {
			continue
		}

		rama := tree.Root(titulo)
		for _, l := range porTitulo[titulo] {
			rama.Child(l)
		}
		raiz.Child(rama)
	}

	return append(lineas, strings.Split(raiz.String(), "\n")...)
}
