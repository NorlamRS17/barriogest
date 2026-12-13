// Package votaciones: módulo del sistema "Votaciones y encuestas".
// Regla de negocio: 1 voto por unidad (casa o departamento), no por residente.
package votaciones

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrEncuestaNoExiste = errors.New("la encuesta no existe")
	ErrEncuestaCerrada  = errors.New("la encuesta está cerrada")
	ErrYaVoto           = errors.New("la unidad ya votó en esta encuesta")
	ErrOpcionInvalida   = errors.New("la opción no existe en la encuesta")
)

// Encuesta es una votación de la comunidad.
//   - opciones es un slice: el orden en que se muestran las opciones importa.
//   - votos es un map unidad → opción: así se comprueba al instante si una unidad ya votó.
type Encuesta struct {
	id          string
	titulo      string
	opciones    []string
	fechaCierre string
	cerrada     bool
	votos       map[string]string
}

// NewEncuesta valida los datos. Pide al menos dos opciones distintas.
func NewEncuesta(id string, titulo string, opciones []string, fechaCierre string) (*Encuesta, error) {
	if strings.TrimSpace(titulo) == "" {
		return nil, errors.New("el título de la encuesta es obligatorio")
	}
	if len(opciones) < 2 {
		return nil, errors.New("la encuesta necesita al menos dos opciones")
	}
	vistas := make(map[string]bool)
	for _, o := range opciones {
		if strings.TrimSpace(o) == "" || vistas[o] {
			return nil, fmt.Errorf("opción %q vacía o repetida", o)
		}
		vistas[o] = true
	}
	if _, err := time.Parse("2006-01-02", fechaCierre); err != nil {
		return nil, fmt.Errorf("fecha de cierre %q inválida: use el formato AAAA-MM-DD", fechaCierre)
	}
	// Se guarda una copia de las opciones: si quien llama modifica su slice después,
	// la encuesta no cambia (dos slices pueden compartir el mismo arreglo de fondo).
	copiaOpciones := make([]string, len(opciones))
	copy(copiaOpciones, opciones)
	return &Encuesta{
		id: id, titulo: titulo, opciones: copiaOpciones,
		fechaCierre: fechaCierre, votos: make(map[string]string),
	}, nil
}

// ID devuelve el identificador de la encuesta.
func (e Encuesta) ID() string { return e.id }

// Titulo devuelve el título de la encuesta.
func (e Encuesta) Titulo() string { return e.titulo }

// Cerrada indica si la encuesta ya no acepta votos.
func (e Encuesta) Cerrada() bool { return e.cerrada }

func (e Encuesta) tieneOpcion(opcion string) bool {
	for _, o := range e.opciones {
		if o == opcion {
			return true
		}
	}
	return false
}

// Asamblea guarda las encuestas: map para buscar por id y slice para listarlas en orden.
type Asamblea struct {
	encuestas map[string]*Encuesta
	orden     []string
	siguiente int
}

// NewAsamblea crea una asamblea vacía.
func NewAsamblea() *Asamblea {
	return &Asamblea{encuestas: make(map[string]*Encuesta)}
}

// CrearEncuesta publica una encuesta o votación (administrador) y devuelve su id.
func (a *Asamblea) CrearEncuesta(titulo string, opciones []string, fechaCierre string) (string, error) {
	id := fmt.Sprintf("E-%03d", a.siguiente+1)
	e, err := NewEncuesta(id, titulo, opciones, fechaCierre)
	if err != nil {
		return "", err
	}
	a.siguiente++
	a.encuestas[id] = e
	a.orden = append(a.orden, id)
	return id, nil
}

// ObtenerEncuesta busca una encuesta por id.
func (a *Asamblea) ObtenerEncuesta(idEncuesta string) (*Encuesta, error) {
	e, ok := a.encuestas[idEncuesta]
	if !ok {
		return nil, fmt.Errorf("%s: %w", idEncuesta, ErrEncuestaNoExiste)
	}
	return e, nil
}

