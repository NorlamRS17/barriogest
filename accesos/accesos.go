// Package accesos: módulo del sistema "Control de accesos y visitas" (garita).
package accesos

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrVisitaNoExiste = errors.New("la visita no existe")
	ErrEstadoInvalido = errors.New("la visita no está en el estado correcto")
)

// Estados de una visita: Preautorizada → En conjunto → Salió.
const (
	EstadoPreautorizada = "Preautorizada"
	EstadoEnConjunto    = "En conjunto"
	EstadoSalio         = "Salió"
)

// Visita es una persona que el residente espera en el conjunto.
type Visita struct {
	id              string
	cedulaResidente string
	nombre          string
	documentoOPlaca string
	fecha           string
	estado          string
	horaIngreso     string
	horaSalida      string
}

// NewVisita valida los datos de la visita. Toda visita empieza Preautorizada.
func NewVisita(id string, cedulaResidente string, nombre string, documentoOPlaca string, fecha string) (*Visita, error) {
	if cedulaResidente == "" {
		return nil, errors.New("la cédula del residente es obligatoria")
	}
	if strings.TrimSpace(nombre) == "" {
		return nil, errors.New("el nombre de la visita es obligatorio")
	}
	if strings.TrimSpace(documentoOPlaca) == "" {
		return nil, errors.New("el documento o la placa de la visita es obligatorio")
	}
	if _, err := time.Parse("2006-01-02", fecha); err != nil {
		return nil, fmt.Errorf("fecha %q inválida: use el formato AAAA-MM-DD", fecha)
	}
	return &Visita{
		id: id, cedulaResidente: cedulaResidente, nombre: nombre,
		documentoOPlaca: documentoOPlaca, fecha: fecha, estado: EstadoPreautorizada,
	}, nil
}

// ID devuelve el identificador de la visita.
func (v Visita) ID() string { return v.id }

// Nombre devuelve el nombre de la visita.
func (v Visita) Nombre() string { return v.nombre }

// Estado devuelve el estado actual de la visita.
func (v Visita) Estado() string { return v.estado }

// Ingresar marca la visita como "En conjunto". Solo puede entrar una visita Preautorizada.
func (v *Visita) Ingresar(hora string) error {
	if v.estado != EstadoPreautorizada {
		return fmt.Errorf("visita %s está %q: %w", v.id, v.estado, ErrEstadoInvalido)
	}
	v.estado = EstadoEnConjunto
	v.horaIngreso = hora
	return nil
}

// Salir marca la visita como "Salió". Solo puede salir quien ingresó.
func (v *Visita) Salir(hora string) error {
	if v.estado != EstadoEnConjunto {
		return fmt.Errorf("visita %s está %q: %w", v.id, v.estado, ErrEstadoInvalido)
	}
	v.estado = EstadoSalio
	v.horaSalida = hora
	return nil
}

// Notificar arma el aviso para el residente según el estado de la visita.
// Con este método, Visita cumple la interfaz Notificable de demo.go.
func (v Visita) Notificar() string {
	switch v.estado {
	case EstadoEnConjunto:
		return fmt.Sprintf("Garita: %s ingresó al conjunto a las %s.", v.nombre, v.horaIngreso)
	case EstadoSalio:
		return fmt.Sprintf("Garita: %s salió del conjunto a las %s.", v.nombre, v.horaSalida)
	default:
		return fmt.Sprintf("Garita: visita de %s preautorizada para el %s.", v.nombre, v.fecha)
	}
}

// Resumen describe la visita en una línea.
func (v Visita) Resumen() string {
	return fmt.Sprintf("%s: %s (%s) - %s", v.id, v.nombre, v.documentoOPlaca, v.estado)
}

// Garita guarda las visitas.
//   - visitas es un map: el guardia registra ingreso y salida buscando por id.
//   - orden es un slice de ids: el map no tiene orden y la lista del día debe salir
//     en el orden en que se preautorizaron.
type Garita struct {
	visitas   map[string]*Visita
	orden     []string
	siguiente int
}

// NewGarita crea una garita vacía.
func NewGarita() *Garita {
	return &Garita{visitas: make(map[string]*Visita)}
}

func horaActual() string { return time.Now().Format("15:04") }

// PreautorizarVisita registra una visita esperada (la crea el residente) y devuelve su id.
func (g *Garita) PreautorizarVisita(cedulaResidente string, nombreVisita string, documentoOPlaca string, fecha string) (string, error) {
	id := fmt.Sprintf("V-%03d", g.siguiente+1)
	v, err := NewVisita(id, cedulaResidente, nombreVisita, documentoOPlaca, fecha)
	if err != nil {
		return "", err
	}
	g.siguiente++
	g.visitas[id] = v
	g.orden = append(g.orden, id)
	return id, nil
}

// ListarVisitasDelDia muestra las visitas esperadas para una fecha (uso del guardia).
func (g *Garita) ListarVisitasDelDia(fecha string) []string {
	var lista []string
	for _, id := range g.orden {
		if v := g.visitas[id]; v.fecha == fecha {
			lista = append(lista, v.Resumen())
		}
	}
	return lista
}

// ObtenerVisita busca una visita por id.
func (g *Garita) ObtenerVisita(idVisita string) (*Visita, error) {
	v, ok := g.visitas[idVisita]
	if !ok {
		return nil, fmt.Errorf("%s: %w", idVisita, ErrVisitaNoExiste)
	}
	return v, nil
}

// RegistrarIngreso marca la visita como "En conjunto" con la hora actual.
func (g *Garita) RegistrarIngreso(idVisita string) error {
	v, err := g.ObtenerVisita(idVisita)
	if err != nil {
		return err
	}
	return v.Ingresar(horaActual())
}

// RegistrarSalida marca la visita como "Salió" con la hora actual.
func (g *Garita) RegistrarSalida(idVisita string) error {
	v, err := g.ObtenerVisita(idVisita)
	if err != nil {
		return err
	}
	return v.Salir(horaActual())
}
