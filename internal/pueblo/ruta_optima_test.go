package pueblo

import (
	"errors"
	"strings"
	"testing"
)

func crearCallejeroDePrueba() Callejero {
	// En el entorno de Atarfe:
	// - "Calle Soleada" (B -> D directo): ~111.19 m sin sombra (camino más corto / caso base).
	// - "Calle Arbolada" (B -> C1 -> D): ~153.80 m con frondosidad 1.0 (rodeo 1.38x < 2.85x).
	// - "Calle Rodeo Largo" (B -> C2 -> D): ~371.22 m con frondosidad 1.0 (rodeo 3.34x > 2.85x).
	puntoA := Coordenada{Latitud: 37.2220, Longitud: -3.6880}
	puntoB := Coordenada{Latitud: 37.2230, Longitud: -3.6880}
	puntoD := Coordenada{Latitud: 37.2240, Longitud: -3.6880}
	puntoE := Coordenada{Latitud: 37.2250, Longitud: -3.6880}
	puntoC1 := Coordenada{Latitud: 37.2235, Longitud: -3.6874}
	puntoC2 := Coordenada{Latitud: 37.2235, Longitud: -3.6860}

	isla1 := Coordenada{Latitud: 37.2300, Longitud: -3.6900}
	isla2 := Coordenada{Latitud: 37.2310, Longitud: -3.6900}

	return Callejero{
		Calles: map[NombreCalle]Calle{
			"Calle Origen": {
				Tramos: []Tramo{{Inicio: puntoA, Fin: puntoB, NumeroArboles: 0}},
			},
			"Calle Destino": {
				Tramos: []Tramo{{Inicio: puntoD, Fin: puntoE, NumeroArboles: 0}},
			},
			"Calle Soleada": {
				Tramos: []Tramo{{Inicio: puntoB, Fin: puntoD, NumeroArboles: 0}},
			},
			"Calle Arbolada": {
				Tramos: []Tramo{
					{Inicio: puntoB, Fin: puntoC1, NumeroArboles: 10},
					{Inicio: puntoC1, Fin: puntoD, NumeroArboles: 10},
				},
			},
			"Calle Rodeo Largo": {
				Tramos: []Tramo{
					{Inicio: puntoB, Fin: puntoC2, NumeroArboles: 25},
					{Inicio: puntoC2, Fin: puntoD, NumeroArboles: 25},
				},
			},
			"Calle Aislada": {
				Tramos: []Tramo{{Inicio: isla1, Fin: isla2, NumeroArboles: 5}},
			},
		},
	}
}

func exposicionSolMetros(ruta Callejero) float64 {
	var metrosAlSol float64
	for _, calle := range ruta.Calles {
		for _, tramo := range calle.Tramos {
			frondosidad, err := tramo.Frondosidad()
			if err != nil {
				continue
			}
			metrosAlSol += tramo.Longitud() * (1.0 - frondosidad)
		}
	}
	return metrosAlSol
}

func comprobarCallesRuta(t *testing.T, ruta Callejero, esperadas []NombreCalle) {
	t.Helper()
	if len(ruta.Calles) != len(esperadas) {
		t.Fatalf("numero de calles incorrecto: obtenidas %d (%v), esperadas %d (%v)",
			len(ruta.Calles), ruta.Calles, len(esperadas), esperadas)
	}
	for _, nombre := range esperadas {
		if _, existe := ruta.Calles[nombre]; !existe {
			t.Errorf("se esperaba la calle %q en la ruta, pero no esta: %v", nombre, ruta.Calles)
		}
	}
}