// Votar registra el voto de una unidad (máximo 1 por unidad).
func (a *Asamblea) Votar(idEncuesta string, codigoUnidad string, opcion string) error {
	if codigoUnidad == "" {
		return errors.New("el código de la unidad es obligatorio")
	}
	e, err := a.ObtenerEncuesta(idEncuesta)
	if err != nil {
		return err
	}
	if e.cerrada {
		return fmt.Errorf("%s: %w", idEncuesta, ErrEncuestaCerrada)
	}
	if !e.tieneOpcion(opcion) {
		return fmt.Errorf("%q: %w", opcion, ErrOpcionInvalida)
	}
	if a.yaVotoUnidad(idEncuesta, codigoUnidad) {
		return fmt.Errorf("%s: %w", codigoUnidad, ErrYaVoto)
	}
	e.votos[codigoUnidad] = opcion
	return nil
}

// yaVotoUnidad es auxiliar (no exportada): controla 1 voto por unidad.
// La clave del map es la unidad, no la cédula: si dos residentes viven en la
// misma casa, el segundo encuentra el voto ya registrado.
func (a *Asamblea) yaVotoUnidad(idEncuesta string, codigoUnidad string) bool {
	e, ok := a.encuestas[idEncuesta]
	if !ok {
		return false
	}
	_, voto := e.votos[codigoUnidad]
	return voto
}

// CerrarEncuesta cierra la votación y deja de aceptar votos.
func (a *Asamblea) CerrarEncuesta(idEncuesta string) error {
	e, err := a.ObtenerEncuesta(idEncuesta)
	if err != nil {
		return err
	}
	if e.cerrada {
		return fmt.Errorf("%s: %w", idEncuesta, ErrEncuestaCerrada)
	}
	e.cerrada = true
	return nil
}

// ResultadoOpcion es el conteo de una opción. Es una copia de solo lectura:
// cambiarla no afecta a la encuesta, por eso sus campos pueden ser exportados.
type ResultadoOpcion struct {
	Opcion string
	Votos  int
}

// Resultados devuelve el conteo de votos por opción, en el orden de las opciones.
func (a *Asamblea) Resultados(idEncuesta string) ([]ResultadoOpcion, error) {
	e, err := a.ObtenerEncuesta(idEncuesta)
	if err != nil {
		return nil, err
	}
	conteo := make(map[string]int)
	for _, opcion := range e.votos {
		conteo[opcion]++
	}
	resultados := make([]ResultadoOpcion, 0, len(e.opciones))
	for _, o := range e.opciones { // se recorre el slice, no el map, para respetar el orden
		resultados = append(resultados, ResultadoOpcion{Opcion: o, Votos: conteo[o]})
	}
	return resultados, nil
}

// ConsultarResultados devuelve el conteo de votos por opción como texto de una línea.
func (a *Asamblea) ConsultarResultados(idEncuesta string) (string, error) {
	resultados, err := a.Resultados(idEncuesta)
	if err != nil {
		return "", err
	}
	e := a.encuestas[idEncuesta]
	partes := make([]string, 0, len(resultados))
	for _, r := range resultados {
		partes = append(partes, fmt.Sprintf("%s: %d", r.Opcion, r.Votos))
	}
	return fmt.Sprintf("%s (%d votos) → %s", e.titulo, len(e.votos), strings.Join(partes, ", ")), nil
}

// ListarEncuestas lista las encuestas. Si soloActivas es true, omite las cerradas.
func (a *Asamblea) ListarEncuestas(soloActivas bool) []string {
	var lista []string
	for _, id := range a.orden {
		e := a.encuestas[id]
		if soloActivas && e.cerrada {
			continue
		}
		estado := "abierta"
		if e.cerrada {
			estado = "cerrada"
		}
		lista = append(lista, fmt.Sprintf("%s: %s (%s, cierra %s)", e.id, e.titulo, estado, e.fechaCierre))
	}
	return lista
}
