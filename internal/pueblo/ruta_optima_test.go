package pueblo

import (
	"os"
	"slices"
	"strings"
	"testing"
)

const rutaAtarfeJSON = "../../datos/atarfe.json"

func cargarAtarfe(t *testing.T) *Callejero {
	t.Helper()
	f, err := os.Open(rutaAtarfeJSON)
	if err != nil {
		t.Fatalf("no se pudo abrir %s: %v", rutaAtarfeJSON, err)
	}
	defer f.Close()

	callejero, err := NewCallejero(f)
	if err != nil {
		t.Fatalf("error cargando %s: %v", rutaAtarfeJSON, err)
	}
	return callejero
}

func metricas(pasos []Tramo) (distanciad, exposicionSol float64) {
	for _, t := range pasos {
		distanciad += t.Longitud()
		exposicionSol += t.ExposicionSol()
	}
	return distanciad, exposicionSol
}

func TestCalcularRutaConDatosDeAtarfe(t *testing.T) {
	callejero := cargarAtarfe(t)

	pares := []struct {
		origen, destino NombreCalle
	}{
		{"Avenida Rafael Leyva Loro", "Calle Maracena"},
	}

	for _, par := range pares {
		t.Run(string(par.origen)+" -> "+string(par.destino), func(t *testing.T) {
			rutaOptima, err := callejero.CalcularRuta(par.origen, par.destino)
			if err != nil {
				t.Fatal(err)
			}
			pasosBase, err := callejero.buscarCamino(par.origen, par.destino, Tramo.Longitud)
			if err != nil {
				t.Fatal(err)
			}
			pasosOptima, err := callejero.buscarCamino(par.origen, par.destino, Tramo.Coste)
			if err != nil {
				t.Fatal(err)
			}

			distBase, solBase := metricas(pasosBase)
			distOptima, solOptima := metricas(pasosOptima)

			if solOptima >= solBase {
				t.Errorf("la heuristica no reduce exposicion al sol frente a la ruta base: %.2f m >= %.2f m", solOptima, solBase)
			}
			if distOptima > distBase*2.86 {
				t.Errorf("rodeo excesivo frente a la ruta base: %.2f m > 2.86x base (%.2f m)", distOptima, distBase)
			}
			if rutaBase := newRuta(par.origen, par.destino, pasosBase); slices.Equal(rutaOptima, rutaBase) {
				t.Errorf("se esperaba un desvio con sombra distinto a la ruta base: %v", rutaOptima)
			}
		})
	}

	t.Run("origen y destino iguales devuelven solo esa calle", func(t *testing.T) {
		calle := pares[0].origen
		ruta, err := callejero.CalcularRuta(calle, calle)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(ruta, Ruta{calle}) {
			t.Errorf("obtenido %v, esperado %v", ruta, Ruta{calle})
		}
	})
}

func TestCalcularRutaErrores(t *testing.T) {
	const jsonCallesAisladas = `{
		"elements": [
			{"type": "node", "id": 1, "lat": 37.220, "lon": -3.690},
			{"type": "node", "id": 2, "lat": 37.221, "lon": -3.690},
			{"type": "node", "id": 3, "lat": 37.230, "lon": -3.680},
			{"type": "node", "id": 4, "lat": 37.231, "lon": -3.680},
			{"type": "way", "id": 10, "nodes": [1, 2], "tags": {"highway": "residential", "name": "Calle Norte"}},
			{"type": "way", "id": 11, "nodes": [3, 4], "tags": {"highway": "residential", "name": "Calle Sur"}}
		]
	}`
	callejero, err := NewCallejero(strings.NewReader(jsonCallesAisladas))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		nombre          string
		origen, destino NombreCalle
		errorEsperado   string
	}{
		{"origen inexistente", "Calle Inventada", "Calle Norte", "calle no encontrada"},
		{"destino inexistente", "Calle Norte", "Calle Inventada", "calle no encontrada"},
		{"calles sin ruta entre ellas", "Calle Norte", "Calle Sur", "no existe ruta"},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			_, err := callejero.CalcularRuta(tc.origen, tc.destino)
			if err == nil || !strings.Contains(err.Error(), tc.errorEsperado) {
				t.Errorf("error obtenido: %v, esperaba %q", err, tc.errorEsperado)
			}
		})
	}
}