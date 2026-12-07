package pueblo

import (
	"encoding/json"
	"fmt"
	"io"
	"math"
)

const distanciaMaximaArbolMetros = 15.0

var viasNoPeatonales = map[string]bool{
	"motorway": true, "motorway_link": true, "trunk": true, "trunk_link": true,
}

type elementoOSM struct {
	Type  string            `json:"type"`
	ID    int64             `json:"id"`
	Lat   float64           `json:"lat"`
	Lon   float64           `json:"lon"`
	Nodes []int64           `json:"nodes"`
	Tags  map[string]string `json:"tags"`
}

func CargarCalles(r io.Reader) (Callejero, error) {
	var datos struct {
		Elements []elementoOSM `json:"elements"`
	}
	if err := json.NewDecoder(r).Decode(&datos); err != nil {
		return Callejero{}, fmt.Errorf("error decodificando JSON de OSM: %w", err)
	}

	nodos, arboles, vias, err := extraerElementosOSM(datos.Elements)
	if err != nil {
		return Callejero{}, err
	}

	calles := construirCalles(vias, nodos)
	asignarArboles(calles, arboles)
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
				return nil, nil, nil, fmt.Errorf("nodo OSM %d inválido: %w", el.ID, err)
			}
			nodos[el.ID] = coord
			if el.Tags["natural"] == "tree" {
				arboles = append(arboles, coord)
			}
		case "way":
			if esViaPeatonal(el.Tags) {
				vias = append(vias, el)
			}
		}
	}
	return nodos, arboles, vias, nil
}

func construirCalles(vias []elementoOSM, nodos map[int64]Coordenada) map[NombreCalle]Calle {
	calles := make(map[NombreCalle]Calle)
	for _, via := range vias {
		nombre := NombreCalle(via.Tags["name"])
		for i := 1; i < len(via.Nodes); i++ {
			ini, ok1 := nodos[via.Nodes[i-1]]
			fin, ok2 := nodos[via.Nodes[i]]
			if ok1 && ok2 && ini != fin {
				c := calles[nombre]
				c.Tramos = append(c.Tramos, Tramo{Inicio: ini, Fin: fin})
				calles[nombre] = c
			}
		}
	}
	return calles
}

func esViaPeatonal(tags map[string]string) bool {
	tipo := tags["highway"]
	return tipo != "" && tags["name"] != "" && !viasNoPeatonales[tipo]
}

func asignarArboles(calles map[NombreCalle]Calle, arboles []Coordenada) {
	for _, arbol := range arboles {
		var mejorCalle NombreCalle
		mejorIdx, minDist := -1, distanciaMaximaArbolMetros
		for nombre, calle := range calles {
			for i, tramo := range calle.Tramos {
				if d := distanciaPuntoASegmento(arbol, tramo.Inicio, tramo.Fin); d <= minDist {
					minDist, mejorCalle, mejorIdx = d, nombre, i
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
	bx, by := (b.Longitud-a.Longitud)*cosLat, b.Latitud-a.Latitud
	px, py := (p.Longitud-a.Longitud)*cosLat, p.Latitud-a.Latitud

	largo2 := bx*bx + by*by
	if largo2 == 0 {
		return p.DistanciaA(a)
	}
	t := math.Max(0, math.Min(1, (px*bx+py*by)/largo2))
	return p.DistanciaA(Coordenada{
		Latitud:  a.Latitud + t*(b.Latitud-a.Latitud),
		Longitud: a.Longitud + t*(b.Longitud-a.Longitud),
	})
}