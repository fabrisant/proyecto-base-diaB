package storage

import (
	"errors"
	"testing"

	"github.com/uleam/awii/turismo/internal/errs"
	"github.com/uleam/awii/turismo/internal/models"
)
		
func TestGuardarCheckin(t *testing.T) {

	turistas := NewTuristaMemoria()
	negocios := NewNegocioMemoria()

	repo := NewCheckInMemoria(turistas, negocios)

	turistas.Guardar(models.Turista{
		ID: 1,
		Nombre: "Pedro Lucas",
		Nacionalidad: "Ecuador",
		IdiomaPreferido: "es",
	})

	negocios.Guardar(models.Negocio{
		ID: 1,
		Nombre: "Hotel Pacifico",
		Tipo: "hotel",
		Ciudad: "Manta",
		IdiomasHablados: []string{"es"},
		Activo: true,
	})

	casos := []struct {
		nombre string
		checkin models.CheckIn
		errEsperado error
	}{
		{
			nombre: "checkin guardado correctamente",
			checkin: models.CheckIn{
				ID: 1,
				TuristaID: 1,
				NegocioID: 1,
				Fecha: "2026-05-01",
				Calificacion: 5,
			},
			errEsperado: nil,
		},
		{
			nombre: "Error si la fecha esta vacia",
			checkin: models.CheckIn{
				ID: 2,
				TuristaID: 1,
				NegocioID: 1,
				Fecha: "",
				Calificacion: 4,
			},
			errEsperado: errs.ErrDatosInvalidos,
		},
	}

	for _, c := range casos {

		t.Run(c.nombre, func(t *testing.T) {

			err := repo.Guardar(c.checkin)

			if !errors.Is(err, c.errEsperado) {

				t.Errorf("esperaba %v obtuvo %v",
					c.errEsperado, err)
			}
		})
	}
}


//buscamos por turista 
func TestBuscarCheckinPorTurista(t *testing.T) {

	turistas := NewTuristaMemoria()
	negocios := NewNegocioMemoria()

	repo := NewCheckInMemoria(turistas, negocios)

	turistas.Guardar(models.Turista{
		ID: 1,
		Nombre: "Ana Delgado",
		Nacionalidad: "Peru",
		IdiomaPreferido: "es",
	})

	negocios.Guardar(models.Negocio{
		ID: 1,
		Nombre: "Restaurante El Faro",
		Tipo: "restaurante",
		Ciudad: "Manta",
		IdiomasHablados: []string{"es"},
		Activo: true,
	})

	repo.Guardar(models.CheckIn{
		ID: 1,
		TuristaID: 1,
		NegocioID: 1,
		Fecha: "2026-05-03",
		Calificacion: 5,
	})

	casos := []struct {
		nombre string
		idTurista int
		errEsperado error
	}{
		{
			nombre: "buscar checkin existente",
			idTurista: 1,
			errEsperado: nil,
		},
		{
			nombre: "turista sin checkin",
			idTurista: 99,
			errEsperado: errs.ErrNoEncontrado,
		},
	}

	for _, c := range casos {

		t.Run(c.nombre, func(t *testing.T) {

			_, err := repo.BuscarPorTurista(c.idTurista)

			if !errors.Is(err, c.errEsperado) {

				t.Errorf("esperaba %v obtuvo %v",
					c.errEsperado, err)
	
			}
		})				
	}
}

//analizamos que los checkins aparezcan en la lista de checkins guardados
func TestListarCheckins(t *testing.T) {

	turistas := NewTuristaMemoria()
	negocios := NewNegocioMemoria()

	repo := NewCheckInMemoria(turistas, negocios)

	turistas.Guardar(models.Turista{
		ID: 1,
		Nombre: "Luis Mendoza",
		Nacionalidad: "Chile",
		IdiomaPreferido: "es",
	})

	negocios.Guardar(models.Negocio{
		ID: 1,
		Nombre: "Hotel Mar Azul",
		Tipo: "hotel",
		Ciudad: "Manta",
		IdiomasHablados: []string{"es"},
		Activo: true,
	})

	checkin1 := models.CheckIn{
		ID: 1,
		TuristaID: 1,
		NegocioID: 1,
		Fecha: "2026-05-01",
		Calificacion: 5,
	}

	checkin2 := models.CheckIn{
		ID: 2,
		TuristaID: 1,
		NegocioID: 1,
		Fecha: "2026-05-02",
		Calificacion: 4,
	}

	repo.Guardar(checkin1)
	repo.Guardar(checkin2)

	resultado := repo.Listar()

	if len(resultado) != 2 {

		t.Errorf("esperaba 2 checkins pero obtuvo %d",
			len(resultado))
	}
}