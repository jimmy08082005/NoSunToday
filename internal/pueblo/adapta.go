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

func CargarCalles(r io.Reader) (*Callejero, error) {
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
	asignarArboles(tramos, arboles)
	return NuevoCallejero(hacerBidireccionales(tramos))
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
			if tipo := el.Tags["highway"]; tipo != "" && el.Tags["name"] != "" && !viasNoPeatonales[tipo] {
				vias = append(vias, el)
			}
		}
	}
	return nodos, arboles, vias, nil
}

func construirTramos(vias []elementoOSM, nodos map[int64]Coordenada) []Tramo {
	var tramos []Tramo
	for _, via := range vias {
		nombre := NombreCalle(via.Tags["name"])
		for i := 1; i < len(via.Nodes); i++ {
			ini, ok1 := nodos[via.Nodes[i-1]]
			fin, ok2 := nodos[via.Nodes[i]]
			if ok1 && ok2 && ini != fin {
				tramos = append(tramos, Tramo{Calle: nombre, Inicio: ini, Fin: fin})
			}
		}
	}
	return tramos
}

func asignarArboles(tramos []Tramo, arboles []Coordenada) {
	for _, arbol := range arboles {
		mejorIdx, minDist := -1, distanciaMaximaArbolMetros
		for i, t := range tramos {
			if d := distanciaPuntoASegmento(arbol, t.Inicio, t.Fin); d <= minDist {
				minDist, mejorIdx = d, i
			}
		}
		if mejorIdx != -1 {
			tramos[mejorIdx].NumeroArboles++
		}
	}
}

func hacerBidireccionales(tramos []Tramo) []Tramo {
	bidireccionales := make([]Tramo, 0, len(tramos)*2)
	for _, t := range tramos {
		inverso := t
		inverso.Inicio, inverso.Fin = t.Fin, t.Inicio
		bidireccionales = append(bidireccionales, t, inverso)
	}
	return bidireccionales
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