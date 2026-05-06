package storage

import (
	"errors"
	"testing"

	"github.com/uleam/awii/turismo/internal/errs"
	"github.com/uleam/awii/turismo/internal/models"
)

//este test me sirve para guardar turista 
func TestRegistrarTurista(t *testing.T) {

	repositorio := NewTuristaMemoria()

	pruebas := []struct {
		descripcion string
		datos models.Turista
		errorEsperado error
	}{
		{
			descripcion: "registro exitoso",
			datos: models.Turista{
				ID: 10,
				Nombre: "Carlos Mendoza",
				Nacionalidad: "Colombia",
				IdiomaPreferido: "es",
			},
			errorEsperado: nil,
		},
		{
			descripcion: "turista con nombre vacío falla",
			datos: models.Turista{
				ID: 20,
				Nombre: "",
				Nacionalidad: "Chile",
				IdiomaPreferido: "es",
			},
			errorEsperado: errs.ErrDatosInvalidos,
		},
	}

	for _, p := range pruebas {

		t.Run(p.descripcion, func(t *testing.T) {

			err := repositorio.Guardar(p.datos)

			if !errors.Is(err, p.errorEsperado) {

				t.Errorf("se esperaba %v pero se obtuvo %v",
					p.errorEsperado, err)
			}
		})
	}
}

//test para buscar un turista por ID

func TestObtenerTuristaPorID(t *testing.T) {

	repoTuristas := NewTuristaMemoria()

	turistaBase := models.Turista{
		ID: 7,
		Nombre: "Karol Santana",
		Nacionalidad: "Ecuatoriana",
		IdiomaPreferido: "es",
	}

	repoTuristas.Guardar(turistaBase)

	escenarios := []struct {
		titulo string
		idBuscar int
		errorEsperado error
	}{
		{
			titulo: "buscar turista existente",
			idBuscar: 7,
			errorEsperado: nil,
		},
		{
			titulo: "turista no registrado",
			idBuscar: 99,
			errorEsperado: errs.ErrNoEncontrado,
		},
	}

	for _, e := range escenarios {

		t.Run(e.titulo, func(t *testing.T) {

			_, err := repoTuristas.BuscarPorID(e.idBuscar)

			if !errors.Is(err, e.errorEsperado) {

				t.Errorf("esperaba %v pero obtuvo %v",
					e.errorEsperado, err)
			}
		})
	}
}

//el test para listar turistas.
func TestMostrarListaTuristas(t *testing.T) {

	repo := NewTuristaMemoria()

	turista1 := models.Turista{
		ID: 1,
		Nombre: "Carlos Lopez",
		Nacionalidad: "Mexico",
		IdiomaPreferido: "es",
	}

	turista2 := models.Turista{
		ID: 2,
		Nombre: "juana perez",
		Nacionalidad: "Canada",
		IdiomaPreferido: "en",
	}

	repo.Guardar(turista1)
	repo.Guardar(turista2)

	resultado := repo.Listar()

	if len(resultado) != 2 {

		t.Errorf("esperaba 2 turistas pero obtuvo %d",
			len(resultado))
	}
}