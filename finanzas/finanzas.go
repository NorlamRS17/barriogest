// Package finanzas: módulo del sistema "Finanzas" (alícuotas y pagos).
package finanzas

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

var (
	ErrPagoNoExiste      = errors.New("el pago no existe")
	ErrPagoYaRevisado    = errors.New("el pago ya fue aprobado o rechazado")
	ErrAlicuotaDuplicada = errors.New("las alícuotas de ese mes ya fueron generadas")
	ErrSinMovimientos    = errors.New("la unidad no tiene alícuotas registradas")
)

const (
	EstadoPendiente = "Pendiente"
	EstadoAprobado  = "Aprobado"
	EstadoRechazado = "Rechazado"
)

// Alicuota es la cuota mensual de mantenimiento de una unidad.
// Solo se crea dentro del paquete (GenerarAlicuotasMensuales), por eso no tiene setters.
type Alicuota struct {
	codigoUnidad string
	anio         int
	mes          int
	monto        float64
}

// CodigoUnidad devuelve la unidad a la que se cobra.
func (a Alicuota) CodigoUnidad() string { return a.codigoUnidad }

// Monto devuelve el valor de la alícuota.
func (a Alicuota) Monto() float64 { return a.monto }

// Periodo devuelve el mes en formato "2026-12".
func (a Alicuota) Periodo() string { return fmt.Sprintf("%04d-%02d", a.anio, a.mes) }

// Pago es un pago que el residente reporta con su comprobante.
type Pago struct {
	id              string
	cedula          string
	codigoUnidad    string
	monto           float64
	referencia      string
	rutaComprobante string
	estado          string
	motivoRechazo   string
}

// NewPago valida los datos de un pago reportado. Todo pago nuevo empieza Pendiente.
func NewPago(id string, cedula string, codigoUnidad string, monto float64, referencia string, rutaComprobante string) (*Pago, error) {
	if cedula == "" || codigoUnidad == "" {
		return nil, errors.New("la cédula y la unidad son obligatorias")
	}
	if monto <= 0 {
		return nil, fmt.Errorf("monto inválido: %.2f", monto)
	}
	if strings.TrimSpace(referencia) == "" {
		return nil, errors.New("la referencia de la transferencia es obligatoria")
	}
	if strings.TrimSpace(rutaComprobante) == "" {
		return nil, errors.New("debe adjuntar el comprobante")
	}
	return &Pago{
		id: id, cedula: cedula, codigoUnidad: codigoUnidad, monto: monto,
		referencia: referencia, rutaComprobante: rutaComprobante, estado: EstadoPendiente,
	}, nil
}

// ID devuelve el identificador del pago.
func (p Pago) ID() string { return p.id }

// CodigoUnidad devuelve la unidad que paga.
func (p Pago) CodigoUnidad() string { return p.codigoUnidad }

// Monto devuelve el valor pagado.
func (p Pago) Monto() float64 { return p.monto }

// Estado devuelve Pendiente, Aprobado o Rechazado.
func (p Pago) Estado() string { return p.estado }

// MotivoRechazo devuelve el motivo, si el pago fue rechazado.
func (p Pago) MotivoRechazo() string { return p.motivoRechazo }

// Aprobar marca el pago como válido. Solo se puede revisar un pago Pendiente.
func (p *Pago) Aprobar() error {
	if p.estado != EstadoPendiente {
		return fmt.Errorf("pago %s: %w", p.id, ErrPagoYaRevisado)
	}
	p.estado = EstadoAprobado
	return nil
}

// Rechazar marca el pago como inválido. El motivo es obligatorio para que el residente sepa qué corregir.
func (p *Pago) Rechazar(motivo string) error {
	if p.estado != EstadoPendiente {
		return fmt.Errorf("pago %s: %w", p.id, ErrPagoYaRevisado)
	}
	if strings.TrimSpace(motivo) == "" {
		return errors.New("debe indicar el motivo del rechazo")
	}
	p.estado = EstadoRechazado
	p.motivoRechazo = motivo
	return nil
}

// Libro guarda la contabilidad del conjunto.
//   - alicuotas es un slice: se agregan mes a mes y el orden cronológico importa.
//   - pagos es un map: el administrador aprueba o rechaza buscando por id.
type Libro struct {
	alicuotas []Alicuota
	pagos     map[string]*Pago
	siguiente int // contador para generar ids P-001, P-002...
}

// NewLibro crea un libro vacío.
func NewLibro() *Libro {
	return &Libro{pagos: make(map[string]*Pago)}
}

// GenerarAlicuotasMensuales crea la deuda del mes para todas las unidades recibidas.
// Recibe los códigos desde main (Padron.Codigos) para no importar el paquete unidades.
func (l *Libro) GenerarAlicuotasMensuales(codigos []string, anio int, mes int, monto float64) error {
	if mes < 1 || mes > 12 {
		return fmt.Errorf("mes inválido: %d", mes)
	}
	if monto <= 0 {
		return fmt.Errorf("monto inválido: %.2f", monto)
	}
	if len(codigos) == 0 {
		return errors.New("no hay unidades para generar alícuotas")
	}
	// Evita cobrar dos veces el mismo mes.
	for _, a := range l.alicuotas {
		if a.anio == anio && a.mes == mes {
			return fmt.Errorf("%04d-%02d: %w", anio, mes, ErrAlicuotaDuplicada)
		}
	}
	for _, c := range codigos {
		l.alicuotas = append(l.alicuotas, Alicuota{codigoUnidad: c, anio: anio, mes: mes, monto: monto})
	}
	return nil
}

