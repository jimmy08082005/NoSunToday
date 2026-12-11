package pueblo

import "errors"

type NombreCalle string

type Callejero struct {
	grafo map[Coordenada][]Tramo
}

func NuevoCallejero(tramos []Tramo) (*Callejero, error) {
	if len(tramos) == 0 {
		return nil, errors.New("no se puede crear un callejero sin tramos")
	}

	g := make(map[Coordenada][]Tramo)
	for _, t := range tramos {
		g[t.Inicio] = append(g[t.Inicio], t)
	}

	return &Callejero{grafo: g}, nil
}