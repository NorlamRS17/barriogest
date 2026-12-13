// Package servidor expone BarrioGest como servicios web que reciben y responden JSON.
//
// La lógica de negocio sigue en los paquetes de cada módulo (unidades, finanzas, reservas...).
// Este paquete solo traduce: lee el JSON de la solicitud, llama al método del módulo
// y convierte el resultado (o el error) en una respuesta HTTP.
package servidor

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"sync"

	"barriogest/finanzas"
	"barriogest/reservas"
	"barriogest/residentes"
	"barriogest/unidades"
	"barriogest/votaciones"
)

// Errores propios de la capa web.
var (
	ErrJSONInvalido         = errors.New("el cuerpo de la solicitud no es un JSON válido")
	ErrResidenteNoPertenece = errors.New("el residente no está asignado a esa unidad")
)

// Servidor guarda los registros de cada módulo y los protege para el acceso concurrente.
//
// Concurrencia: net/http atiende cada solicitud en su propia goroutine, así que varias
// solicitudes pueden tocar los mismos maps y slices al mismo tiempo. Los registros no son
// seguros para eso (escribir en un map desde dos goroutines a la vez es una carrera de datos).
// Por eso todo acceso pasa por mu:
//   - Lock (exclusivo) en las operaciones que modifican.
//   - RLock (compartido) en las consultas: varias lecturas pueden ir a la vez.
//
// Se usa UN solo mutex para todos los registros porque varias operaciones tocan más de uno
// (una reserva consulta el directorio, el padrón y el libro). Con un mutex por registro habría
// que tomar varios en el orden correcto, con riesgo de bloqueo mutuo (deadlock).
type Servidor struct {
	mu         sync.RWMutex
	padron     *unidades.Padron
	directorio *residentes.Directorio
	libro      *finanzas.Libro
	agenda     *reservas.Agenda
	asamblea   *votaciones.Asamblea
}

// New crea un servidor con los registros vacíos y conectados entre sí.
func New() *Servidor {
	libro := finanzas.NewLibro()
	return &Servidor{
		padron:     unidades.NewPadron(),
		directorio: residentes.NewDirectorio(),
		libro:      libro,
		agenda:     reservas.NewAgenda(libro), // *finanzas.Libro cumple reservas.ConsultorMora
		asamblea:   votaciones.NewAsamblea(),
	}
}

// Rutas devuelve el enrutador con todos los servicios.
// Los patrones "MÉTODO /ruta/{parametro}" son del enrutador estándar de Go (net/http).
func (s *Servidor) Rutas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.listarServicios)

	mux.HandleFunc("POST /unidades", s.crearUnidad)
	mux.HandleFunc("GET /unidades", s.listarUnidades)
	mux.HandleFunc("POST /residentes", s.crearResidente)
	mux.HandleFunc("POST /alicuotas", s.generarAlicuotas)
	mux.HandleFunc("POST /pagos", s.reportarPago)
	mux.HandleFunc("PUT /pagos/{id}/aprobar", s.aprobarPago)
	mux.HandleFunc("GET /unidades/{codigo}/estado-cuenta", s.estadoCuenta)
	mux.HandleFunc("POST /areas", s.crearArea)
	mux.HandleFunc("POST /reservas", s.reservar)
	mux.HandleFunc("POST /encuestas", s.crearEncuesta)
	mux.HandleFunc("POST /encuestas/{id}/votos", s.votar)
	mux.HandleFunc("GET /encuestas/{id}/resultados", s.resultados)
	return mux
}

// leerJSON decodifica el cuerpo de la solicitud en destino.
// Rechaza campos desconocidos (así un error de escritura como "codgo" no pasa en silencio)
// y limita el tamaño del cuerpo a 1 MB.
func leerJSON(w http.ResponseWriter, r *http.Request, destino any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(destino); err != nil {
		return fmt.Errorf("%w: %v", ErrJSONInvalido, err)
	}
	return nil
}

// responderJSON escribe el código de estado y el valor como JSON.
func responderJSON(w http.ResponseWriter, estado int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(estado)
	if err := json.NewEncoder(w).Encode(valor); err != nil {
		// El código de estado ya se envió: solo queda registrar el problema.
		log.Printf("no se pudo escribir la respuesta: %v", err)
	}
}

// errorJSON es el formato de todas las respuestas de error.
type errorJSON struct {
	Error string `json:"error"`
}

// responderError traduce un error del dominio a un código HTTP y lo envía como JSON.
func responderError(w http.ResponseWriter, err error) {
	responderJSON(w, codigoHTTP(err), errorJSON{Error: err.Error()})
}

// Errores que significan "no existe" → 404 Not Found.
var noEncontrados = []error{
	unidades.ErrUnidadNoExiste,
	residentes.ErrResidenteNoExiste,
	finanzas.ErrPagoNoExiste,
	finanzas.ErrSinMovimientos,
	reservas.ErrAreaNoExiste,
	votaciones.ErrEncuestaNoExiste,
}

// Errores que chocan con el estado actual del sistema → 409 Conflict.
var conflictos = []error{
	unidades.ErrUnidadDuplicada,
	residentes.ErrResidenteDuplicado,
	finanzas.ErrAlicuotaDuplicada,
	finanzas.ErrPagoYaRevisado,
	reservas.ErrAreaDuplicada,
	reservas.ErrChoqueHorario,
	reservas.ErrUnidadEnMora,
	votaciones.ErrYaVoto,
	votaciones.ErrEncuestaCerrada,
}

// codigoHTTP elige el código de estado según el error, usando errors.Is:
// funciona porque los módulos envuelven sus errores con %w.
// Cualquier otro error es un dato inválido → 400 Bad Request.
func codigoHTTP(err error) int {
	for _, e := range noEncontrados {
		if errors.Is(err, e) {
			return http.StatusNotFound
		}
	}
	for _, e := range conflictos {
		if errors.Is(err, e) {
			return http.StatusConflict
		}
	}
	return http.StatusBadRequest
}