func TestCalcularRutaOptima(t *testing.T) {
	t.Run("elige el rodeo moderado con arboles frente al camino directo al sol", func(t *testing.T) {
		callejero := crearCallejeroDePrueba()
		delete(callejero.Calles, "Calle Rodeo Largo")

		ruta, err := callejero.CalcularRuta("Calle Origen", "Calle Destino")
		if err != nil {
			t.Fatalf("no se esperaba error: %v", err)
		}

		// El caso base por distancia pasaria por "Calle Soleada" (~111 m al sol en el tramo intermedio).
		// La ruta optima debe sustituirla por "Calle Arbolada" (0 m al sol en ese tramo).
		comprobarCallesRuta(t, ruta, []NombreCalle{"Calle Origen", "Calle Arbolada", "Calle Destino"})

		solCasoBase := callejero.Calles["Calle Soleada"].Tramos[0].Longitud()
		solTramoElegido := exposicionSolMetros(Callejero{
			Calles: map[NombreCalle]Calle{"Calle Arbolada": ruta.Calles["Calle Arbolada"]},
		})
		if solTramoElegido >= solCasoBase {
			t.Errorf("la ruta no reduce la exposicion al sol frente al camino directo: %.2f m >= %.2f m",
				solTramoElegido, solCasoBase)
		}
	})

	t.Run("descarta un rodeo excesivo con sombra y mantiene el camino directo", func(t *testing.T) {
		callejero := crearCallejeroDePrueba()
		delete(callejero.Calles, "Calle Arbolada")

		ruta, err := callejero.CalcularRuta("Calle Origen", "Calle Destino")
		if err != nil {
			t.Fatalf("no se esperaba error: %v", err)
		}

		comprobarCallesRuta(t, ruta, []NombreCalle{"Calle Origen", "Calle Soleada", "Calle Destino"})
	})

	t.Run("devuelve solo la calle de origen cuando origen y destino coinciden", func(t *testing.T) {
		callejero := crearCallejeroDePrueba()

		ruta, err := callejero.CalcularRuta("Calle Origen", "Calle Origen")
		if err != nil {
			t.Fatalf("no se esperaba error: %v", err)
		}

		comprobarCallesRuta(t, ruta, []NombreCalle{"Calle Origen"})
	})

	t.Run("elige la via arbolada al cargar datos estructurados de OpenStreetMap", func(t *testing.T) {
		jsonOSM := `{
			"elements": [
				{"type": "node", "id": 1, "lat": 37.2220, "lon": -3.6880},
				{"type": "node", "id": 2, "lat": 37.2230, "lon": -3.6880},
				{"type": "node", "id": 3, "lat": 37.2240, "lon": -3.6880},
				{"type": "node", "id": 4, "lat": 37.2250, "lon": -3.6880},
				{"type": "node", "id": 5, "lat": 37.2235, "lon": -3.6874},
				{"type": "node", "id": 101, "lat": 37.22325, "lon": -3.6877, "tags": {"natural": "tree"}},
				{"type": "node", "id": 102, "lat": 37.22325, "lon": -3.6877, "tags": {"natural": "tree"}},
				{"type": "node", "id": 103, "lat": 37.22325, "lon": -3.6877, "tags": {"natural": "tree"}},
				{"type": "node", "id": 104, "lat": 37.22325, "lon": -3.6877, "tags": {"natural": "tree"}},
				{"type": "node", "id": 105, "lat": 37.22325, "lon": -3.6877, "tags": {"natural": "tree"}},
				{"type": "node", "id": 106, "lat": 37.22375, "lon": -3.6877, "tags": {"natural": "tree"}},
				{"type": "node", "id": 107, "lat": 37.22375, "lon": -3.6877, "tags": {"natural": "tree"}},
				{"type": "node", "id": 108, "lat": 37.22375, "lon": -3.6877, "tags": {"natural": "tree"}},
				{"type": "node", "id": 109, "lat": 37.22375, "lon": -3.6877, "tags": {"natural": "tree"}},
				{"type": "node", "id": 110, "lat": 37.22375, "lon": -3.6877, "tags": {"natural": "tree"}},
				{"type": "way", "id": 10, "nodes": [1, 2], "tags": {"highway": "residential", "name": "Calle Inicio"}},
				{"type": "way", "id": 11, "nodes": [2, 3], "tags": {"highway": "residential", "name": "Via Directa"}},
				{"type": "way", "id": 12, "nodes": [2, 5, 3], "tags": {"highway": "residential", "name": "Paseo Arbolado"}},
				{"type": "way", "id": 13, "nodes": [3, 4], "tags": {"highway": "residential", "name": "Calle Meta"}}
			]
		}`

		callejero, err := CargarCalles(strings.NewReader(jsonOSM))
		if err != nil {
			t.Fatalf("error cargando datos OSM: %v", err)
		}

		ruta, err := callejero.CalcularRuta("Calle Inicio", "Calle Meta")
		if err != nil {
			t.Fatalf("error calculando ruta optima: %v", err)
		}

		comprobarCallesRuta(t, ruta, []NombreCalle{"Calle Inicio", "Paseo Arbolado", "Calle Meta"})
	})
}

