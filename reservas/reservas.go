// Package reservas: módulo del sistema "Reservas" (áreas comunes).
package reservas

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

var (
	ErrAreaNoExiste     = errors.New("el área no existe")
	ErrAreaDuplicada    = errors.New("ya existe un área con ese nombre")
	ErrChoqueHorario    = errors.New("el horario se cruza con otra reserva")
	ErrUnidadEnMora     = errors.New("la unidad está en mora y no puede reservar")
	ErrFueraDeHorario   = errors.New("la reserva está fuera del horario del área")
	ErrReservaNoExiste  = errors.New("la reserva no existe")
	ErrReservaCancelada = errors.New("la reserva ya estaba cancelada")
)

const (
	EstadoActiva    = "Activa"
	EstadoCancelada = "Cancelada"
)

// ConsultorMora es lo único que reservas necesita saber de finanzas.
// Al pedir una interfaz y no un *finanzas.Libro, este paquete no importa finanzas:
// cualquier tipo con el método EstaEnMora sirve (servidor.New y demo.go pasan el Libro).
type ConsultorMora interface {
	EstaEnMora(codigoUnidad string) bool
}

// validarHora comprueba el formato "15:04" (24 horas).
// Con ese formato, comparar los textos ("08:00" < "10:30") equivale a comparar las horas.
func validarHora(hora string) error {
	if _, err := time.Parse("15:04", hora); err != nil {
		return fmt.Errorf("hora %q inválida: use el formato HH:MM", hora)
	}
	return nil
}

func validarRango(inicio string, fin string) error {
	if err := validarHora(inicio); err != nil {
		return err
	}
	if err := validarHora(fin); err != nil {
		return err
	}
	if inicio >= fin {
		return fmt.Errorf("la hora de inicio (%s) debe ser menor que la de fin (%s)", inicio, fin)
	}
	return nil
}

// Area es un área común con su horario de uso (cancha, salón, BBQ...).
type Area struct {
	nombre     string
	horaInicio string
	horaFin    string
}

// NewArea valida los datos y crea el área.
func NewArea(nombre string, horaInicio string, horaFin string) (*Area, error) {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return nil, errors.New("el nombre del área es obligatorio")
	}
	a := &Area{nombre: nombre}
	if err := a.SetHorario(horaInicio, horaFin); err != nil {
		return nil, err
	}
	return a, nil
}

// Nombre devuelve el nombre del área.
func (a Area) Nombre() string { return a.nombre }

// Horario devuelve el horario de uso, ej. "08:00-22:00".
func (a Area) Horario() string { return a.horaInicio + "-" + a.horaFin }

// SetHorario cambia el horario del área. Se pide inicio y fin juntos porque se validan entre sí.
func (a *Area) SetHorario(horaInicio string, horaFin string) error {
	if err := validarRango(horaInicio, horaFin); err != nil {
		return err
	}
	a.horaInicio = horaInicio
	a.horaFin = horaFin
	return nil
}

// Reserva es el uso de un área en una fecha y un rango de horas.
type Reserva struct {
	id           string
	cedula       string
	codigoUnidad string
	area         string
	fecha        string
	horaInicio   string
	horaFin      string
	estado       string
	motivo       string
}

// ID devuelve el identificador de la reserva.
func (r Reserva) ID() string { return r.id }

// Estado devuelve Activa o Cancelada.
func (r Reserva) Estado() string { return r.estado }

// Resumen describe la reserva en una línea.
func (r Reserva) Resumen() string {
	return fmt.Sprintf("%s: %s el %s de %s a %s (%s) - %s",
		r.id, r.area, r.fecha, r.horaInicio, r.horaFin, r.codigoUnidad, r.estado)
}

// Agenda guarda las áreas y sus reservas.
//   - areas es un map: se buscan por nombre.
//   - reservas es un slice: se recorre completo para detectar choques y conserva el orden de llegada.
type Agenda struct {
	areas     map[string]*Area
	reservas  []*Reserva
	mora      ConsultorMora
	siguiente int
}

// NewAgenda crea una agenda. Recibe quién responde si una unidad está en mora.
func NewAgenda(mora ConsultorMora) *Agenda {
	return &Agenda{areas: make(map[string]*Area), mora: mora}
}

// CrearArea registra un área común.
func (ag *Agenda) CrearArea(nombre string, horaInicio string, horaFin string) error {
	a, err := NewArea(nombre, horaInicio, horaFin)
	if err != nil {
		return err
	}
	if _, existe := ag.areas[a.Nombre()]; existe {
		return fmt.Errorf("%s: %w", a.Nombre(), ErrAreaDuplicada)
	}
	ag.areas[a.Nombre()] = a
	return nil
}

