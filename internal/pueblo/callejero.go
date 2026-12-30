package pueblo

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"time"

	"NoSunToday/internal/logger"
)

type NombreCalle string

type Callejero struct {
	grafo map[Coordenada][]Tramo
	log   logger.Logger
}

func NewCallejero(r io.Reader, log logger.Logger) (*Callejero, error) {
	if log == nil {
		log = logger.NoOpLogger{}
	}

	inicio := time.Now()
	log.Debug("iniciando carga del callejero desde datos OSM")

	var datos struct {
		Elements []elementoOSM `json:"elements"`
	}
	if err := json.NewDecoder(r).Decode(&datos); err != nil {
		log.Error("error decodificando JSON de OSM", "error", err)
		return nil, fmt.Errorf("error decodificando JSON de OSM: %w", err)
	}

	nodos, arboles, vias, err := extraerElementosOSM(datos.Elements)
	if err != nil {
		log.Error("error extrayendo elementos OSM", "error", err)
		return nil, err
	}

	tramos, nodosFaltantes := construirTramos(vias, nodos)
	if nodosFaltantes > 0 {
		log.Warn("se omitieron segmentos por referencias a nodos inexistentes", "segmentos_omitidos", nodosFaltantes)
	}
	if len(tramos) == 0 {
		log.Error("no se pudo construir el callejero: sin tramos válidos", "vias", len(vias), "nodos", len(nodos))
		return nil, errors.New("no se puede crear un callejero sin tramos")
	}

	asignados, descartados := asignarArboles(tramos, arboles)
	if descartados > 0 {
		log.Warn("árboles fuera de la distancia máxima de asignación",
			"asignados", asignados,
			"descartados", descartados,
			"distancia_max_m", distanciaMaximaArbolMetros,
		)
	}

	g := make(map[Coordenada][]Tramo)
	for _, t := range hacerBidireccionales(tramos) {
		g[t.Inicio] = append(g[t.Inicio], t)
	}

	log.Info("callejero cargado correctamente",
		"nodos_grafo", len(g),
		"tramos", len(tramos),
		"arboles_asignados", asignados,
		"duracion_ms", time.Since(inicio).Milliseconds(),
	)

	return &Callejero{grafo: g, log: log}, nil
}

func (callejero *Callejero) CalcularRuta(origen, destino NombreCalle) ([]NombreCalle, error) {
	inicio := time.Now()
	callejero.log.Info("petición de cálculo de ruta", "origen", origen, "destino", destino)

	pasos, err := callejero.buscarCamino(origen, destino, Tramo.Coste)
	if err != nil {
		// El motivo concreto ya se registró en buscarCamino (evita duplicar el mismo fallo)
		return nil, err
	}

	calles := nombresDeCalles(pasos)
	var totalArboles uint
	for _, p := range pasos {
		totalArboles += p.NumeroArboles
	}

	callejero.log.Info("ruta calculada con éxito",
		"origen", origen,
		"destino", destino,
		"calles", len(calles),
		"tramos", len(pasos),
		"arboles_ruta", totalArboles,
		"duracion_ms", time.Since(inicio).Milliseconds(),
	)
	return calles, nil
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
		callejero.log.Warn("calle de origen no encontrada", "origen", origen)
		return nil, fmt.Errorf("calle no encontrada en el callejero: %s", origen)
	}
	nodosDestino := callejero.nodosDe(destino)
	if len(nodosDestino) == 0 {
		callejero.log.Warn("calle de destino no encontrada", "destino", destino)
		return nil, fmt.Errorf("calle no encontrada en el callejero: %s", destino)
	}
	if origen == destino {
		callejero.log.Info("origen y destino coinciden, ruta trivial", "calle", origen)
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
			callejero.log.Warn("no existe ruta entre origen y destino",
				"origen", origen,
				"destino", destino,
				"nodos_visitados", len(visitado),
			)
			return nil, fmt.Errorf("no existe ruta entre %s y %s", origen, destino)
		}
		if nodosDestino[actual] {
			pasos := reconstruirPasos(actual, previo)
			callejero.log.Debug("camino encontrado en Dijkstra",
				"origen", origen,
				"destino", destino,
				"nodos_visitados", len(visitado),
				"tramos", len(pasos),
			)
			return pasos, nil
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