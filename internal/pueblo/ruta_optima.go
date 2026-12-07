package pueblo

import (
	"errors"
	"fmt"
	"math"
)

var (
	ErrCalleNoEncontrada = errors.New("la calle indicada no existe o no tiene tramos en el callejero")
	ErrRutaNoEncontrada   = errors.New("no existe un camino conectado entre la calle de origen y la de destino")
)

type arista struct {
	nodo  Coordenada
	calle NombreCalle
	tramo Tramo
}

func (c Callejero) CalcularRuta(origen, destino NombreCalle) (Callejero, error) {
	calleOrigen, ok := c.Calles[origen]
	if !ok || len(calleOrigen.Tramos) == 0 {
		return Callejero{}, fmt.Errorf("%w: %s", ErrCalleNoEncontrada, origen)
	}
	calleDestino, ok := c.Calles[destino]
	if !ok || len(calleDestino.Tramos) == 0 {
		return Callejero{}, fmt.Errorf("%w: %s", ErrCalleNoEncontrada, destino)
	}
	if origen == destino {
		return Callejero{Calles: map[NombreCalle]Calle{origen: calleOrigen}}, nil
	}

	grafo := c.grafo()
	dist := make(map[Coordenada]float64)
	previo := make(map[Coordenada]arista)
	visitado := make(map[Coordenada]bool)

	for _, t := range calleOrigen.Tramos {
		dist[t.Inicio], dist[t.Fin] = 0, 0
	}

	for {
		actual, ok := siguienteNodo(dist, visitado)
		if !ok {
			return Callejero{}, ErrRutaNoEncontrada
		}
		if calleDestino.contiene(actual) {
			return c.reconstruir(origen, destino, actual, previo), nil
		}
		visitado[actual] = true

		for _, a := range grafo[actual] {
			coste, err := a.tramo.Coste()
			if err != nil {
				return Callejero{}, err
			}
			if d, existe := dist[a.nodo]; !existe || dist[actual]+coste < d {
				dist[a.nodo] = dist[actual] + coste
				previo[a.nodo] = arista{nodo: actual, calle: a.calle, tramo: a.tramo}
			}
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

func (ca Calle) contiene(p Coordenada) bool {
	for _, t := range ca.Tramos {
		if t.Inicio == p || t.Fin == p {
			return true
		}
	}
	return false
}

func (c Callejero) grafo() map[Coordenada][]arista {
	g := make(map[Coordenada][]arista)
	for nombre, calle := range c.Calles {
		for _, t := range calle.Tramos {
			g[t.Inicio] = append(g[t.Inicio], arista{t.Fin, nombre, t})
			g[t.Fin] = append(g[t.Fin], arista{t.Inicio, nombre, t})
		}
	}
	return g
}

func (c Callejero) reconstruir(origen, destino NombreCalle, meta Coordenada, previo map[Coordenada]arista) Callejero {
	calles := make(map[NombreCalle]Calle)
	for paso, ok := previo[meta]; ok; paso, ok = previo[paso.nodo] {
		calle := calles[paso.calle]
		calle.Tramos = append([]Tramo{paso.tramo}, calle.Tramos...)
		calles[paso.calle] = calle
	}
	if _, ok := calles[origen]; !ok {
		calles[origen] = c.Calles[origen]
	}
	if _, ok := calles[destino]; !ok {
		calles[destino] = c.Calles[destino]
	}
	return Callejero{Calles: calles}
}