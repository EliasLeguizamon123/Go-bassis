package domain

import (
	"fmt"
	"go-learn/domain/entities"
)

func App() {
	persona := entities.Persona{Nombre: "Elias", Apellido: "Leguizamon", Edad: 28}

	fmt.Println(persona.Saludar())
	persona.CumplirAnios()
}
