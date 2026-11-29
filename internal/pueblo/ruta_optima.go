package pueblo

import (
	"container/heap"
	"errors"
	"fmt"
)

var (
	ErrCalleNoEncontrada = errors.New("la calle indicada no existe o no tiene tramos en el callejero")
	ErrRutaNoEncontrada   = errors.New("no existe un camino conectado entre la calle de origen y la de destino")
)

func (c Callejero) CalcularRuta(origen, destino NombreCalle) (Callejero, error) {
	calleOrigen, calleDestino, err := c.validarExtremosRuta(origen, destino)
	if err != nil {
		return Callejero{}, err
	}

	if origen == destino {
		return Callejero{
			Calles: map[NombreCalle]Calle{origen: calleOrigen},
		}, nil
	}

	grafo := c.generarGrafo()
	nodosDestino := calleDestino.nodos()
	costes, previos, cola := inicializarBusqueda(calleOrigen)

	for cola.Len() > 0 {
		actual := heap.Pop(cola).(nodoCola)
		if actual.coste > costes[actual.coord] {
			continue
		}

		if nodosDestino[actual.coord] {
			return c.reconstruirCallejeroRuta(origen, destino, actual.coord, previos), nil
		}

		if err := explorarVecinos(actual, grafo[actual.coord], costes, previos, cola); err != nil {
			return Callejero{}, err
		}
	}

	return Callejero{}, ErrRutaNoEncontrada
}

func (c Callejero) validarExtremosRuta(origen, destino NombreCalle) (Calle, Calle, error) {
	calleOrigen, okOrigen := c.Calles[origen]
	if !okOrigen || len(calleOrigen.Tramos) == 0 {
		return Calle{}, Calle{}, fmt.Errorf("%w: %s", ErrCalleNoEncontrada, origen)
	}

	calleDestino, okDestino := c.Calles[destino]
	if !okDestino || len(calleDestino.Tramos) == 0 {
		return Calle{}, Calle{}, fmt.Errorf("%w: %s", ErrCalleNoEncontrada, destino)
	}

	return calleOrigen, calleDestino, nil
}

func (ca Calle) nodos() map[Coordenada]bool {
	conjunto := make(map[Coordenada]bool)
	for _, tramo := range ca.Tramos {
		conjunto[tramo.Inicio] = true
		conjunto[tramo.Fin] = true
	}
	return conjunto
}

func inicializarBusqueda(calleOrigen Calle) (map[Coordenada]float64, map[Coordenada]pasoPrevio, *colaPrioridad) {
	costes := make(map[Coordenada]float64)
	previos := make(map[Coordenada]pasoPrevio)
	cola := &colaPrioridad{}
	heap.Init(cola)

	for punto := range calleOrigen.nodos() {
		costes[punto] = 0
		heap.Push(cola, nodoCola{coord: punto, coste: 0})
	}

	return costes, previos, cola
}

func explorarVecinos(
	actual nodoCola,
	adyacentes map[NombreCalle][]Tramo,
	costes map[Coordenada]float64,
	previos map[Coordenada]pasoPrevio,
	cola *colaPrioridad,
) error {
	for nombreCalle, tramos := range adyacentes {
		for _, tramo := range tramos {
			costeTramo, err := tramo.Coste()
			if err != nil {
				return err
			}

			siguiente := tramo.otroExtremo(actual.coord)
			nuevoCoste := actual.coste + costeTramo

			if anterior, visitado := costes[siguiente]; !visitado || nuevoCoste < anterior {
				costes[siguiente] = nuevoCoste
				previos[siguiente] = pasoPrevio{
					desde: actual.coord,
					calle: nombreCalle,
					tramo: tramo,
				}
				heap.Push(cola, nodoCola{coord: siguiente, coste: nuevoCoste})
			}
		}
	}
	return nil
}

func (t Tramo) otroExtremo(desde Coordenada) Coordenada {
	if desde == t.Fin {
		return t.Inicio
	}
	return t.Fin
}

func (c Callejero) generarGrafo() map[Coordenada]map[NombreCalle][]Tramo {
	grafo := make(map[Coordenada]map[NombreCalle][]Tramo)

	for nombre, calle := range c.Calles {
		for _, tramo := range calle.Tramos {
			if grafo[tramo.Inicio] == nil {
				grafo[tramo.Inicio] = make(map[NombreCalle][]Tramo)
			}
			grafo[tramo.Inicio][nombre] = append(grafo[tramo.Inicio][nombre], tramo)

			if grafo[tramo.Fin] == nil {
				grafo[tramo.Fin] = make(map[NombreCalle][]Tramo)
			}
			grafo[tramo.Fin][nombre] = append(grafo[tramo.Fin][nombre], tramo)
		}
	}

	return grafo
}

type pasoPrevio struct {
	desde Coordenada
	calle NombreCalle
	tramo Tramo
}

func (c Callejero) reconstruirCallejeroRuta(origen, destino NombreCalle, meta Coordenada, previos map[Coordenada]pasoPrevio) Callejero {
	var pasos []pasoPrevio
	actual := meta

	for {
		paso, existe := previos[actual]
		if !existe {
			break
		}
		pasos = append(pasos, paso)
		actual = paso.desde
	}

	callesRuta := make(map[NombreCalle]Calle)

	for i := len(pasos) - 1; i >= 0; i-- {
		paso := pasos[i]
		calle := callesRuta[paso.calle]
		calle.Tramos = append(calle.Tramos, paso.tramo)
		callesRuta[paso.calle] = calle
	}

	if _, ok := callesRuta[origen]; !ok {
		callesRuta[origen] = c.Calles[origen]
	}
	if _, ok := callesRuta[destino]; !ok {
		callesRuta[destino] = c.Calles[destino]
	}

	return Callejero{Calles: callesRuta}
}

type nodoCola struct {
	coord Coordenada
	coste float64
}

type colaPrioridad []nodoCola

func (c colaPrioridad) Len() int           { return len(c) }
func (c colaPrioridad) Less(i, j int) bool { return c[i].coste < c[j].coste }
func (c colaPrioridad) Swap(i, j int)      { c[i], c[j] = c[j], c[i] }
func (c *colaPrioridad) Push(x any)        { *c = append(*c, x.(nodoCola)) }
func (c *colaPrioridad) Pop() any {
	antiguo := *c
	n := len(antiguo)
	item := antiguo[n-1]
	*c = antiguo[:n-1]
	return item
}