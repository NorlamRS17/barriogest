// Package paqueteria: módulo del sistema "Recepción de paquetería" (garita).
package paqueteria

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrPaqueteNoExiste = errors.New("el paquete no existe")
	ErrYaEntregado     = errors.New("el paquete ya fue entregado")
)

const (
	EstadoEnGarita  = "En garita"
	EstadoEntregado = "Entregado"
)

// Paquete es un envío que llegó a la garita para una unidad.
type Paquete struct {
	id           string
	codigoUnidad string
	remitente    string
	descripcion  string
	estado       string
	notificadoA  string // cédula del residente avisado; vacío si aún no se avisa
}

// NewPaquete valida los datos del paquete. Todo paquete nuevo queda En garita.
func NewPaquete(id string, codigoUnidad string, remitente string, descripcion string) (*Paquete, error) {
	if strings.TrimSpace(codigoUnidad) == "" {
		return nil, errors.New("la unidad de destino es obligatoria")
	}
	if strings.TrimSpace(remitente) == "" {
		return nil, errors.New("el remitente es obligatorio")
	}
	return &Paquete{
		id: id, codigoUnidad: codigoUnidad, remitente: remitente,
		descripcion: descripcion, estado: EstadoEnGarita,
	}, nil
}

// ID devuelve el identificador del paquete.
func (p Paquete) ID() string { return p.id }

// CodigoUnidad devuelve la unidad de destino.
func (p Paquete) CodigoUnidad() string { return p.codigoUnidad }

// Estado devuelve En garita o Entregado.
func (p Paquete) Estado() string { return p.estado }

// Entregar marca el paquete como entregado. No se puede entregar dos veces.
func (p *Paquete) Entregar() error {
	if p.estado == EstadoEntregado {
		return fmt.Errorf("%s: %w", p.id, ErrYaEntregado)
	}
	p.estado = EstadoEntregado
	return nil
}

// Notificar arma el aviso para el residente.
// Con este método, Paquete cumple la interfaz Notificable de demo.go.
func (p Paquete) Notificar() string {
	if p.estado == EstadoEntregado {
		return fmt.Sprintf("Paquetería: el paquete de %s para %s fue entregado.", p.remitente, p.codigoUnidad)
	}
	return fmt.Sprintf("Paquetería: tiene un paquete de %s en garita (%s).", p.remitente, p.codigoUnidad)
}

// Resumen describe el paquete en una línea.
func (p Paquete) Resumen() string {
	return fmt.Sprintf("%s: %s de %s - %s", p.id, p.descripcion, p.remitente, p.estado)
}

// Recepcion guarda los paquetes: map para buscar por id y slice para conservar el orden de llegada.
type Recepcion struct {
	paquetes  map[string]*Paquete
	orden     []string
	siguiente int
}

// NewRecepcion crea una recepción vacía.
func NewRecepcion() *Recepcion {
	return &Recepcion{paquetes: make(map[string]*Paquete)}
}

// RegistrarLlegada registra un paquete que llegó a garita (guardia) y devuelve su id.
func (r *Recepcion) RegistrarLlegada(codigoUnidad string, remitente string, descripcion string) (string, error) {
	id := fmt.Sprintf("PK-%03d", r.siguiente+1)
	p, err := NewPaquete(id, codigoUnidad, remitente, descripcion)
	if err != nil {
		return "", err
	}
	r.siguiente++
	r.paquetes[id] = p
	r.orden = append(r.orden, id)
	return id, nil
}

// ObtenerPaquete busca un paquete por id.
func (r *Recepcion) ObtenerPaquete(idPaquete string) (*Paquete, error) {
	p, ok := r.paquetes[idPaquete]
	if !ok {
		return nil, fmt.Errorf("%s: %w", idPaquete, ErrPaqueteNoExiste)
	}
	return p, nil
}

// NotificarResidente registra a qué residente se avisó y devuelve el mensaje del aviso.
func (r *Recepcion) NotificarResidente(idPaquete string, cedula string) (string, error) {
	if cedula == "" {
		return "", errors.New("la cédula del residente es obligatoria")
	}
	p, err := r.ObtenerPaquete(idPaquete)
	if err != nil {
		return "", err
	}
	if p.estado == EstadoEntregado {
		return "", fmt.Errorf("%s: %w", idPaquete, ErrYaEntregado)
	}
	p.notificadoA = cedula
	return p.Notificar(), nil
}

// ListarPendientesPorUnidad lista los paquetes sin entregar de una unidad.
func (r *Recepcion) ListarPendientesPorUnidad(codigoUnidad string) []string {
	var lista []string
	for _, id := range r.orden {
		p := r.paquetes[id]
		if p.codigoUnidad == codigoUnidad && p.estado == EstadoEnGarita {
			lista = append(lista, p.Resumen())
		}
	}
	return lista
}

// MarcarEntregado actualiza el estado a "Entregado" cuando el residente retira el paquete.
func (r *Recepcion) MarcarEntregado(idPaquete string) error {
	p, err := r.ObtenerPaquete(idPaquete)
	if err != nil {
		return err
	}
	return p.Entregar()
}
