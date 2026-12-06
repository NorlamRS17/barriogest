// Package comunicados: módulo del sistema "Comunicados" (cartelera virtual).
package comunicados

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrComunicadoNoExiste = errors.New("el comunicado no existe")
	ErrYaArchivado        = errors.New("el comunicado ya está archivado")
)

// Comunicado es un aviso que la administración publica para todos los residentes.
type Comunicado struct {
	id        string
	titulo    string
	cuerpo    string
	categoria string
	archivado bool
}

// NewComunicado valida los datos del aviso.
func NewComunicado(id string, titulo string, cuerpo string, categoria string) (*Comunicado, error) {
	if strings.TrimSpace(categoria) == "" {
		return nil, errors.New("la categoría es obligatoria")
	}
	c := &Comunicado{id: id, categoria: categoria}
	if err := c.SetTitulo(titulo); err != nil {
		return nil, err
	}
	if err := c.SetCuerpo(cuerpo); err != nil {
		return nil, err
	}
	return c, nil
}

// ID devuelve el identificador del comunicado.
func (c Comunicado) ID() string { return c.id }

// Titulo devuelve el título del comunicado.
func (c Comunicado) Titulo() string { return c.titulo }

// Cuerpo devuelve el texto del comunicado.
func (c Comunicado) Cuerpo() string { return c.cuerpo }

// Archivado indica si el comunicado ya no se muestra en la cartelera.
func (c Comunicado) Archivado() bool { return c.archivado }

// SetTitulo cambia el título. Máximo 80 caracteres para que se lea completo en la cartelera.
func (c *Comunicado) SetTitulo(titulo string) error {
	titulo = strings.TrimSpace(titulo)
	if titulo == "" {
		return errors.New("el título es obligatorio")
	}
	if len([]rune(titulo)) > 80 { // se cuentan letras (runes), no bytes: "ñ" ocupa 2 bytes
		return fmt.Errorf("el título tiene %d caracteres; el máximo es 80", len([]rune(titulo)))
	}
	c.titulo = titulo
	return nil
}

// SetCuerpo cambia el texto del comunicado.
func (c *Comunicado) SetCuerpo(cuerpo string) error {
	if strings.TrimSpace(cuerpo) == "" {
		return errors.New("el cuerpo del comunicado es obligatorio")
	}
	c.cuerpo = cuerpo
	return nil
}

// Notificar arma el aviso para el residente.
// Con este método, Comunicado cumple la interfaz Notificable de main.go.
func (c Comunicado) Notificar() string {
	return fmt.Sprintf("Comunicado [%s]: %s - %s", c.categoria, c.titulo, c.cuerpo)
}

// Cartelera guarda los comunicados en un slice: el orden de publicación importa
// (se muestran del más antiguo al más reciente) y son pocos, así que buscarlos
// recorriendo el slice es suficiente.
type Cartelera struct {
	comunicados []*Comunicado
	siguiente   int
}

// NewCartelera crea una cartelera vacía.
func NewCartelera() *Cartelera {
	return &Cartelera{}
}

// Publicar crea un aviso visible para los residentes (administrador) y devuelve su id.
func (ca *Cartelera) Publicar(titulo string, cuerpo string, categoria string) (string, error) {
	id := fmt.Sprintf("C-%03d", ca.siguiente+1)
	c, err := NewComunicado(id, titulo, cuerpo, categoria)
	if err != nil {
		return "", err
	}
	ca.siguiente++
	ca.comunicados = append(ca.comunicados, c)
	return id, nil
}

// ObtenerComunicado busca un aviso por id.
func (ca *Cartelera) ObtenerComunicado(idComunicado string) (*Comunicado, error) {
	for _, c := range ca.comunicados {
		if c.id == idComunicado {
			return c, nil
		}
	}
	return nil, fmt.Errorf("%s: %w", idComunicado, ErrComunicadoNoExiste)
}

// Editar actualiza el título y el cuerpo de un comunicado.
func (ca *Cartelera) Editar(idComunicado string, titulo string, cuerpo string) error {
	c, err := ca.ObtenerComunicado(idComunicado)
	if err != nil {
		return err
	}
	// Se valida sobre una copia para no dejar el aviso con título nuevo y cuerpo viejo.
	copia := *c
	if err := copia.SetTitulo(titulo); err != nil {
		return err
	}
	if err := copia.SetCuerpo(cuerpo); err != nil {
		return err
	}
	*c = copia
	return nil
}

// Archivar retira un comunicado de la cartelera sin borrarlo.
func (ca *Cartelera) Archivar(idComunicado string) error {
	c, err := ca.ObtenerComunicado(idComunicado)
	if err != nil {
		return err
	}
	if c.archivado {
		return fmt.Errorf("%s: %w", idComunicado, ErrYaArchivado)
	}
	c.archivado = true
	return nil
}

// ListarActivos muestra la cartelera para el residente (solo los no archivados).
func (ca *Cartelera) ListarActivos() []string {
	var lista []string
	for _, c := range ca.comunicados {
		if !c.archivado {
			lista = append(lista, c.id+": "+c.titulo)
		}
	}
	return lista
}

// Activos devuelve los comunicados no archivados, para enviarlos como avisos.
func (ca *Cartelera) Activos() []*Comunicado {
	var lista []*Comunicado
	for _, c := range ca.comunicados {
		if !c.archivado {
			lista = append(lista, c)
		}
	}
	return lista
}
