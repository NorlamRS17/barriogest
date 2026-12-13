package servidor

import (
	"fmt"
	"net/http"
	"strings"
)

// Los structs de este archivo terminados en JSON son solo el formato de entrada y salida.
// Las entidades del dominio tienen sus campos en minúscula (encapsulación), y encoding/json
// solo ve campos exportados. Por eso cada respuesta se arma con los getters de la entidad
// y se copia a uno de estos structs con etiquetas `json:"..."`.
// Así la API decide qué se muestra: por ejemplo, la contraseña del residente nunca sale.

// listarServicios responde la lista de servicios disponibles (útil para empezar a probar).
func (s *Servidor) listarServicios(w http.ResponseWriter, r *http.Request) {
	responderJSON(w, http.StatusOK, map[string]any{
		"sistema": "BarrioGest",
		"servicios": []string{
			"POST /unidades",
			"GET /unidades",
			"POST /residentes",
			"POST /alicuotas",
			"POST /pagos",
			"PUT /pagos/{id}/aprobar",
			"GET /unidades/{codigo}/estado-cuenta",
			"POST /areas",
			"POST /reservas",
			"POST /encuestas",
			"POST /encuestas/{id}/votos",
			"GET /encuestas/{id}/resultados",
		},
	})
}

// ---------- Unidades ----------

type unidadJSON struct {
	Codigo string `json:"codigo"`
	Tipo   string `json:"tipo"`
	Bloque string `json:"bloque"`
}

// crearUnidad atiende POST /unidades.
func (s *Servidor) crearUnidad(w http.ResponseWriter, r *http.Request) {
	var datos unidadJSON
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.padron.CrearUnidad(datos.Codigo, datos.Tipo, datos.Bloque); err != nil {
		responderError(w, err)
		return
	}
	u, _ := s.padron.ObtenerUnidad(strings.TrimSpace(datos.Codigo))
	responderJSON(w, http.StatusCreated, unidadJSON{Codigo: u.Codigo(), Tipo: u.Tipo(), Bloque: u.Bloque()})
}

// listarUnidades atiende GET /unidades. Solo lee, por eso usa RLock.
func (s *Servidor) listarUnidades(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	lista := []unidadJSON{} // vacío y no nil: así el JSON es [] y no null
	for _, codigo := range s.padron.Codigos() {
		u, _ := s.padron.ObtenerUnidad(codigo)
		lista = append(lista, unidadJSON{Codigo: u.Codigo(), Tipo: u.Tipo(), Bloque: u.Bloque()})
	}
	responderJSON(w, http.StatusOK, lista)
}

// ---------- Residentes ----------

type residenteJSON struct {
	Nombre       string `json:"nombre"`
	Cedula       string `json:"cedula"`
	Email        string `json:"email"`
	Telefono     string `json:"telefono"`
	CodigoUnidad string `json:"codigoUnidad"`
}

// crearResidente atiende POST /residentes: registra al residente y lo asigna a su unidad.
func (s *Servidor) crearResidente(w http.ResponseWriter, r *http.Request) {
	var datos residenteJSON
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	if strings.TrimSpace(datos.CodigoUnidad) == "" {
		responderError(w, fmt.Errorf("%w: falta codigoUnidad", ErrJSONInvalido))
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	// Igual que asignar() en main: residentes no importa unidades,
	// así que la existencia de la unidad se comprueba aquí, en el padrón.
	if _, err := s.padron.ObtenerUnidad(datos.CodigoUnidad); err != nil {
		responderError(w, err)
		return
	}
	if err := s.directorio.CrearResidente(datos.Nombre, datos.Cedula, datos.Email, datos.Telefono); err != nil {
		responderError(w, err)
		return
	}
	if err := s.directorio.AsignarAUnidad(datos.Cedula, datos.CodigoUnidad); err != nil {
		responderError(w, err)
		return
	}
	res, _ := s.directorio.ObtenerPerfil(datos.Cedula)
	responderJSON(w, http.StatusCreated, residenteJSON{
		Nombre: res.Nombre(), Cedula: res.Cedula(), Email: res.Email(),
		Telefono: res.Telefono(), CodigoUnidad: res.CodigoUnidad(),
	})
}

// verificarResidente comprueba que la cédula exista y que viva en esa unidad.
// Se llama con el mutex ya tomado.
func (s *Servidor) verificarResidente(cedula string, codigoUnidad string) error {
	res, err := s.directorio.ObtenerPerfil(cedula)
	if err != nil {
		return err
	}
	if res.CodigoUnidad() != codigoUnidad {
		return fmt.Errorf("%s en %s: %w", cedula, codigoUnidad, ErrResidenteNoPertenece)
	}
	return nil
}

// ---------- Finanzas ----------

type alicuotasJSON struct {
	Anio  int     `json:"anio"`
	Mes   int     `json:"mes"`
	Monto float64 `json:"monto"`
}

type alicuotasGeneradasJSON struct {
	Periodo  string   `json:"periodo"`
	Monto    float64  `json:"monto"`
	Unidades []string `json:"unidades"`
}

// generarAlicuotas atiende POST /alicuotas: cobra el mes a todas las unidades del padrón.
func (s *Servidor) generarAlicuotas(w http.ResponseWriter, r *http.Request) {
	var datos alicuotasJSON
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	codigos := s.padron.Codigos()
	if err := s.libro.GenerarAlicuotasMensuales(codigos, datos.Anio, datos.Mes, datos.Monto); err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusCreated, alicuotasGeneradasJSON{
		Periodo:  fmt.Sprintf("%04d-%02d", datos.Anio, datos.Mes),
		Monto:    datos.Monto,
		Unidades: codigos,
	})
}

