package servidor

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// pedir envía una solicitud al enrutador sin abrir un puerto real (httptest.NewRecorder).
func pedir(t *testing.T, h http.Handler, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// esperar comprueba el código de estado y, si se pasa destino, decodifica el JSON de respuesta.
func esperar(t *testing.T, rec *httptest.ResponseRecorder, codigo int, destino any) {
	t.Helper()
	if rec.Code != codigo {
		t.Fatalf("código %d, se esperaba %d. Respuesta: %s", rec.Code, codigo, rec.Body.String())
	}
	if destino != nil {
		if err := json.Unmarshal(rec.Body.Bytes(), destino); err != nil {
			t.Fatalf("la respuesta no es JSON válido: %v (%s)", err, rec.Body.String())
		}
	}
}

// conjuntoBase crea dos casas con un residente cada una y la alícuota de diciembre.
func conjuntoBase(t *testing.T) http.Handler {
	t.Helper()
	h := New().Rutas()
	esperar(t, pedir(t, h, "POST", "/unidades", `{"codigo":"Casa-10","tipo":"Casa","bloque":"A"}`), 201, nil)
	esperar(t, pedir(t, h, "POST", "/unidades", `{"codigo":"Casa-12","tipo":"Casa","bloque":"A"}`), 201, nil)
	esperar(t, pedir(t, h, "POST", "/residentes",
		`{"nombre":"Ana Torres","cedula":"1712345678","email":"ana@mail.ec","telefono":"0991234567","codigoUnidad":"Casa-10"}`), 201, nil)
	esperar(t, pedir(t, h, "POST", "/residentes",
		`{"nombre":"Luis Vera","cedula":"1723456789","email":"luis@mail.ec","telefono":"0987654321","codigoUnidad":"Casa-12"}`), 201, nil)
	esperar(t, pedir(t, h, "POST", "/alicuotas", `{"anio":2026,"mes":12,"monto":50}`), 201, nil)
	esperar(t, pedir(t, h, "POST", "/areas", `{"nombre":"Salón comunal","horaInicio":"08:00","horaFin":"22:00"}`), 201, nil)
	return h
}

// pagarYAprobar deja a Casa-10 (Ana) al día.
func pagarYAprobar(t *testing.T, h http.Handler) {
	t.Helper()
	var pago pagoJSON
	esperar(t, pedir(t, h, "POST", "/pagos",
		`{"cedula":"1712345678","codigoUnidad":"Casa-10","monto":50,"referencia":"TRF-1","comprobante":"ana.pdf"}`), 201, &pago)
	esperar(t, pedir(t, h, "PUT", "/pagos/"+pago.ID+"/aprobar", ""), 200, nil)
}

// ---------- Pruebas de cada servicio (casos válidos e inválidos) ----------

func TestServiciosDeUnidades(t *testing.T) {
	h := New().Rutas()

	var creada unidadJSON
	esperar(t, pedir(t, h, "POST", "/unidades", `{"codigo":"Casa-10","tipo":"Casa","bloque":"A"}`), 201, &creada)
	if creada.Codigo != "Casa-10" || creada.Tipo != "Casa" {
		t.Errorf("unidad creada incorrecta: %+v", creada)
	}

	casos := []struct {
		nombre, cuerpo string
		codigo         int
	}{
		{"código repetido → 409", `{"codigo":"Casa-10","tipo":"Casa","bloque":"A"}`, 409},
		{"tipo inválido → 400", `{"codigo":"Of-1","tipo":"Oficina","bloque":"C"}`, 400},
		{"JSON mal formado → 400", `{"codigo":`, 400},
		{"campo desconocido → 400", `{"codgo":"Casa-11","tipo":"Casa","bloque":"A"}`, 400},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			var e errorJSON
			esperar(t, pedir(t, h, "POST", "/unidades", c.cuerpo), c.codigo, &e)
			if e.Error == "" {
				t.Error("la respuesta de error debe traer un mensaje")
			}
		})
	}

	var lista []unidadJSON
	esperar(t, pedir(t, h, "GET", "/unidades", ""), 200, &lista)
	if len(lista) != 1 {
		t.Errorf("GET /unidades: se esperaba 1 unidad, llegaron %d", len(lista))
	}
}

func TestServicioResidentes(t *testing.T) {
	h := New().Rutas()
	esperar(t, pedir(t, h, "POST", "/unidades", `{"codigo":"Casa-10","tipo":"Casa","bloque":"A"}`), 201, nil)

	t.Run("unidad inexistente → 404", func(t *testing.T) {
		esperar(t, pedir(t, h, "POST", "/residentes",
			`{"nombre":"María","cedula":"1734567890","email":"m@mail.ec","telefono":"0976543210","codigoUnidad":"Casa-99"}`), 404, nil)
	})
	t.Run("cédula inválida → 400", func(t *testing.T) {
		esperar(t, pedir(t, h, "POST", "/residentes",
			`{"nombre":"Pedro","cedula":"123","email":"p@mail.ec","telefono":"0990000000","codigoUnidad":"Casa-10"}`), 400, nil)
	})
	t.Run("la contraseña nunca sale en el JSON", func(t *testing.T) {
		rec := pedir(t, h, "POST", "/residentes",
			`{"nombre":"Ana","cedula":"1712345678","email":"ana@mail.ec","telefono":"0991234567","codigoUnidad":"Casa-10"}`)
		esperar(t, rec, 201, nil)
		if strings.Contains(strings.ToLower(rec.Body.String()), "contrasena") {
			t.Errorf("la respuesta expone la contraseña: %s", rec.Body.String())
		}
	})
}

