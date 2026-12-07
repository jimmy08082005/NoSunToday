package pueblo

import (
	"errors"
	"strings"
	"testing"
)

func callejeroPrueba() Callejero {
	a := Coordenada{37.2220, -3.6880}
	b := Coordenada{37.2230, -3.6880}
	d := Coordenada{37.2240, -3.6880}
	e := Coordenada{37.2250, -3.6880}
	c1 := Coordenada{37.2235, -3.6874}
	c2 := Coordenada{37.2235, -3.6860}

	return Callejero{Calles: map[NombreCalle]Calle{
		"Origen":      {Tramos: []Tramo{{Inicio: a, Fin: b}}},
		"Destino":     {Tramos: []Tramo{{Inicio: d, Fin: e}}},
		"Soleada":     {Tramos: []Tramo{{Inicio: b, Fin: d}}},
		"Arbolada":    {Tramos: []Tramo{{Inicio: b, Fin: c1, NumeroArboles: 10}, {Inicio: c1, Fin: d, NumeroArboles: 10}}},
		"Rodeo Largo": {Tramos: []Tramo{{Inicio: b, Fin: c2, NumeroArboles: 25}, {Inicio: c2, Fin: d, NumeroArboles: 25}}},
		"Aislada":     {Tramos: []Tramo{{Inicio: Coordenada{37.2300, -3.6900}, Fin: Coordenada{37.2310, -3.6900}}}},
	}}
}

func comprobarCalles(t *testing.T, ruta Callejero, esperadas ...NombreCalle) {
	t.Helper()
	if len(ruta.Calles) != len(esperadas) {
		t.Fatalf("obtenidas %d calles (%v), esperadas %d (%v)", len(ruta.Calles), ruta.Calles, len(esperadas), esperadas)
	}
	for _, nombre := range esperadas {
		if _, ok := ruta.Calles[nombre]; !ok {
			t.Errorf("falta la calle %q en la ruta: %v", nombre, ruta.Calles)
		}
	}
}

func TestCalcularRutaOptima(t *testing.T) {
	t.Run("elige el rodeo moderado con arboles frente al camino directo al sol", func(t *testing.T) {
		c := callejeroPrueba()
		delete(c.Calles, "Rodeo Largo")

		ruta, err := c.CalcularRuta("Origen", "Destino")
		if err != nil {
			t.Fatal(err)
		}
		comprobarCalles(t, ruta, "Origen", "Arbolada", "Destino")
	})

	t.Run("descarta un rodeo excesivo con sombra y mantiene el camino directo", func(t *testing.T) {
		c := callejeroPrueba()
		delete(c.Calles, "Arbolada")

		ruta, err := c.CalcularRuta("Origen", "Destino")
		if err != nil {
			t.Fatal(err)
		}
		comprobarCalles(t, ruta, "Origen", "Soleada", "Destino")
	})

	t.Run("devuelve solo la calle de origen cuando origen y destino coinciden", func(t *testing.T) {
		ruta, err := callejeroPrueba().CalcularRuta("Origen", "Origen")
		if err != nil {
			t.Fatal(err)
		}
		comprobarCalles(t, ruta, "Origen")
	})

	t.Run("elige la via arbolada al cargar datos de OpenStreetMap", func(t *testing.T) {
		osm := `{"elements":[
			{"type":"node","id":1,"lat":37.2220,"lon":-3.6880},{"type":"node","id":2,"lat":37.2230,"lon":-3.6880},
			{"type":"node","id":3,"lat":37.2240,"lon":-3.6880},{"type":"node","id":4,"lat":37.2250,"lon":-3.6880},
			{"type":"node","id":5,"lat":37.2235,"lon":-3.6874},
			{"type":"node","id":101,"lat":37.22325,"lon":-3.6877,"tags":{"natural":"tree"}},
			{"type":"node","id":102,"lat":37.22325,"lon":-3.6877,"tags":{"natural":"tree"}},
			{"type":"node","id":103,"lat":37.22325,"lon":-3.6877,"tags":{"natural":"tree"}},
			{"type":"node","id":104,"lat":37.22325,"lon":-3.6877,"tags":{"natural":"tree"}},
			{"type":"node","id":105,"lat":37.22325,"lon":-3.6877,"tags":{"natural":"tree"}},
			{"type":"node","id":106,"lat":37.22375,"lon":-3.6877,"tags":{"natural":"tree"}},
			{"type":"node","id":107,"lat":37.22375,"lon":-3.6877,"tags":{"natural":"tree"}},
			{"type":"node","id":108,"lat":37.22375,"lon":-3.6877,"tags":{"natural":"tree"}},
			{"type":"node","id":109,"lat":37.22375,"lon":-3.6877,"tags":{"natural":"tree"}},
			{"type":"node","id":110,"lat":37.22375,"lon":-3.6877,"tags":{"natural":"tree"}},
			{"type":"way","id":10,"nodes":[1,2],"tags":{"highway":"residential","name":"Calle Inicio"}},
			{"type":"way","id":11,"nodes":[2,3],"tags":{"highway":"residential","name":"Via Directa"}},
			{"type":"way","id":12,"nodes":[2,5,3],"tags":{"highway":"residential","name":"Paseo Arbolado"}},
			{"type":"way","id":13,"nodes":[3,4],"tags":{"highway":"residential","name":"Calle Meta"}}
		]}`

		callejero, err := CargarCalles(strings.NewReader(osm))
		if err != nil {
			t.Fatal(err)
		}
		ruta, err := callejero.CalcularRuta("Calle Inicio", "Calle Meta")
		if err != nil {
			t.Fatal(err)
		}
		comprobarCalles(t, ruta, "Calle Inicio", "Paseo Arbolado", "Calle Meta")
	})
}

func TestCalcularRutaErrores(t *testing.T) {
	base := callejeroPrueba()
	conTramoNulo := Callejero{Calles: map[NombreCalle]Calle{
		"Origen":  {Tramos: []Tramo{{Inicio: Coordenada{37.2220, -3.6880}, Fin: Coordenada{37.2230, -3.6880}}}},
		"Nula":    {Tramos: []Tramo{{Inicio: Coordenada{37.2230, -3.6880}, Fin: Coordenada{37.2230, -3.6880}}}},
		"Destino": {Tramos: []Tramo{{Inicio: Coordenada{37.2240, -3.6880}, Fin: Coordenada{37.2250, -3.6880}}}},
	}}

	casos := []struct {
		nombre        string
		callejero     Callejero
		origen        NombreCalle
		destino       NombreCalle
		errorEsperado error
	}{
		{"origen inexistente", base, "Inventada", "Destino", ErrCalleNoEncontrada},
		{"destino inexistente", base, "Origen", "Inventada", ErrCalleNoEncontrada},
		{"sin conexion", base, "Origen", "Aislada", ErrRutaNoEncontrada},
		{"tramo longitud cero", conTramoNulo, "Origen", "Destino", ErrTramoLongitudCero},
	}

	for _, tc := range casos {
		t.Run(tc.nombre, func(t *testing.T) {
			if _, err := tc.callejero.CalcularRuta(tc.origen, tc.destino); !errors.Is(err, tc.errorEsperado) {
				t.Errorf("obtenido %v, esperado %v", err, tc.errorEsperado)
			}
		})
	}

	t.Run("coordenadas OSM fuera de rango", func(t *testing.T) {
		_, err := CargarCalles(strings.NewReader(`{"elements":[{"type":"node","id":1,"lat":95.0,"lon":-3.688}]}`))
		if err == nil {
			t.Error("se esperaba error con latitud > 90")
		}
	})
}