// ReportarPago registra un pago informado por el residente y devuelve su id.
func (l *Libro) ReportarPago(cedula string, codigoUnidad string, monto float64, referencia string, rutaComprobante string) (string, error) {
	id := fmt.Sprintf("P-%03d", l.siguiente+1)
	p, err := NewPago(id, cedula, codigoUnidad, monto, referencia, rutaComprobante)
	if err != nil {
		return "", err
	}
	l.siguiente++ // solo se consume el número si el pago es válido
	l.pagos[id] = p
	return id, nil
}

// buscarPago es auxiliar: evita repetir la búsqueda «coma ok» en Aprobar y Rechazar.
func (l *Libro) buscarPago(idPago string) (*Pago, error) {
	p, ok := l.pagos[idPago]
	if !ok {
		return nil, fmt.Errorf("%s: %w", idPago, ErrPagoNoExiste)
	}
	return p, nil
}

// ObtenerPago busca un pago por id. Lo usa la API para responder con los datos del pago.
func (l *Libro) ObtenerPago(idPago string) (*Pago, error) {
	return l.buscarPago(idPago)
}

// AprobarPago marca un pago reportado como válido (administrador).
func (l *Libro) AprobarPago(idPago string) error {
	p, err := l.buscarPago(idPago)
	if err != nil {
		return err
	}
	return p.Aprobar()
}

// RechazarPago marca un pago reportado como inválido (administrador).
func (l *Libro) RechazarPago(idPago string, motivo string) error {
	p, err := l.buscarPago(idPago)
	if err != nil {
		return err
	}
	return p.Rechazar(motivo)
}

// saldo calcula lo que debe una unidad: alícuotas generadas menos pagos aprobados.
// Los pagos Pendientes o Rechazados no descuentan, porque aún no hay dinero confirmado.
func (l *Libro) saldo(codigoUnidad string) (deuda float64, tieneAlicuotas bool) {
	for _, a := range l.alicuotas {
		if a.codigoUnidad == codigoUnidad {
			deuda += a.monto
			tieneAlicuotas = true
		}
	}
	for _, p := range l.pagos {
		if p.codigoUnidad == codigoUnidad && p.estado == EstadoAprobado {
			deuda -= p.monto
		}
	}
	return deuda, tieneAlicuotas
}

// EstaEnMora indica si la unidad tiene saldo pendiente.
// Con este método, *Libro cumple la interfaz reservas.ConsultorMora sin declararlo.
func (l *Libro) EstaEnMora(codigoUnidad string) bool {
	deuda, _ := l.saldo(codigoUnidad)
	return deuda > 0
}

// Saldo devuelve lo que debe una unidad como número, para que la API lo envíe en JSON.
// Devuelve ErrSinMovimientos si a la unidad nunca se le cobró una alícuota.
func (l *Libro) Saldo(codigoUnidad string) (float64, error) {
	deuda, tiene := l.saldo(codigoUnidad)
	if !tiene {
		return 0, fmt.Errorf("%s: %w", codigoUnidad, ErrSinMovimientos)
	}
	return deuda, nil
}

// ConsultarEstadoCuenta devuelve el resumen de saldos de una unidad.
func (l *Libro) ConsultarEstadoCuenta(codigoUnidad string) (string, error) {
	if codigoUnidad == "" {
		return "", errors.New("el código de unidad es obligatorio")
	}
	deuda, tiene := l.saldo(codigoUnidad)
	if !tiene {
		return "", fmt.Errorf("%s: %w", codigoUnidad, ErrSinMovimientos)
	}
	estado := "al día"
	if deuda > 0 {
		estado = "en mora"
	}
	return fmt.Sprintf("%s: saldo pendiente $%.2f (%s)", codigoUnidad, deuda, estado), nil
}

// unidadesConAlicuota devuelve, sin repetir y ordenadas, las unidades que tienen cobros.
func (l *Libro) unidadesConAlicuota() []string {
	vistas := make(map[string]bool) // map como conjunto: evita repetidos
	var codigos []string
	for _, a := range l.alicuotas {
		if !vistas[a.codigoUnidad] {
			vistas[a.codigoUnidad] = true
			codigos = append(codigos, a.codigoUnidad)
		}
	}
	sort.Strings(codigos)
	return codigos
}

// ListarAlDia lista las unidades sin saldo pendiente.
func (l *Libro) ListarAlDia() []string {
	var lista []string
	for _, c := range l.unidadesConAlicuota() {
		if !l.EstaEnMora(c) {
			lista = append(lista, c)
		}
	}
	return lista
}

// ListarEnMora lista las unidades con saldo pendiente.
func (l *Libro) ListarEnMora() []string {
	var lista []string
	for _, c := range l.unidadesConAlicuota() {
		if l.EstaEnMora(c) {
			lista = append(lista, c)
		}
	}
	return lista
}