func TestServiciosDeFinanzas(t *testing.T) {
	h := conjuntoBase(t)

	t.Run("no se cobra dos veces el mismo mes → 409", func(t *testing.T) {
		esperar(t, pedir(t, h, "POST", "/alicuotas", `{"anio":2026,"mes":12,"monto":50}`), 409, nil)
	})
	t.Run("pago de otra unidad → 400", func(t *testing.T) {
		esperar(t, pedir(t, h, "POST", "/pagos",
			`{"cedula":"1712345678","codigoUnidad":"Casa-12","monto":50,"referencia":"T","comprobante":"c.pdf"}`), 400, nil)
	})
	t.Run("aprobar un pago que no existe → 404", func(t *testing.T) {
		esperar(t, pedir(t, h, "PUT", "/pagos/P-999/aprobar", ""), 404, nil)
	})

	var pago pagoJSON
	esperar(t, pedir(t, h, "POST", "/pagos",
		`{"cedula":"1712345678","codigoUnidad":"Casa-10","monto":50,"referencia":"TRF-1","comprobante":"ana.pdf"}`), 201, &pago)
	if pago.Estado != "Pendiente" {
		t.Errorf("un pago nuevo debe estar Pendiente, está %q", pago.Estado)
	}
	esperar(t, pedir(t, h, "PUT", "/pagos/"+pago.ID+"/aprobar", ""), 200, &pago)
	if pago.Estado != "Aprobado" {
		t.Errorf("tras aprobar, el estado es %q", pago.Estado)
	}
	t.Run("aprobar dos veces → 409", func(t *testing.T) {
		esperar(t, pedir(t, h, "PUT", "/pagos/"+pago.ID+"/aprobar", ""), 409, nil)
	})
}

func TestServiciosDeVotaciones(t *testing.T) {
	h := conjuntoBase(t)
	var enc encuestaJSON
	esperar(t, pedir(t, h, "POST", "/encuestas",
		`{"titulo":"¿Pintar la fachada?","opciones":["Sí","No"],"fechaCierre":"2026-12-31"}`), 201, &enc)

	ruta := "/encuestas/" + enc.ID + "/votos"
	esperar(t, pedir(t, h, "POST", ruta, `{"codigoUnidad":"Casa-10","opcion":"Sí"}`), 201, nil)
	t.Run("segundo voto de la misma unidad → 409", func(t *testing.T) {
		esperar(t, pedir(t, h, "POST", ruta, `{"codigoUnidad":"Casa-10","opcion":"No"}`), 409, nil)
	})
	t.Run("opción inexistente → 400", func(t *testing.T) {
		esperar(t, pedir(t, h, "POST", ruta, `{"codigoUnidad":"Casa-12","opcion":"Tal vez"}`), 400, nil)
	})
	t.Run("encuesta inexistente → 404", func(t *testing.T) {
		esperar(t, pedir(t, h, "GET", "/encuestas/E-999/resultados", ""), 404, nil)
	})

	var res resultadosJSON
	esperar(t, pedir(t, h, "GET", "/encuestas/"+enc.ID+"/resultados", ""), 200, &res)
	if res.TotalVotos != 1 || res.Resultados[0].Votos != 1 {
		t.Errorf("resultados inesperados: %+v", res)
	}
}

// ---------- Escenarios de aceptación (pasos de un usuario) ----------

// Escenario 1: "El administrador registra una casa y luego la consulta en el listado."
func TestEscenarioCrearYConsultarUnidad(t *testing.T) {
	h := New().Rutas()
	esperar(t, pedir(t, h, "POST", "/unidades", `{"codigo":"Depto-4B","tipo":"Departamento","bloque":"B"}`), 201, nil)

	var lista []unidadJSON
	esperar(t, pedir(t, h, "GET", "/unidades", ""), 200, &lista)
	if len(lista) != 1 || lista[0].Codigo != "Depto-4B" || lista[0].Bloque != "B" {
		t.Errorf("la unidad creada no aparece en el listado: %+v", lista)
	}
}

