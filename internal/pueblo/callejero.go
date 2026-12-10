package pueblo

type NombreCalle string

type Callejero struct {
	grafo map[Coordenada][]Tramo
}

func NuevoCallejero(tramos []Tramo) Callejero {
	g := make(map[Coordenada][]Tramo)
	for _, t := range tramos {
		g[t.Inicio] = append(g[t.Inicio], t)
		g[t.Fin] = append(g[t.Fin], t)
	}
	return Callejero{grafo: g}
}