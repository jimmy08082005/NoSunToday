package pueblo

import "math"

const (
	densidadSombraCompleta = 0.1
	factorSombra           = 0.65
)

type TipoCalle string

const (
	Ancha    TipoCalle = "ancha"
	Estrecha TipoCalle = "estrecha"
)

type Edificio struct {
	Plantas   int
	Ubicacion Coordenada
}

type Tramo struct {
	Calle         NombreCalle
	Tipo          TipoCalle
	NumeroArboles uint
	Inicio        Coordenada
	Fin           Coordenada
	Edificios     []Edificio
}

func (t Tramo) Longitud() float64 {
	return t.Inicio.DistanciaA(t.Fin)
}

func (t Tramo) Frondosidad() float64 {
	return math.Min(1.0, (float64(t.NumeroArboles)/t.Longitud())/densidadSombraCompleta)
}

func (t Tramo) ExposicionSol() float64 {
	return t.Longitud() * (1.0 - t.Frondosidad())
}

func (t Tramo) Coste() float64 {
	return t.Longitud() * (1.0 - factorSombra*t.Frondosidad())
}