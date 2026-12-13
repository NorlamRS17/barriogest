package reservas

import (
	"errors"
	"testing"
)

// moraFalsa cumple ConsultorMora sin usar finanzas: así reservas se prueba sola.
// Es la ventaja de haber pedido una interfaz en vez de un *finanzas.Libro.
type moraFalsa map[string]bool

func (m moraFalsa) EstaEnMora(codigoUnidad string) bool { return m[codigoUnidad] }

func nuevaAgenda(t *testing.T, enMora ...string) *Agenda {
	t.Helper()
	m := moraFalsa{}
	for _, c := range enMora {
		m[c] = true
	}
	ag := NewAgenda(m)
	if err := ag.CrearArea("Salón comunal", "08:00", "22:00"); err != nil {
		t.Fatalf("crear área: %v", err)
	}
	return ag
}

func TestChoqueDeHorario(t *testing.T) {
	ag := nuevaAgenda(t)
	if _, err := ag.Reservar("1712345678", "Casa-10", "Salón comunal", "2026-12-20", "10:00", "12:00"); err != nil {
		t.Fatalf("primera reserva: %v", err)
	}

	casos := []struct {
		nombre      string
		inicio, fin string
		error       error
	}{
		{"se cruza al final", "11:00", "13:00", ErrChoqueHorario},
		{"queda dentro", "10:30", "11:30", ErrChoqueHorario},
		{"empieza justo al terminar la otra", "12:00", "14:00", nil},
		{"fuera del horario del área", "21:00", "23:00", ErrFueraDeHorario},
	}
	// Todos los casos son el mismo día que la reserva de 10:00 a 12:00.
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := ag.Reservar("1712345678", "Casa-10", "Salón comunal", "2026-12-20", c.inicio, c.fin)
			if c.error == nil && err != nil {
				t.Errorf("se esperaba sin error, llegó %v", err)
			}
			if c.error != nil && !errors.Is(err, c.error) {
				t.Errorf("se esperaba %v, llegó %v", c.error, err)
			}
		})
	}
}

func TestUnidadEnMoraNoReserva(t *testing.T) {
	ag := nuevaAgenda(t, "Casa-12")
	_, err := ag.Reservar("1723456789", "Casa-12", "Salón comunal", "2026-12-20", "16:00", "17:00")
	if !errors.Is(err, ErrUnidadEnMora) {
		t.Errorf("se esperaba ErrUnidadEnMora, llegó %v", err)
	}
}

func TestCancelarLiberaElHorario(t *testing.T) {
	ag := nuevaAgenda(t)
	id, _ := ag.Reservar("1712345678", "Casa-10", "Salón comunal", "2026-12-20", "10:00", "12:00")
	if err := ag.CancelarReserva(id, "mantenimiento"); err != nil {
		t.Fatalf("cancelar: %v", err)
	}
	if _, err := ag.Reservar("1712345678", "Casa-10", "Salón comunal", "2026-12-20", "11:00", "13:00"); err != nil {
		t.Errorf("tras cancelar, el horario debía quedar libre: %v", err)
	}
}