// EditarArea actualiza el horario de un área común.
func (ag *Agenda) EditarArea(nombre string, horaInicio string, horaFin string) error {
	a, ok := ag.areas[nombre]
	if !ok {
		return fmt.Errorf("%s: %w", nombre, ErrAreaNoExiste)
	}
	return a.SetHorario(horaInicio, horaFin)
}

// ListarAreas devuelve las áreas con su horario, ordenadas por nombre.
func (ag *Agenda) ListarAreas() []string {
	nombres := make([]string, 0, len(ag.areas))
	for n := range ag.areas {
		nombres = append(nombres, n)
	}
	sort.Strings(nombres)
	lista := make([]string, 0, len(nombres))
	for _, n := range nombres {
		lista = append(lista, n+" ("+ag.areas[n].Horario()+")")
	}
	return lista
}

// Reservar agenda un área para una unidad en una fecha y un rango de horas, y devuelve el id.
// Rechaza la reserva si la unidad está en mora, si está fuera del horario del área
// o si se cruza con otra reserva activa.
func (ag *Agenda) Reservar(cedula string, codigoUnidad string, nombreArea string, fecha string, horaInicio string, horaFin string) (string, error) {
	if cedula == "" || codigoUnidad == "" {
		return "", errors.New("la cédula y la unidad son obligatorias")
	}
	a, ok := ag.areas[nombreArea]
	if !ok {
		return "", fmt.Errorf("%s: %w", nombreArea, ErrAreaNoExiste)
	}
	if _, err := time.Parse("2006-01-02", fecha); err != nil {
		return "", fmt.Errorf("fecha %q inválida: use el formato AAAA-MM-DD", fecha)
	}
	if err := validarRango(horaInicio, horaFin); err != nil {
		return "", err
	}
	// Regla de negocio: quien debe alícuotas no puede usar las áreas comunes.
	if ag.mora != nil && ag.mora.EstaEnMora(codigoUnidad) {
		return "", fmt.Errorf("%s: %w", codigoUnidad, ErrUnidadEnMora)
	}
	if horaInicio < a.horaInicio || horaFin > a.horaFin {
		return "", fmt.Errorf("%s abre %s: %w", nombreArea, a.Horario(), ErrFueraDeHorario)
	}
	if !ag.horarioDisponible(nombreArea, fecha, horaInicio, horaFin) {
		return "", fmt.Errorf("%s el %s de %s a %s: %w", nombreArea, fecha, horaInicio, horaFin, ErrChoqueHorario)
	}
	ag.siguiente++
	r := &Reserva{
		id: fmt.Sprintf("R-%03d", ag.siguiente), cedula: cedula, codigoUnidad: codigoUnidad,
		area: nombreArea, fecha: fecha, horaInicio: horaInicio, horaFin: horaFin, estado: EstadoActiva,
	}
	ag.reservas = append(ag.reservas, r)
	return r.id, nil
}

// horarioDisponible es auxiliar (no exportada): valida choques de horario.
// Dos rangos [inicio, fin) se cruzan si cada uno empieza antes de que termine el otro.
// Ejemplo: 10:00-12:00 y 11:00-13:00 se cruzan; 10:00-12:00 y 12:00-14:00 no.
// Las reservas canceladas no cuentan: ese horario vuelve a quedar libre.
func (ag *Agenda) horarioDisponible(nombreArea string, fecha string, horaInicio string, horaFin string) bool {
	for _, r := range ag.reservas {
		if r.area != nombreArea || r.fecha != fecha || r.estado != EstadoActiva {
			continue
		}
		if horaInicio < r.horaFin && r.horaInicio < horaFin {
			return false
		}
	}
	return true
}

// CancelarReserva anula una reserva (por ejemplo, por mantenimiento del área).
func (ag *Agenda) CancelarReserva(idReserva string, motivo string) error {
	if strings.TrimSpace(motivo) == "" {
		return errors.New("debe indicar el motivo de la cancelación")
	}
	for _, r := range ag.reservas {
		if r.id == idReserva {
			if r.estado == EstadoCancelada {
				return fmt.Errorf("%s: %w", idReserva, ErrReservaCancelada)
			}
			r.estado = EstadoCancelada
			r.motivo = motivo
			return nil
		}
	}
	return fmt.Errorf("%s: %w", idReserva, ErrReservaNoExiste)
}

// ListarReservas devuelve todas las reservas en el orden en que se hicieron.
func (ag *Agenda) ListarReservas() []string {
	lista := make([]string, 0, len(ag.reservas))
	for _, r := range ag.reservas {
		lista = append(lista, r.Resumen())
	}
	return lista
}