// Escenario 2: "Un residente al día paga su alícuota, el administrador lo aprueba,
// consulta su estado de cuenta y reserva el salón."
func TestEscenarioResidenteAlDiaReserva(t *testing.T) {
	h := conjuntoBase(t)
	pagarYAprobar(t, h)

	var cuenta estadoCuentaJSON
	esperar(t, pedir(t, h, "GET", "/unidades/Casa-10/estado-cuenta", ""), 200, &cuenta)
	if cuenta.Saldo != 0 || cuenta.EnMora {
		t.Fatalf("Casa-10 debía estar al día: %+v", cuenta)
	}

	var reserva reservaJSON
	esperar(t, pedir(t, h, "POST", "/reservas",
		`{"cedula":"1712345678","codigoUnidad":"Casa-10","area":"Salón comunal","fecha":"2026-12-20","horaInicio":"10:00","horaFin":"12:00"}`),
		201, &reserva)
	if reserva.ID == "" || reserva.Estado != "Activa" {
		t.Errorf("reserva inesperada: %+v", reserva)
	}
}

// Escenario 3: "Un residente en mora intenta reservar y el sistema se lo impide."
func TestEscenarioResidenteEnMoraNoReserva(t *testing.T) {
	h := conjuntoBase(t)

	var cuenta estadoCuentaJSON
	esperar(t, pedir(t, h, "GET", "/unidades/Casa-12/estado-cuenta", ""), 200, &cuenta)
	if !cuenta.EnMora || cuenta.Saldo != 50 {
		t.Fatalf("Casa-12 debía estar en mora con $50: %+v", cuenta)
	}

	var e errorJSON
	esperar(t, pedir(t, h, "POST", "/reservas",
		`{"cedula":"1723456789","codigoUnidad":"Casa-12","area":"Salón comunal","fecha":"2026-12-20","horaInicio":"16:00","horaFin":"17:00"}`),
		409, &e)
	if !strings.Contains(e.Error, "mora") {
		t.Errorf("el mensaje debía mencionar la mora: %q", e.Error)
	}
}

// ---------- Concurrencia ----------

// Muchas solicitudes a la vez sobre el mismo map: sin el mutex el programa
// termina con "fatal error: concurrent map writes" o pierde unidades.
func TestConcurrenciaCrearUnidades(t *testing.T) {
	h := New().Rutas()
	const n = 200

	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cuerpo := fmt.Sprintf(`{"codigo":"Casa-%d","tipo":"Casa","bloque":"A"}`, i)
			if rec := pedir(t, h, "POST", "/unidades", cuerpo); rec.Code != 201 {
				t.Errorf("Casa-%d: código %d", i, rec.Code)
			}
			pedir(t, h, "GET", "/unidades", "") // lecturas mezcladas con escrituras
		}()
	}
	wg.Wait()

	var lista []unidadJSON
	esperar(t, pedir(t, h, "GET", "/unidades", ""), 200, &lista)
	if len(lista) != n {
		t.Errorf("se crearon %d unidades, se esperaban %d", len(lista), n)
	}
}

// Muchos residentes piden el mismo horario a la vez: solo uno puede quedarse con él.
// Prueba que "revisar si está libre" y "guardar la reserva" ocurren juntos, bajo el mismo Lock.
func TestConcurrenciaMismoHorarioUnaSolaReserva(t *testing.T) {
	h := conjuntoBase(t)
	pagarYAprobar(t, h)
	const n = 50

	var (
		wg      sync.WaitGroup
		mu      sync.Mutex // protege los contadores de la prueba, que también son compartidos
		creadas int
		choques int
	)
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			rec := pedir(t, h, "POST", "/reservas",
				`{"cedula":"1712345678","codigoUnidad":"Casa-10","area":"Salón comunal","fecha":"2026-12-24","horaInicio":"18:00","horaFin":"20:00"}`)
			mu.Lock()
			defer mu.Unlock()
			switch rec.Code {
			case 201:
				creadas++
			case 409:
				choques++
			default:
				t.Errorf("código inesperado %d: %s", rec.Code, rec.Body.String())
			}
		}()
	}
	wg.Wait()

	if creadas != 1 || choques != n-1 {
		t.Errorf("creadas = %d, choques = %d; se esperaba 1 y %d", creadas, choques, n-1)
	}
}

// Las mismas solicitudes simultáneas, pero sobre un servidor HTTP real (httptest.NewServer):
// cada una llega por la red y net/http la atiende en su propia goroutine.
func TestConcurrenciaServidorReal(t *testing.T) {
	srv := httptest.NewServer(New().Rutas())
	defer srv.Close()
	const n = 100

	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			cuerpo := fmt.Sprintf(`{"codigo":"Depto-%d","tipo":"Departamento","bloque":"B"}`, i)
			resp, err := http.Post(srv.URL+"/unidades", "application/json", strings.NewReader(cuerpo))
			if err != nil {
				t.Errorf("solicitud %d: %v", i, err)
				return
			}
			resp.Body.Close()
			if resp.StatusCode != 201 {
				t.Errorf("solicitud %d: código %d", i, resp.StatusCode)
			}
		}()
	}
	wg.Wait()

	resp, err := http.Get(srv.URL + "/unidades")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var lista []unidadJSON
	if err := json.NewDecoder(resp.Body).Decode(&lista); err != nil {
		t.Fatal(err)
	}
	if len(lista) != n {
		t.Errorf("se crearon %d unidades, se esperaban %d", len(lista), n)
	}
}
