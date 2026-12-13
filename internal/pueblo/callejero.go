package pueblo

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

type NombreCalle string

type Callejero struct {
	grafo map[Coordenada][]Tramo
}

func NewCallejero(r io.Reader) (*Callejero, error) {
	var datos struct {
		Elements []elementoOSM `json:"elements"`
	}
	if err := json.NewDecoder(r).Decode(&datos); err != nil {
		return nil, fmt.Errorf("error decodificando JSON de OSM: %w", err)
	}

	nodos, arboles, vias, err := extraerElementosOSM(datos.Elements)
	if err != nil {
		return nil, err
	}

	tramos := construirTramos(vias, nodos)
	if len(tramos) == 0 {
		return nil, errors.New("no se puede crear un callejero sin tramos")
	}

	asignarArboles(tramos, arboles)

	g := make(map[Coordenada][]Tramo)
	for _, t := range hacerBidireccionales(tramos) {
		g[t.Inicio] = append(g[t.Inicio], t)
	}

	return &Callejero{grafo: g}, nil
}