type nuevoPagoJSON struct {
	Cedula       string  `json:"cedula"`
	CodigoUnidad string  `json:"codigoUnidad"`
	Monto        float64 `json:"monto"`
	Referencia   string  `json:"referencia"`
	Comprobante  string  `json:"comprobante"`
}

type pagoJSON struct {
	ID            string  `json:"id"`
	CodigoUnidad  string  `json:"codigoUnidad"`
	Monto         float64 `json:"monto"`
	Estado        string  `json:"estado"`
	MotivoRechazo string  `json:"motivoRechazo,omitempty"`
}

// responderPago busca el pago y lo envía como JSON. Se llama con el mutex ya tomado.
func (s *Servidor) responderPago(w http.ResponseWriter, estado int, idPago string) {
	p, err := s.libro.ObtenerPago(idPago)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, estado, pagoJSON{
		ID: p.ID(), CodigoUnidad: p.CodigoUnidad(), Monto: p.Monto(),
		Estado: p.Estado(), MotivoRechazo: p.MotivoRechazo(),
	})
}

// reportarPago atiende POST /pagos: el residente informa un pago, que queda Pendiente.
func (s *Servidor) reportarPago(w http.ResponseWriter, r *http.Request) {
	var datos nuevoPagoJSON
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.verificarResidente(datos.Cedula, datos.CodigoUnidad); err != nil {
		responderError(w, err)
		return
	}
	id, err := s.libro.ReportarPago(datos.Cedula, datos.CodigoUnidad, datos.Monto, datos.Referencia, datos.Comprobante)
	if err != nil {
		responderError(w, err)
		return
	}
	s.responderPago(w, http.StatusCreated, id)
}

// aprobarPago atiende PUT /pagos/{id}/aprobar (administrador).
func (s *Servidor) aprobarPago(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.libro.AprobarPago(id); err != nil {
		responderError(w, err)
		return
	}
	s.responderPago(w, http.StatusOK, id)
}

type estadoCuentaJSON struct {
	CodigoUnidad string  `json:"codigoUnidad"`
	Saldo        float64 `json:"saldo"`
	EnMora       bool    `json:"enMora"`
}

// estadoCuenta atiende GET /unidades/{codigo}/estado-cuenta.
func (s *Servidor) estadoCuenta(w http.ResponseWriter, r *http.Request) {
	codigo := r.PathValue("codigo")
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, err := s.padron.ObtenerUnidad(codigo); err != nil {
		responderError(w, err)
		return
	}
	saldo, err := s.libro.Saldo(codigo)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusOK, estadoCuentaJSON{CodigoUnidad: codigo, Saldo: saldo, EnMora: saldo > 0})
}

// ---------- Reservas ----------

type areaJSON struct {
	Nombre     string `json:"nombre"`
	HoraInicio string `json:"horaInicio"`
	HoraFin    string `json:"horaFin"`
}

