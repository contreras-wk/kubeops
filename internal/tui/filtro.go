package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/contreras-wk/kubeops/internal/kube"
)

// filtro busca llaves por nombre en los visores de ConfigMap y Secret
type filtro struct {
	texto       string
	escribiendo bool
}

// Update devuelve true si la tecla era del filtro y el visor no debe usarla
func (f filtro) Update(tecla tea.KeyPressMsg) (filtro, bool) {
	switch tecla.String() {
	case "esc":
		// Primero limpia el filtro; sin filtro, esc cierra el visor
		if f.escribiendo || f.texto != "" {
			return filtro{}, true
		}
		return f, false
	case "up", "down", "pgup", "pgdown":
		return f, false // se puede navegar mientras se escribe
	}

	if !f.escribiendo {
		if tecla.String() == "/" {
			f.escribiendo = true
			return f, true
		}
		return f, false
	}

	switch tecla.String() {
	case "enter":
		f.escribiendo = false
	case "backspace":
		if r := []rune(f.texto); len(r) > 0 {
			f.texto = string(r[:len(r)-1])
		}
	default:
		f.texto += tecla.Text
	}
	return f, true
}

// coincide ignora mayúsculas; sin texto, todo coincide
func (f filtro) coincide(nombre string) bool {
	return strings.Contains(strings.ToLower(nombre), strings.ToLower(f.texto))
}

// aplicar devuelve las llaves cuyo nombre contiene el texto
func (f filtro) aplicar(llaves []kube.Llave) []kube.Llave {
	var resultado []kube.Llave
	for _, l := range llaves {
		if f.coincide(l.Nombre) {
			resultado = append(resultado, l)
		}
	}
	return resultado
}

// vista muestra el texto buscado, o cómo empezar a buscar
func (f filtro) vista() string {
	switch {
	case f.escribiendo:
		return "Filtrar llave: " + f.texto + "█"
	case f.texto != "":
		return "Filtro: " + f.texto + "  (esc: quitar)"
	}
	return "/: filtrar por llave"
}
