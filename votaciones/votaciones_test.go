package votaciones

import (
	"errors"
	"testing"
)

func TestUnVotoPorUnidad(t *testing.T) {
	a := NewAsamblea()
	id, err := a.CrearEncuesta("¿Pintar la fachada?", []string{"Sí", "No"}, "2026-12-31")
	if err != nil {
		t.Fatalf("crear encuesta: %v", err)
	}
	if err := a.Votar(id, "Casa-10", "Sí"); err != nil {
		t.Fatalf("primer voto: %v", err)
	}
	// Otro residente de la misma casa: la clave del map es la unidad, no la persona.
	if err := a.Votar(id, "Casa-10", "No"); !errors.Is(err, ErrYaVoto) {
		t.Errorf("se esperaba ErrYaVoto, llegó %v", err)
	}
	if err := a.Votar(id, "Casa-12", "Tal vez"); !errors.Is(err, ErrOpcionInvalida) {
		t.Errorf("se esperaba ErrOpcionInvalida, llegó %v", err)
	}
	_ = a.Votar(id, "Casa-12", "No")

	res, _ := a.Resultados(id)
	if res[0].Opcion != "Sí" || res[0].Votos != 1 || res[1].Opcion != "No" || res[1].Votos != 1 {
		t.Errorf("resultados inesperados: %+v", res)
	}
}

func TestEncuestaCerrada(t *testing.T) {
	a := NewAsamblea()
	id, _ := a.CrearEncuesta("¿Cambiar horario?", []string{"Sí", "No"}, "2026-12-31")
	_ = a.CerrarEncuesta(id)
	if err := a.Votar(id, "Casa-10", "Sí"); !errors.Is(err, ErrEncuestaCerrada) {
		t.Errorf("se esperaba ErrEncuestaCerrada, llegó %v", err)
	}
}

func TestOpcionesSeCopian(t *testing.T) {
	opciones := []string{"Sí", "No"}
	e, _ := NewEncuesta("E-1", "Prueba", opciones, "2026-12-31")
	opciones[0] = "Cambiado" // quien llamó modifica su slice después
	if !e.tieneOpcion("Sí") {
		t.Error("la encuesta cambió al modificar el slice original: falta la copia")
	}
}
