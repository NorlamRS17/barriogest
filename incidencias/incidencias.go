// Package incidencias: módulo del sistema "Gestión de incidencias y mantenimiento".
package incidencias

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrTicketNoExiste     = errors.New("el ticket no existe")
	ErrTransicionInvalida = errors.New("cambio de estado no permitido")
)

// Estados de un ticket: Abierto → En progreso → Resuelto.
const (
	EstadoAbierto    = "Abierto"
	EstadoEnProgreso = "En progreso"
	EstadoResuelto   = "Resuelto"
)

// siguienteEstado indica a qué estado puede pasar cada uno.
// Un map deja la regla en un solo lugar: para agregar un estado basta con una línea.
var siguienteEstado = map[string]string{
	EstadoAbierto:    EstadoEnProgreso,
	EstadoEnProgreso: EstadoResuelto,
}

// Ticket es un daño o problema de mantenimiento reportado por un residente.
type Ticket struct {
	id          string
	cedula      string
	titulo      string
	descripcion string
	rutaFoto    string // opcional
	responsable string
	estado      string
}

// NewTicket valida los datos. Todo ticket nuevo empieza Abierto y sin responsable.
func NewTicket(id string, cedula string, titulo string, descripcion string, rutaFoto string) (*Ticket, error) {
	if cedula == "" {
		return nil, errors.New("la cédula de quien reporta es obligatoria")
	}
	if strings.TrimSpace(titulo) == "" {
		return nil, errors.New("el título es obligatorio")
	}
	if strings.TrimSpace(descripcion) == "" {
		return nil, errors.New("la descripción es obligatoria")
	}
	return &Ticket{
		id: id, cedula: cedula, titulo: titulo, descripcion: descripcion,
		rutaFoto: rutaFoto, estado: EstadoAbierto,
	}, nil
}

// ID devuelve el identificador del ticket.
func (t Ticket) ID() string { return t.id }

// Titulo devuelve el título del ticket.
func (t Ticket) Titulo() string { return t.titulo }

// Responsable devuelve quién atiende el ticket, o "" si nadie.
func (t Ticket) Responsable() string { return t.responsable }

// Estado devuelve el estado actual.
func (t Ticket) Estado() string { return t.estado }

// SetResponsable asigna quién atiende el ticket. No se reasigna un ticket ya resuelto.
func (t *Ticket) SetResponsable(responsable string) error {
	if strings.TrimSpace(responsable) == "" {
		return errors.New("el responsable es obligatorio")
	}
	if t.estado == EstadoResuelto {
		return fmt.Errorf("%s ya está resuelto: %w", t.id, ErrTransicionInvalida)
	}
	t.responsable = responsable
	return nil
}

// SetEstado cambia el estado solo hacia el siguiente permitido.
// No se puede saltar de Abierto a Resuelto ni volver atrás, y para pasar a
// "En progreso" el ticket debe tener responsable.
func (t *Ticket) SetEstado(nuevo string) error {
	permitido, ok := siguienteEstado[t.estado]
	if !ok || nuevo != permitido {
		return fmt.Errorf("%s: de %q a %q: %w", t.id, t.estado, nuevo, ErrTransicionInvalida)
	}
	if nuevo == EstadoEnProgreso && t.responsable == "" {
		return fmt.Errorf("%s: asigne un responsable antes de iniciar: %w", t.id, ErrTransicionInvalida)
	}
	t.estado = nuevo
	return nil
}

// Resumen describe el ticket en una línea.
func (t Ticket) Resumen() string {
	resp := t.responsable
	if resp == "" {
		resp = "sin asignar"
	}
	return fmt.Sprintf("%s: %s - %s (%s)", t.id, t.titulo, t.estado, resp)
}

// Bandeja guarda los tickets: map para buscar por id y slice para listarlos en orden de llegada.
type Bandeja struct {
	tickets   map[string]*Ticket
	orden     []string
	siguiente int
}

// NewBandeja crea una bandeja vacía.
func NewBandeja() *Bandeja {
	return &Bandeja{tickets: make(map[string]*Ticket)}
}

// CrearTicket abre una incidencia reportada por el residente y devuelve su id.
func (b *Bandeja) CrearTicket(cedula string, titulo string, descripcion string, rutaFoto string) (string, error) {
	id := fmt.Sprintf("T-%03d", b.siguiente+1)
	t, err := NewTicket(id, cedula, titulo, descripcion, rutaFoto)
	if err != nil {
		return "", err
	}
	b.siguiente++
	b.tickets[id] = t
	b.orden = append(b.orden, id)
	return id, nil
}

// ObtenerTicket busca un ticket por id.
func (b *Bandeja) ObtenerTicket(idTicket string) (*Ticket, error) {
	t, ok := b.tickets[idTicket]
	if !ok {
		return nil, fmt.Errorf("%s: %w", idTicket, ErrTicketNoExiste)
	}
	return t, nil
}

// AsignarResponsable asigna el ticket a personal de mantenimiento (administrador).
func (b *Bandeja) AsignarResponsable(idTicket string, responsable string) error {
	t, err := b.ObtenerTicket(idTicket)
	if err != nil {
		return err
	}
	return t.SetResponsable(responsable)
}

// ActualizarEstado cambia el estado del ticket (Abierto → En progreso → Resuelto).
func (b *Bandeja) ActualizarEstado(idTicket string, estado string) error {
	t, err := b.ObtenerTicket(idTicket)
	if err != nil {
		return err
	}
	return t.SetEstado(estado)
}

// ListarTickets lista los tickets. Si estado es "", los lista todos.
func (b *Bandeja) ListarTickets(estado string) []string {
	var lista []string
	for _, id := range b.orden {
		t := b.tickets[id]
		if estado == "" || t.estado == estado {
			lista = append(lista, t.Resumen())
		}
	}
	return lista
}
