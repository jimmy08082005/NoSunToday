package pueblo

type Ruta []NombreCalle

func nuevaRuta(origen, destino NombreCalle, pasos []Tramo) Ruta {
	ruta := Ruta{origen}
	for _, t := range pasos {
		if ruta[len(ruta)-1] != t.Calle {
			ruta = append(ruta, t.Calle)
		}
	}
	if ruta[len(ruta)-1] != destino {
		ruta = append(ruta, destino)
	}
	return ruta
}