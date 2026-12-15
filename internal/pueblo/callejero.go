package pueblo

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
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

func (callejero *Callejero) CalcularRuta(origen, destino NombreCalle) ([]NombreCalle, error) {
	pasos, err := callejero.buscarCamino(origen, destino, Tramo.Coste)
	if err != nil {
		return nil, err
	}
	return nombresDeCalles(pasos), nil
}

func nombresDeCalles(pasos []Tramo) []NombreCalle {
	var calles []NombreCalle
	for _, t := range pasos {
		if len(calles) == 0 || calles[len(calles)-1] != t.Calle {
			calles = append(calles, t.Calle)
		}
	}
	return calles
}

func (callejero *Callejero) buscarCamino(origen, destino NombreCalle, costeTramo func(Tramo) float64) ([]Tramo, error) {
	nodosOrigen := callejero.nodosDe(origen)
	if len(nodosOrigen) == 0 {
		return nil, fmt.Errorf("calle no encontrada en el callejero: %s", origen)
	}
	nodosDestino := callejero.nodosDe(destino)
	if len(nodosDestino) == 0 {
		return nil, fmt.Errorf("calle no encontrada en el callejero: %s", destino)
	}
	if origen == destino {
		return nil, nil
	}

	dist := make(map[Coordenada]float64)
	previo := make(map[Coordenada]Tramo)
	visitado := make(map[Coordenada]bool)
	for p := range nodosOrigen {
		dist[p] = 0
	}

	for {
		actual, ok := siguienteNodo(dist, visitado)
		if !ok {
			return nil, fmt.Errorf("no existe ruta entre %s y %s", origen, destino)
		}
		if nodosDestino[actual] {
			return reconstruirPasos(actual, previo), nil
		}
		visitado[actual] = true

		relajarVecinos(actual, callejero.grafo[actual], costeTramo, dist, previo)
	}
}

func (callejero *Callejero) nodosDe(calle NombreCalle) map[Coordenada]bool {
	nodos := make(map[Coordenada]bool)
	for _, tramos := range callejero.grafo {
		for _, t := range tramos {
			if t.Calle == calle {
				nodos[t.Inicio] = true
				nodos[t.Fin] = true
			}
		}
	}
	return nodos
}

func relajarVecinos(actual Coordenada, adyacentes []Tramo, costeTramo func(Tramo) float64, dist map[Coordenada]float64, previo map[Coordenada]Tramo) {
	for _, t := range adyacentes {
		coste := costeTramo(t)
		if d, existe := dist[t.Fin]; !existe || dist[actual]+coste < d {
			dist[t.Fin] = dist[actual] + coste
			previo[t.Fin] = t
		}
	}
}

func siguienteNodo(dist map[Coordenada]float64, visitado map[Coordenada]bool) (Coordenada, bool) {
	var mejor Coordenada
	min := math.Inf(1)
	for nodo, d := range dist {
		if !visitado[nodo] && d < min {
			min, mejor = d, nodo
		}
	}
	return mejor, !math.IsInf(min, 1)
}

func reconstruirPasos(meta Coordenada, previo map[Coordenada]Tramo) []Tramo {
	var pasos []Tramo
	for actual := meta; ; {
		t, ok := previo[actual]
		if !ok {
			break
		}
		pasos = append(pasos, t)
		actual = t.Inicio
	}
	slices.Reverse(pasos)
	return pasos
}