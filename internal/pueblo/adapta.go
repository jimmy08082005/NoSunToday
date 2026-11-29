package pueblo

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
)

const distanciaMaximaArbolMetros = 15.0

type respuestaOverpass struct {
	Elements []elementoOSM `json:"elements"`
}

type elementoOSM struct {
	Type  string            `json:"type"`
	ID    int64             `json:"id"`
	Lat   float64           `json:"lat,omitempty"`
	Lon   float64           `json:"lon,omitempty"`
	Nodes []int64           `json:"nodes,omitempty"`
	Tags  map[string]string `json:"tags,omitempty"`
}

func CargarCalles(r io.Reader) (Callejero, error) {
	var datos respuestaOverpass
	if err := json.NewDecoder(r).Decode(&datos); err != nil {
		return Callejero{}, fmt.Errorf("error decodificando JSON de OpenStreetMap: %w", err)
	}

	nodos, arboles, vias, err := extraerElementosOSM(datos.Elements)
	if err != nil {
		return Callejero{}, err
	}

	calles := construirCallesDesdeVias(vias, nodos)
	asignarArbolesATramos(calles, arboles)

	return Callejero{Calles: calles}, nil
}

func extraerElementosOSM(elementos []elementoOSM) (map[int64]Coordenada, []Coordenada, []elementoOSM, error) {
	nodos := make(map[int64]Coordenada)
	var arboles []Coordenada
	var vias []elementoOSM

	for _, el := range elementos {
		switch el.Type {
		case "node":
			coord, err := NuevaCoordenada(el.Lat, el.Lon)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("nodo OSM %d con coordenadas inválidas: %w", el.ID, err)
			}
			nodos[el.ID] = coord
			if el.Tags["natural"] == "tree" {
				arboles = append(arboles, coord)
			}
		case "way":
			if esViaPeatonalValida(el.Tags) {
				vias = append(vias, el)
			}
		}
	}

	return nodos, arboles, vias, nil
}

func construirCallesDesdeVias(vias []elementoOSM, nodos map[int64]Coordenada) map[NombreCalle]Calle {
	calles := make(map[NombreCalle]Calle)

	for _, via := range vias {
		nombre := NombreCalle(via.Tags["name"])
		for i := 1; i < len(via.Nodes); i++ {
			inicio, okInicio := nodos[via.Nodes[i-1]]
			fin, okFin := nodos[via.Nodes[i]]
			if okInicio && okFin && inicio != fin {
				calle := calles[nombre]
				calle.Tramos = append(calle.Tramos, Tramo{Inicio: inicio, Fin: fin})
				calles[nombre] = calle
			}
		}
	}

	return calles
}

func esViaPeatonalValida(tags map[string]string) bool {
	highway, tieneTipo := tags["highway"]
	nombre := tags["name"]
	if !tieneTipo || nombre == "" {
		return false
	}
	switch highway {
	case "motorway", "motorway_link", "trunk", "trunk_link":
		return false
	default:
		return true
	}
}

func asignarArbolesATramos(calles map[NombreCalle]Calle, arboles []Coordenada) {
	for _, arbol := range arboles {
		var mejorCalle NombreCalle
		mejorIdx := -1
		menorDistancia := distanciaMaximaArbolMetros

		for nombre, calle := range calles {
			for i, tramo := range calle.Tramos {
				dist := distanciaPuntoASegmento(arbol, tramo.Inicio, tramo.Fin)
				if dist <= menorDistancia {
					menorDistancia = dist
					mejorCalle = nombre
					mejorIdx = i
				}
			}
		}

		if mejorIdx != -1 {
			calles[mejorCalle].Tramos[mejorIdx].NumeroArboles++
		}
	}
}

func distanciaPuntoASegmento(p, a, b Coordenada) float64 {
	cosLat := math.Cos(a.Latitud * math.Pi / 180.0)
	bx := (b.Longitud - a.Longitud) * cosLat
	by := b.Latitud - a.Latitud
	px := (p.Longitud - a.Longitud) * cosLat
	py := p.Latitud - a.Latitud

	largoCuadrado := bx*bx + by*by
	if largoCuadrado == 0 {
		return p.DistanciaA(a)
	}

	t := (px*bx + py*by) / largoCuadrado
	if t < 0 {
		t = 0
	} else if t > 1 {
		t = 1
	}

	masCercano := Coordenada{
		Latitud:  a.Latitud + t*(b.Latitud-a.Latitud),
		Longitud: a.Longitud + t*(b.Longitud-a.Longitud),
	}

	return p.DistanciaA(masCercano)
}