func TestCalcularRutaErrores(t *testing.T) {
	callejero := crearCallejeroDePrueba()

	casos := []struct {
		nombre        string
		callejero     Callejero
		origen        NombreCalle
		destino       NombreCalle
		errorEsperado error
	}{
		{
			nombre:        "falla si la calle de origen no existe",
			callejero:     callejero,
			origen:        "Calle Inventada",
			destino:       "Calle Destino",
			errorEsperado: ErrCalleNoEncontrada,
		},
		{
			nombre:        "falla si la calle de destino no existe",
			callejero:     callejero,
			origen:        "Calle Origen",
			destino:       "Calle Inventada",
			errorEsperado: ErrCalleNoEncontrada,
		},
		{
			nombre:        "falla si no existe conexion entre origen y destino",
			callejero:     callejero,
			origen:        "Calle Origen",
			destino:       "Calle Aislada",
			errorEsperado: ErrRutaNoEncontrada,
		},
		{
			nombre: "falla si un tramo tiene longitud cero",
			callejero: Callejero{
				Calles: map[NombreCalle]Calle{
					"Origen": {Tramos: []Tramo{{
						Inicio: Coordenada{Latitud: 37.2220, Longitud: -3.6880},
						Fin:    Coordenada{Latitud: 37.2230, Longitud: -3.6880},
					}}},
					"Tramo Nulo": {Tramos: []Tramo{{
						Inicio: Coordenada{Latitud: 37.2230, Longitud: -3.6880},
						Fin:    Coordenada{Latitud: 37.2230, Longitud: -3.6880},
					}}},
					"Destino": {Tramos: []Tramo{{
						Inicio: Coordenada{Latitud: 37.2240, Longitud: -3.6880},
						Fin:    Coordenada{Latitud: 37.2250, Longitud: -3.6880},
					}}},
				},
			},
			origen:        "Origen",
			destino:       "Destino",
			errorEsperado: ErrTramoLongitudCero,
		},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			_, err := tc.callejero.CalcularRuta(tc.origen, tc.destino)
			if !errors.Is(err, tc.errorEsperado) {
				t.Errorf("error incorrecto: obtenido %v, esperado %v", err, tc.errorEsperado)
			}
		})
	}

	t.Run("falla al cargar datos OSM con coordenadas fuera de rango", func(t *testing.T) {
		jsonOSMInvalido := `{
			"elements": [
				{"type": "node", "id": 1, "lat": 95.0, "lon": -3.6880}
			]
		}`

		_, err := CargarCalles(strings.NewReader(jsonOSMInvalido))
		if err == nil {
			t.Errorf("se esperaba error al procesar una latitud mayor de 90 grados")
		}
	})
}

func TestComponentesRutaOptima(t *testing.T) {
	p1 := Coordenada{Latitud: 37.2220, Longitud: -3.6880}
	p2 := Coordenada{Latitud: 37.2230, Longitud: -3.6880}
	tramo := Tramo{Inicio: p1, Fin: p2}

	if tramo.otroExtremo(p1) != p2 || tramo.otroExtremo(p2) != p1 {
		t.Errorf("otroExtremo no devuelve el extremo opuesto del tramo")
	}

	calle := Calle{Tramos: []Tramo{tramo}}
	nodos := calle.nodos()
	if !nodos[p1] || !nodos[p2] || len(nodos) != 2 {
		t.Errorf("nodos() deberia devolver exactamente los 2 extremos unicos, obtuvo: %v", nodos)
	}
}