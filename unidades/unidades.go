// Package unidades: módulo del sistema "Unidades" (casas y departamentos del conjunto).
package unidades

import (
	"errors"
	"fmt"
	"sort"
	"strings"
)

// Errores con nombre: quien llama puede compararlos con errors.Is.
var (
	ErrUnidadNoExiste  = errors.New("la unidad no existe")
	ErrUnidadDuplicada = errors.New("ya existe una unidad con ese código")
)

const (
	TipoCasa         = "Casa"
	TipoDepartamento = "Departamento"
)

// Unidad es una casa o un departamento del conjunto.
// Sus campos están en minúscula: solo se leen y cambian por métodos que validan.
type Unidad struct {
	codigo string // ej. "Casa-10"; no tiene setter porque es la clave del padrón
	tipo   string
	bloque string
}

// NewUnidad valida los datos y devuelve la unidad lista para usar.
func NewUnidad(codigo string, tipo string, bloque string) (*Unidad, error) {
	codigo = strings.TrimSpace(codigo)
	if codigo == "" {
		return nil, errors.New("el código de la unidad es obligatorio")
	}
	u := &Unidad{codigo: codigo}
	// Se reutilizan los setters para no repetir las validaciones.
	if err := u.SetTipo(tipo); err != nil {
		return nil, err
	}
	if err := u.SetBloque(bloque); err != nil {
		return nil, err
	}
	return u, nil
}

// Codigo devuelve el código de la unidad.
func (u Unidad) Codigo() string { return u.codigo }

// Tipo devuelve "Casa" o "Departamento".
func (u Unidad) Tipo() string { return u.tipo }

// Bloque devuelve el bloque o la manzana de la unidad.
func (u Unidad) Bloque() string { return u.bloque }

// SetTipo cambia el tipo. Receptor puntero porque modifica la unidad.
func (u *Unidad) SetTipo(tipo string) error {
	if tipo != TipoCasa && tipo != TipoDepartamento {
		return fmt.Errorf("tipo %q inválido: use %q o %q", tipo, TipoCasa, TipoDepartamento)
	}
	u.tipo = tipo
	return nil
}

// SetBloque cambia el bloque. No puede quedar vacío.
func (u *Unidad) SetBloque(bloque string) error {
	bloque = strings.TrimSpace(bloque)
	if bloque == "" {
		return errors.New("el bloque es obligatorio")
	}
	u.bloque = bloque
	return nil
}

// Resumen describe la unidad en una línea.
func (u Unidad) Resumen() string {
	return fmt.Sprintf("%s (%s, bloque %s)", u.codigo, u.tipo, u.bloque)
}

// Padron guarda todas las unidades del conjunto.
// Se usa un map porque las unidades se buscan siempre por su código.
type Padron struct {
	unidades map[string]*Unidad
}

// NewPadron crea un padrón vacío. El map se inicializa aquí: escribir en un map nil causa panic.
func NewPadron() *Padron {
	return &Padron{unidades: make(map[string]*Unidad)}
}

// CrearUnidad registra una unidad nueva (ej. "Casa-10", "Depto-4B").
func (p *Padron) CrearUnidad(codigo string, tipo string, bloque string) error {
	u, err := NewUnidad(codigo, tipo, bloque)
	if err != nil {
		return err
	}
	if _, existe := p.unidades[u.Codigo()]; existe {
		return fmt.Errorf("%s: %w", u.Codigo(), ErrUnidadDuplicada)
	}
	p.unidades[u.Codigo()] = u
	return nil
}

// ModificarUnidad actualiza el tipo y el bloque de una unidad existente.
func (p *Padron) ModificarUnidad(codigo string, tipo string, bloque string) error {
	u, err := p.ObtenerUnidad(codigo)
	if err != nil {
		return err
	}
	// Se valida todo antes de cambiar algo, para no dejar la unidad a medio modificar.
	copia := *u
	if err := copia.SetTipo(tipo); err != nil {
		return err
	}
	if err := copia.SetBloque(bloque); err != nil {
		return err
	}
	*u = copia
	return nil
}

// EliminarUnidad da de baja una unidad del conjunto.
func (p *Padron) EliminarUnidad(codigo string) error {
	if _, existe := p.unidades[codigo]; !existe {
		return fmt.Errorf("%s: %w", codigo, ErrUnidadNoExiste)
	}
	delete(p.unidades, codigo)
	return nil
}

// ObtenerUnidad busca una unidad por su código (forma «coma ok» del map).
func (p *Padron) ObtenerUnidad(codigo string) (*Unidad, error) {
	u, ok := p.unidades[codigo]
	if !ok {
		return nil, fmt.Errorf("%s: %w", codigo, ErrUnidadNoExiste)
	}
	return u, nil
}

// Codigos devuelve los códigos de todas las unidades, ordenados.
// Finanzas los usa para generar la alícuota de cada unidad.
func (p *Padron) Codigos() []string {
	codigos := make([]string, 0, len(p.unidades))
	for codigo := range p.unidades {
		codigos = append(codigos, codigo)
	}
	// Un map no garantiza orden al recorrerlo; se ordena para que la salida sea siempre igual.
	sort.Strings(codigos)
	return codigos
}

// ListarUnidades devuelve un resumen de todas las unidades, ordenado por código.
func (p *Padron) ListarUnidades() []string {
	lista := make([]string, 0, len(p.unidades))
	for _, codigo := range p.Codigos() {
		lista = append(lista, p.unidades[codigo].Resumen())
	}
	return lista
}