// crearArea atiende POST /areas: registra un área común con su horario.
func (s *Servidor) crearArea(w http.ResponseWriter, r *http.Request) {
	var datos areaJSON
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.agenda.CrearArea(datos.Nombre, datos.HoraInicio, datos.HoraFin); err != nil {
		responderError(w, err)
		return
	}
	datos.Nombre = strings.TrimSpace(datos.Nombre)
	responderJSON(w, http.StatusCreated, datos)
}

type nuevaReservaJSON struct {
	Cedula       string `json:"cedula"`
	CodigoUnidad string `json:"codigoUnidad"`
	Area         string `json:"area"`
	Fecha        string `json:"fecha"`
	HoraInicio   string `json:"horaInicio"`
	HoraFin      string `json:"horaFin"`
}

type reservaJSON struct {
	ID     string `json:"id"`
	Estado string `json:"estado"`
	nuevaReservaJSON
}

// reservar atiende POST /reservas.
// La comprobación del choque de horario y el registro de la reserva ocurren dentro del
// mismo Lock: si dos solicitudes piden el mismo horario a la vez, la segunda espera,
// ve la primera reserva ya guardada y recibe 409. Sin el mutex, las dos podrían ver
// el horario libre y quedar las dos reservadas.
func (s *Servidor) reservar(w http.ResponseWriter, r *http.Request) {
	var datos nuevaReservaJSON
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.verificarResidente(datos.Cedula, datos.CodigoUnidad); err != nil {
		responderError(w, err)
		return
	}
	id, err := s.agenda.Reservar(datos.Cedula, datos.CodigoUnidad, datos.Area, datos.Fecha, datos.HoraInicio, datos.HoraFin)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusCreated, reservaJSON{ID: id, Estado: "Activa", nuevaReservaJSON: datos})
}

// ---------- Votaciones ----------

type nuevaEncuestaJSON struct {
	Titulo      string   `json:"titulo"`
	Opciones    []string `json:"opciones"`
	FechaCierre string   `json:"fechaCierre"`
}

type encuestaJSON struct {
	ID string `json:"id"`
	nuevaEncuestaJSON
}

// crearEncuesta atiende POST /encuestas (administrador).
func (s *Servidor) crearEncuesta(w http.ResponseWriter, r *http.Request) {
	var datos nuevaEncuestaJSON
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	id, err := s.asamblea.CrearEncuesta(datos.Titulo, datos.Opciones, datos.FechaCierre)
	if err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusCreated, encuestaJSON{ID: id, nuevaEncuestaJSON: datos})
}

type votoJSON struct {
	CodigoUnidad string `json:"codigoUnidad"`
	Opcion       string `json:"opcion"`
}

// votar atiende POST /encuestas/{id}/votos. Regla: un voto por unidad.
func (s *Servidor) votar(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var datos votoJSON
	if err := leerJSON(w, r, &datos); err != nil {
		responderError(w, err)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := s.padron.ObtenerUnidad(datos.CodigoUnidad); err != nil {
		responderError(w, err)
		return
	}
	if err := s.asamblea.Votar(id, datos.CodigoUnidad, datos.Opcion); err != nil {
		responderError(w, err)
		return
	}
	responderJSON(w, http.StatusCreated, map[string]string{
		"encuesta": id, "codigoUnidad": datos.CodigoUnidad, "opcion": datos.Opcion,
	})
}

type resultadoJSON struct {
	Opcion string `json:"opcion"`
	Votos  int    `json:"votos"`
}

type resultadosJSON struct {
	Encuesta   string          `json:"encuesta"`
	TotalVotos int             `json:"totalVotos"`
	Resultados []resultadoJSON `json:"resultados"`
}

// resultados atiende GET /encuestas/{id}/resultados.
func (s *Servidor) resultados(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	s.mu.RLock()
	defer s.mu.RUnlock()
	conteo, err := s.asamblea.Resultados(id)
	if err != nil {
		responderError(w, err)
		return
	}
	respuesta := resultadosJSON{Encuesta: id, Resultados: make([]resultadoJSON, 0, len(conteo))}
	for _, c := range conteo {
		respuesta.TotalVotos += c.Votos
		respuesta.Resultados = append(respuesta.Resultados, resultadoJSON{Opcion: c.Opcion, Votos: c.Votos})
	}
	responderJSON(w, http.StatusOK, respuesta)
}
