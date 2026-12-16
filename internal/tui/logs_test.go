package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// Emojis y caracteres anchos ocupan dos columnas: el panel no debe crecer
func TestLogsConCaracteresAnchosNoDescuadran(t *testing.T) {
	ancha := strings.Repeat("✅ 日本語 ", 40)
	d := detalle{nombre: "api", logsPod: "api-1", logs: nil}
	for range 40 {
		d.logs = append(d.logs, ancha)
	}

	vista := d.View(true, 80, 20)

	if w, h := lipgloss.Size(vista); w != 80 || h != 20 {
		t.Errorf("mide %dx%d, quiero 80x20", w, h)
	}
}

func TestClicEnLosLogsLosPausa(t *testing.T) {
	m := modeloDePrueba()
	m.detalle = detalle{nombre: "api", logsPod: "api-1", logs: []string{"linea"}}
	x, y := buscar(t, m, "[7] Logs")

	nuevo, _ := m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})

	if !nuevo.(model).detalle.pausado {
		t.Error("el clic debe pausar")
	}
}
