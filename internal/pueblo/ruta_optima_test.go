package pueblo

import (
	"os"
	"slices"
	"strings"
	"testing"
)

const rutaAtarfeJSON = "../../datos/atarfe.json"

func cargarAtarfe(t *testing.T) Callejero {
	t.Helper()
	f, err := os.Open(rutaAtarfeJSON)
	if err != nil {
		t.Fatalf("no se pudo abrir %s: %v", rutaAtarfeJSON, err)
	}
	defer f.Close()

	callejero, err := CargarCalles(f)
	if err != nil {
		t.Fatalf("error cargando %s: %v", rutaAtarfeJSON, err)
	}
	return callejero
}

func soloDistancia(t Tramo) (float64, error) {
	return t.Longitud(), nil
}

func metricas(pasos []Tramo) (distancia, exposicionSol float64) {
	for _, t := range pasos {
		l := t.Longitud()
		f, _ := t.Frondosidad()
		distancia += l
		exposicionSol += l * (1.0 - f)
	}
	return distancia, exposicionSol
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
			pasosBase, err := callejero.buscarCamino(par.origen, par.destino, soloDistancia)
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
			if rutaBase := nuevaRuta(par.origen, par.destino, pasosBase); slices.Equal(rutaOptima, rutaBase) {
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
	callejero := cargarAtarfe(t)

	var calleValida NombreCalle
	for _, tramos := range callejero.grafo {
		if len(tramos) > 0 {
			calleValida = tramos[0].Calle
			break
		}
	}

	for _, tc := range []struct {
		nombre          string
		origen, destino NombreCalle
	}{
		{"origen inexistente", "Calle Inventada", calleValida},
		{"destino inexistente", calleValida, "Calle Inventada"},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			_, err := callejero.CalcularRuta(tc.origen, tc.destino)
			if err == nil || !strings.Contains(err.Error(), "calle no encontrada") {
				t.Errorf("error obtenido: %v, esperaba 'calle no encontrada'", err)
			}
		})
	}
}