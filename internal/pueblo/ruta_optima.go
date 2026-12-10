package pueblo

import (
	"fmt"
	"math"
)

func (callejero Callejero) CalcularRuta(origen, destino NombreCalle) (Ruta, error) {
	pasos, err := callejero.buscarCamino(origen, destino, Tramo.Coste)
	if err != nil {
		return nil, err
	}
	return nuevaRuta(origen, destino, pasos), nil
}

func (callejero Callejero) buscarCamino(origen, destino NombreCalle, costeTramo func(Tramo) (float64, error)) ([]Tramo, error) {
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

		if err := relajarVecinos(actual, callejero.grafo[actual], costeTramo, dist, previo); err != nil {
			return nil, err
		}
	}
}

func (callejero Callejero) nodosDe(calle NombreCalle) map[Coordenada]bool {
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

func relajarVecinos(actual Coordenada, adyacentes []Tramo, costeTramo func(Tramo) (float64, error), dist map[Coordenada]float64, previo map[Coordenada]Tramo) error {
	for _, t := range adyacentes {
		coste, err := costeTramo(t)
		if err != nil {
			return err
		}
		vecino := t.otroExtremo(actual)
		if d, existe := dist[vecino]; !existe || dist[actual]+coste < d {
			dist[vecino] = dist[actual] + coste
			previo[vecino] = t
		}
	}
	return nil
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
		actual = t.otroExtremo(actual)
	}
	for i, j := 0, len(pasos)-1; i < j; i, j = i+1, j-1 {
		pasos[i], pasos[j] = pasos[j], pasos[i]
	}
	return pasos
}