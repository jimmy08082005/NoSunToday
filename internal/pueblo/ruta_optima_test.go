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

	callejero, err := CargarCalles(f)
	if err != nil {
		t.Fatalf("error cargando %s: %v", rutaAtarfeJSON, err)
	}
	return callejero
}

func soloDistancia(t Tramo) (float64, error) {
	return t.Longitud(), nil
}

func metricas(pasos []Tramo) (distanciam, exposicionSol float64) {
	for _, t := range pasos {
		distanciam += t.Longitud()
		sol, _ := t.ExposicionSol()
		exposicionSol += sol
	}
	return distanciam, exposicionSol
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
	const calleValida NombreCalle = "Avenida Rafael Leyva Loro"

	for _, tc := range []struct {
		nombre          string
		origen, destino NombreCalle
	}{
		{"origen inexistente", "Calle Inventada", calleValida},
		{"destino inexistente", calleValida, "Calle Inventada"},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			_, errr := callejero.CalcularRuta(tc.origen, tc.destino)
			if errr == nil || !strings.Contains(errr.Error(), "calle no encontrada") {
				t.Errorf("error obtenido: %v, esperaba 'calle no encontrada'", errr)
			}
		})
	}

	t.Run("calles sin ruta entre ellas", func(t *testing.T) {
		c1, _ := NuevaCoordenada(37.220, -3.690)
		c2, _ := NuevaCoordenada(37.221, -3.690)
		c3, _ := NuevaCoordenada(37.230, -3.680)
		c4, _ := NuevaCoordenada(37.231, -3.680)

		aislado, err := NuevoCallejero([]Tramo{
			{Calle: "Calle Norte", Inicio: c1, Fin: c2},
			{Calle: "Calle Sur", Inicio: c3, Fin: c4},
		})
		if err != nil {
			t.Fatal(err)
		}

		_, err = aislado.CalcularRuta("Calle Norte", "Calle Sur")
		if err == nil || !strings.Contains(err.Error(), "no existe ruta") {
			t.Errorf("error obtenido: %v, esperaba 'no existe ruta'", err)
		}
	})
}

func TestValidacionesDominio(t *testing.T) {
	t.Run("callejero sin tramos", func(t *testing.T) {
		if _, err := NuevoCallejero(nil); err == nil {
			t.Error("se esperaba error al crear un callejero sin tramos")
		}
	})

	for _, tc := range []struct {
		nombre   string
		lat, lon float64
	}{
		{"latitud menor que -90", -91, 0},
		{"latitud mayor que 90", 91, 0},
		{"longitud menor que -180", 0, -181},
		{"longitud mayor que 180", 0, 181},
	} {
		t.Run(tc.nombre, func(t *testing.T) {
			if _, err := NuevaCoordenada(tc.lat, tc.lon); err == nil {
				t.Errorf("se esperaba error para (%v, %v)", tc.lat, tc.lon)
			}
		})
	}

	t.Run("tramo de longitud cero", func(t *testing.T) {
		punto, _ := NuevaCoordenada(37.22, -3.69)
		tramo := Tramo{Calle: "Calle Cero", Inicio: punto, Fin: punto}

		if _, err := tramo.Frondosidad(); err == nil {
			t.Error("se esperaba error en Frondosidad con longitud cero")
		}
		if _, err := tramo.ExposicionSol(); err == nil {
			t.Error("se esperaba error en ExposicionSol con longitud cero")
		}
		if _, err := tramo.Coste(); err == nil {
			t.Error("se esperaba error en Coste con longitud cero")
		}
	})
}