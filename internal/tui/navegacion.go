package tui

// irASeccion salta a la sección que corresponde a un número
func (m model) irASeccion(tecla string) (model, bool) {
	switch tecla {
	case "1":
		m.foco = focoContexto
		m.header.contexto = m.header.contexto.abrir()
	case "2":
		m.foco = focoNamespace
		m.header.namespace = m.header.namespace.abrir()
	case "3", "4", "5", "6":
		m.foco = focoSidebar
		m.sidebar.activo = int(tecla[0] - '3')
	case "7":
		m.foco = focoDetalle
		return m, true // el panel puede seguir en pantalla completa
	default:
		return m, false
	}

	m.completo = false
	return m, true
}
