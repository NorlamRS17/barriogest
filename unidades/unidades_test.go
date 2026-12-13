package unidades

import (
	"errors"
	"testing"
)

func TestCrearUnidad(t *testing.T) {
	p := NewPadron()
	if err := p.CrearUnidad("Casa-10", TipoCasa, "A"); err != nil {
		t.Fatalf("crear Casa-10: error inesperado: %v", err)
	}

	// Un código repetido debe devolver el error con nombre, reconocible con errors.Is.
	err := p.CrearUnidad("Casa-10", TipoCasa, "A")
	if !errors.Is(err, ErrUnidadDuplicada) {
		t.Errorf("unidad repetida: se esperaba ErrUnidadDuplicada, llegó %v", err)
	}

	// El setter rechaza tipos que no son Casa ni Departamento.
	if err := p.CrearUnidad("Of-1", "Oficina", "C"); err == nil {
		t.Error("tipo Oficina: se esperaba un error")
	}

	if got := len(p.Codigos()); got != 1 {
		t.Errorf("el padrón debe tener 1 unidad, tiene %d", got)
	}
}

func TestModificarUnidadNoQuedaAMedias(t *testing.T) {
	p := NewPadron()
	_ = p.CrearUnidad("Casa-12", TipoCasa, "A")

	// El tipo es válido pero el bloque no: no debe cambiar nada.
	if err := p.ModificarUnidad("Casa-12", TipoDepartamento, "  "); err == nil {
		t.Fatal("bloque vacío: se esperaba un error")
	}
	u, _ := p.ObtenerUnidad("Casa-12")
	if u.Tipo() != TipoCasa || u.Bloque() != "A" {
		t.Errorf("la unidad quedó a medio modificar: %s", u.Resumen())
	}
}

func TestCodigosOrdenados(t *testing.T) {
	p := NewPadron()
	for _, c := range []string{"Depto-4B", "Casa-12", "Casa-10"} {
		_ = p.CrearUnidad(c, TipoCasa, "A")
	}
	got := p.Codigos()
	want := []string{"Casa-10", "Casa-12", "Depto-4B"}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("orden incorrecto: got %v, want %v", got, want)
		}
	}
}
