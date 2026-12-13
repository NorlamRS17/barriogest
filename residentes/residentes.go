// Package residentes: módulo del sistema "Residentes" (propietarios e inquilinos).
package residentes

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

var (
	ErrResidenteNoExiste    = errors.New("el residente no existe")
	ErrResidenteDuplicado   = errors.New("ya existe un residente con esa cédula")
	ErrContrasenaIncorrecta = errors.New("la contraseña actual no coincide")
)

// Residente es una persona que vive en el conjunto.
type Residente struct {
	nombre       string
	cedula       string // clave del directorio: no tiene setter
	email        string
	telefono     string
	codigoUnidad string // vacío mientras no esté asignado a una unidad
	contrasena   string // sin getter: nunca debe salir del paquete
}

// NewResidente valida los datos y crea el residente.
// La contraseña inicial es la cédula; el residente debe cambiarla con CambiarContrasena.
func NewResidente(nombre string, cedula string, email string, telefono string) (*Residente, error) {
	nombre = strings.TrimSpace(nombre)
	if nombre == "" {
		return nil, errors.New("el nombre es obligatorio")
	}
	if err := validarCedula(cedula); err != nil {
		return nil, err
	}
	r := &Residente{nombre: nombre, cedula: cedula, contrasena: cedula}
	if err := r.SetEmail(email); err != nil {
		return nil, err
	}
	if err := r.SetTelefono(telefono); err != nil {
		return nil, err
	}
	return r, nil
}

// validarCedula es auxiliar (no exportada): una cédula ecuatoriana tiene 10 dígitos.
func validarCedula(cedula string) error {
	if len(cedula) != 10 {
		return fmt.Errorf("cédula %q inválida: debe tener 10 dígitos", cedula)
	}
	for _, c := range cedula {
		if c < '0' || c > '9' {
			return fmt.Errorf("cédula %q inválida: solo se permiten números", cedula)
		}
	}
	return nil
}

// Nombre devuelve el nombre del residente.
func (r Residente) Nombre() string { return r.nombre }

// Cedula devuelve la cédula del residente.
func (r Residente) Cedula() string { return r.cedula }

// Email devuelve el correo de contacto.
func (r Residente) Email() string { return r.email }

// Telefono devuelve el teléfono de contacto.
func (r Residente) Telefono() string { return r.telefono }

// CodigoUnidad devuelve la unidad asignada, o "" si aún no tiene.
func (r Residente) CodigoUnidad() string { return r.codigoUnidad }

// SetEmail cambia el correo. Debe tener una @ y un punto después.
func (r *Residente) SetEmail(email string) error {
	email = strings.TrimSpace(email)
	arroba := strings.Index(email, "@")
	if arroba < 1 || !strings.Contains(email[arroba:], ".") {
		return fmt.Errorf("email %q inválido", email)
	}
	r.email = email
	return nil
}

// SetTelefono cambia el teléfono. Debe tener entre 7 y 10 dígitos.
func (r *Residente) SetTelefono(telefono string) error {
	telefono = strings.TrimSpace(telefono)
	if len(telefono) < 7 || len(telefono) > 10 {
		return fmt.Errorf("teléfono %q inválido: debe tener entre 7 y 10 dígitos", telefono)
	}
	r.telefono = telefono
	return nil
}

// SetCodigoUnidad asigna el residente a una unidad.
func (r *Residente) SetCodigoUnidad(codigo string) error {
	if strings.TrimSpace(codigo) == "" {
		return errors.New("el código de la unidad es obligatorio")
	}
	r.codigoUnidad = codigo
	return nil
}

// CambiarContrasena pide la contraseña actual antes de aceptar la nueva.
func (r *Residente) CambiarContrasena(actual string, nueva string) error {
	if actual != r.contrasena {
		return ErrContrasenaIncorrecta
	}
	if len(nueva) < 6 {
		return errors.New("la contraseña nueva debe tener al menos 6 caracteres")
	}
	r.contrasena = nueva
	return nil
}

// Resumen devuelve una línea con los datos del residente.
func (r Residente) Resumen() string {
	unidad := r.codigoUnidad
	if unidad == "" {
		unidad = "sin unidad"
	}
	return fmt.Sprintf("%s (%s) - %s", r.nombre, r.cedula, unidad)
}

// Directorio guarda a los residentes. Map porque se buscan por cédula.
type Directorio struct {
	residentes map[string]*Residente
}

// NewDirectorio crea un directorio vacío.
func NewDirectorio() *Directorio {
	return &Directorio{residentes: make(map[string]*Residente)}
}

// CrearResidente da de alta un residente.
func (d *Directorio) CrearResidente(nombre string, cedula string, email string, telefono string) error {
	r, err := NewResidente(nombre, cedula, email, telefono)
	if err != nil {
		return err
	}
	if _, existe := d.residentes[cedula]; existe {
		return fmt.Errorf("%s: %w", cedula, ErrResidenteDuplicado)
	}
	d.residentes[cedula] = r
	return nil
}

// AsignarAUnidad vincula un residente a una unidad.
// Quien llama debe comprobar antes que la unidad exista (lo hacen demo.go y el servidor): así este paquete
// no depende del paquete unidades.
func (d *Directorio) AsignarAUnidad(cedula string, codigoUnidad string) error {
	r, err := d.ObtenerPerfil(cedula)
	if err != nil {
		return err
	}
	return r.SetCodigoUnidad(codigoUnidad)
}

// ActualizarContacto permite al residente cambiar su email y su teléfono.
func (d *Directorio) ActualizarContacto(cedula string, email string, telefono string) error {
	r, err := d.ObtenerPerfil(cedula)
	if err != nil {
		return err
	}
	// Se valida sobre una copia: si el teléfono falla, el email tampoco cambia.
	copia := *r
	if err := copia.SetEmail(email); err != nil {
		return err
	}
	if err := copia.SetTelefono(telefono); err != nil {
		return err
	}
	*r = copia
	return nil
}

// ObtenerPerfil busca un residente por cédula.
func (d *Directorio) ObtenerPerfil(cedula string) (*Residente, error) {
	r, ok := d.residentes[cedula]
	if !ok {
		return nil, fmt.Errorf("%s: %w", cedula, ErrResidenteNoExiste)
	}
	return r, nil
}

// CambiarContrasena actualiza la contraseña del residente.
func (d *Directorio) CambiarContrasena(cedula string, contrasenaActual string, contrasenaNueva string) error {
	r, err := d.ObtenerPerfil(cedula)
	if err != nil {
		return err
	}
	return r.CambiarContrasena(contrasenaActual, contrasenaNueva)
}

// ListarResidentes devuelve un resumen de los residentes, ordenado por cédula.
func (d *Directorio) ListarResidentes() []string {
	cedulas := make([]string, 0, len(d.residentes))
	for c := range d.residentes {
		cedulas = append(cedulas, c)
	}
	sort.Strings(cedulas)
	lista := make([]string, 0, len(cedulas))
	for _, c := range cedulas {
		lista = append(lista, d.residentes[c].Resumen())
	}
	return lista
}
