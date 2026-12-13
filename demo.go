// demo.go: recorrido de demostración por consola de los nueve módulos (segundo avance).
// Crea el registro de cada módulo, los conecta y prueba casos válidos e inválidos.
//
// Ejecutar desde la raíz del repositorio: go run . -demo
package main

import (
	"errors"
	"fmt"

	"barriogest/accesos"
	"barriogest/comunicados"
	"barriogest/finanzas"
	"barriogest/incidencias"
	"barriogest/paqueteria"
	"barriogest/reservas"
	"barriogest/residentes"
	"barriogest/unidades"
	"barriogest/votaciones"
)

// Notificable es cualquier cosa que genera un aviso para el residente.
// La implementan, sin declararlo, comunicados.Comunicado, paqueteria.Paquete y accesos.Visita:
// a cada uno le basta con tener el método Notificar() string.
type Notificable interface {
	Notificar() string
}

// enviarAvisos recibe la interfaz, no un tipo concreto: funciona igual con un comunicado,
// un paquete o una visita (polimorfismo). Mañana podría enviarse por correo o por push
// sin cambiar los módulos que generan los avisos.
func enviarAvisos(avisos []Notificable) {
	for _, a := range avisos {
		fmt.Println("  [AVISO]", a.Notificar())
	}
}

// revisar imprime el resultado de una operación. Todo error se revisa: nunca se descarta.
func revisar(accion string, err error) bool {
	if err != nil {
		fmt.Println("  [ERROR]", accion+":", err)
		return false
	}
	fmt.Println("  [OK]   ", accion)
	return true
}

func titulo(texto string) {
	fmt.Println()
	fmt.Println("==", texto, "==")
}

func listar(lineas []string) {
	if len(lineas) == 0 {
		fmt.Println("    (vacío)")
	}
	for _, l := range lineas {
		fmt.Println("    -", l)
	}
}

// ejecutarDemo recorre los nueve módulos e imprime el resultado de cada operación.
func ejecutarDemo() {
	fmt.Println("BarrioGest — gestión de condominios, conjuntos y barrios")

	// Un registro por módulo. Los paquetes no se importan entre sí: main los conecta.
	padron := unidades.NewPadron()
	directorio := residentes.NewDirectorio()
	libro := finanzas.NewLibro()
	agenda := reservas.NewAgenda(libro) // *finanzas.Libro cumple reservas.ConsultorMora
	garita := accesos.NewGarita()
	recepcion := paqueteria.NewRecepcion()
	bandeja := incidencias.NewBandeja()
	cartelera := comunicados.NewCartelera()
	asamblea := votaciones.NewAsamblea()

	demoUnidades(padron)
	demoResidentes(directorio, padron)
	demoFinanzas(libro, padron)
	demoReservas(agenda)
	idVisita := demoAccesos(garita)
	idPaquete := demoPaqueteria(recepcion)
	demoIncidencias(bandeja)
	demoComunicados(cartelera)
	demoVotaciones(asamblea)
	demoAvisos(cartelera, recepcion, garita, idPaquete, idVisita)
}

func demoUnidades(p *unidades.Padron) {
	titulo("1. Unidades")
	revisar("Crear Casa-10", p.CrearUnidad("Casa-10", unidades.TipoCasa, "A"))
	revisar("Crear Casa-12", p.CrearUnidad("Casa-12", unidades.TipoCasa, "A"))
	revisar("Crear Depto-4B", p.CrearUnidad("Depto-4B", unidades.TipoDepartamento, "B"))
	revisar("Crear Casa-10 otra vez", p.CrearUnidad("Casa-10", unidades.TipoCasa, "A"))
	revisar("Crear unidad tipo Oficina", p.CrearUnidad("Of-1", "Oficina", "C"))
	revisar("Mover Depto-4B al bloque C", p.ModificarUnidad("Depto-4B", unidades.TipoDepartamento, "C"))
	listar(p.ListarUnidades())
}

// asignar comprueba en el padrón que la unidad exista antes de asignarla.
// Así se respeta la regla sin que el paquete residentes importe el paquete unidades.
func asignar(d *residentes.Directorio, p *unidades.Padron, cedula string, codigo string) error {
	if _, err := p.ObtenerUnidad(codigo); err != nil {
		return err
	}
	return d.AsignarAUnidad(cedula, codigo)
}

func demoResidentes(d *residentes.Directorio, p *unidades.Padron) {
	titulo("2. Residentes")
	revisar("Registrar a Ana", d.CrearResidente("Ana Torres", "1712345678", "ana@mail.ec", "0991234567"))
	revisar("Registrar a Luis", d.CrearResidente("Luis Vera", "1723456789", "luis@mail.ec", "0987654321"))
	revisar("Registrar a María", d.CrearResidente("María Paz", "1734567890", "maria@mail.ec", "0976543210"))
	revisar("Registrar con cédula 123", d.CrearResidente("Pedro", "123", "pedro@mail.ec", "0990000000"))
	revisar("Asignar Ana → Casa-10", asignar(d, p, "1712345678", "Casa-10"))
	revisar("Asignar Luis → Casa-12", asignar(d, p, "1723456789", "Casa-12"))
	revisar("Asignar María → Depto-4B", asignar(d, p, "1734567890", "Depto-4B"))
	revisar("Asignar María → Casa-99", asignar(d, p, "1734567890", "Casa-99"))
	revisar("Ana actualiza su contacto", d.ActualizarContacto("1712345678", "ana.torres@mail.ec", "0991112233"))

	err := d.CambiarContrasena("1712345678", "clave-equivocada", "nueva123")
	revisar("Ana cambia contraseña con clave errónea", err)
	if errors.Is(err, residentes.ErrContrasenaIncorrecta) {
		fmt.Println("    → se le pide volver a intentar")
	}
	revisar("Ana cambia contraseña (la inicial es su cédula)", d.CambiarContrasena("1712345678", "1712345678", "nueva123"))
	listar(d.ListarResidentes())
}

func demoFinanzas(l *finanzas.Libro, p *unidades.Padron) {
	titulo("3. Finanzas")
	revisar("Generar alícuotas de diciembre ($50)", l.GenerarAlicuotasMensuales(p.Codigos(), 2026, 12, 50))
	revisar("Generar diciembre otra vez", l.GenerarAlicuotasMensuales(p.Codigos(), 2026, 12, 50))

	idAna, err := l.ReportarPago("1712345678", "Casa-10", 50, "TRF-8841", "comprobantes/ana-dic.pdf")
	if revisar("Ana reporta su pago ("+idAna+")", err) {
		revisar("Administrador aprueba "+idAna, l.AprobarPago(idAna))
	}

	idMaria, err := l.ReportarPago("1734567890", "Depto-4B", 50, "TRF-9902", "comprobantes/maria-dic.pdf")
	if revisar("María reporta su pago ("+idMaria+")", err) {
		revisar("Administrador rechaza "+idMaria, l.RechazarPago(idMaria, "el monto no llegó a la cuenta"))
	}

	_, err = l.ReportarPago("1723456789", "Casa-12", -20, "TRF-1", "comprobantes/x.pdf")
	revisar("Luis reporta un pago de -20", err)

	err = l.AprobarPago(idAna)
	revisar("Aprobar "+idAna+" otra vez", err)
	if errors.Is(err, finanzas.ErrPagoYaRevisado) {
		fmt.Println("    → el pago ya estaba revisado; no se cuenta dos veces")
	}

	for _, codigo := range p.Codigos() {
		if estado, err := l.ConsultarEstadoCuenta(codigo); revisar("Estado de cuenta "+codigo, err) {
			fmt.Println("    ", estado)
		}
	}
	fmt.Println("  Al día:  ", l.ListarAlDia())
	fmt.Println("  En mora: ", l.ListarEnMora())
}

func demoReservas(ag *reservas.Agenda) {
	titulo("4. Reservas de áreas comunes")
	revisar("Crear Salón comunal (08:00-22:00)", ag.CrearArea("Salón comunal", "08:00", "22:00"))
	revisar("Crear Cancha (07:00-20:00)", ag.CrearArea("Cancha", "07:00", "20:00"))
	revisar("Crear BBQ con horario al revés", ag.CrearArea("BBQ", "18:00", "09:00"))
	listar(ag.ListarAreas())

	idR, err := ag.Reservar("1712345678", "Casa-10", "Salón comunal", "2026-12-20", "10:00", "12:00")
	revisar("Ana reserva el salón 10:00-12:00 ("+idR+")", err)

	_, err = ag.Reservar("1712345678", "Casa-10", "Salón comunal", "2026-12-20", "11:00", "13:00")
	revisar("Otra reserva del salón 11:00-13:00", err)

	_, err = ag.Reservar("1712345678", "Casa-10", "Salón comunal", "2026-12-20", "21:00", "23:00")
	revisar("Reserva del salón 21:00-23:00", err)

	_, err = ag.Reservar("1723456789", "Casa-12", "Cancha", "2026-12-20", "16:00", "17:00")
	revisar("Luis (Casa-12) reserva la cancha", err)
	if errors.Is(err, reservas.ErrUnidadEnMora) {
		fmt.Println("    → se le indica que primero debe ponerse al día")
	}

	revisar("Cancelar "+idR+" por mantenimiento", ag.CancelarReserva(idR, "mantenimiento del piso"))
	_, err = ag.Reservar("1712345678", "Casa-10", "Salón comunal", "2026-12-20", "11:00", "13:00")
	revisar("Ana reserva 11:00-13:00 (el horario quedó libre)", err)
	listar(ag.ListarReservas())
}

func demoAccesos(g *accesos.Garita) string {
	titulo("5. Accesos y visitas")
	idV, err := g.PreautorizarVisita("1712345678", "Carlos Ruiz", "PBA-1234", "2026-12-20")
	revisar("Ana preautoriza a Carlos ("+idV+")", err)
	_, err = g.PreautorizarVisita("1712345678", "", "PBA-0000", "2026-12-20")
	revisar("Preautorizar visita sin nombre", err)
	fmt.Println("  Lista del guardia para el 2026-12-20:")
	listar(g.ListarVisitasDelDia("2026-12-20"))
	revisar("Guardia registra la salida antes del ingreso", g.RegistrarSalida(idV))
	revisar("Guardia registra el ingreso de "+idV, g.RegistrarIngreso(idV))
	revisar("Guardia registra la salida de "+idV, g.RegistrarSalida(idV))
	return idV
}

func demoPaqueteria(r *paqueteria.Recepcion) string {
	titulo("6. Paquetería")
	idP, err := r.RegistrarLlegada("Casa-10", "Servientrega", "Caja mediana")
	revisar("Guardia registra un paquete para Casa-10 ("+idP+")", err)
	if aviso, err := r.NotificarResidente(idP, "1712345678"); revisar("Notificar a Ana", err) {
		fmt.Println("    ", aviso)
	}
	fmt.Println("  Pendientes de Casa-10:")
	listar(r.ListarPendientesPorUnidad("Casa-10"))
	revisar("Ana retira "+idP, r.MarcarEntregado(idP))
	revisar("Entregar "+idP+" otra vez", r.MarcarEntregado(idP))
	return idP
}

func demoIncidencias(b *incidencias.Bandeja) {
	titulo("7. Incidencias")
	idT, err := b.CrearTicket("1723456789", "Fuga en el parqueadero", "Gotea el tubo junto al puesto 12", "")
	revisar("Luis reporta una fuga ("+idT+")", err)
	revisar("Pasar a En progreso sin responsable", b.ActualizarEstado(idT, incidencias.EstadoEnProgreso))
	revisar("Asignar a Mantenimiento Ríos", b.AsignarResponsable(idT, "Mantenimiento Ríos"))
	revisar("Saltar directo a Resuelto", b.ActualizarEstado(idT, incidencias.EstadoResuelto))
	revisar("Pasar a En progreso", b.ActualizarEstado(idT, incidencias.EstadoEnProgreso))
	revisar("Pasar a Resuelto", b.ActualizarEstado(idT, incidencias.EstadoResuelto))
	listar(b.ListarTickets(""))
}

func demoComunicados(c *comunicados.Cartelera) {
	titulo("8. Comunicados")
	id1, err := c.Publicar("Corte de agua", "El martes de 09:00 a 12:00 por limpieza de cisterna.", "Mantenimiento")
	revisar("Publicar corte de agua ("+id1+")", err)
	id2, err := c.Publicar("Asamblea general", "Sábado 19 a las 10:00 en el salón comunal.", "General")
	revisar("Publicar asamblea ("+id2+")", err)
	_, err = c.Publicar("", "Sin título", "General")
	revisar("Publicar sin título", err)
	revisar("Editar "+id1, c.Editar(id1, "Corte de agua (cambio de hora)", "El martes de 14:00 a 17:00."))
	revisar("Archivar "+id2, c.Archivar(id2))
	listar(c.ListarActivos())
}

func demoVotaciones(a *votaciones.Asamblea) {
	titulo("9. Votaciones")
	opciones := []string{"Sí", "No"}
	idE, err := a.CrearEncuesta("¿Pintar la fachada en enero?", opciones, "2026-12-31")
	revisar("Crear encuesta ("+idE+")", err)
	opciones[0] = "Tal vez" // no afecta a la encuesta: guardó su propia copia
	revisar("Casa-10 vota Sí", a.Votar(idE, "Casa-10", "Sí"))

	err = a.Votar(idE, "Casa-10", "No")
	revisar("Otro residente de Casa-10 vota No", err)
	if errors.Is(err, votaciones.ErrYaVoto) {
		fmt.Println("    → regla: un voto por unidad, no por persona")
	}
	revisar("Casa-12 vota Tal vez", a.Votar(idE, "Casa-12", "Tal vez"))
	revisar("Casa-12 vota No", a.Votar(idE, "Casa-12", "No"))
	revisar("Cerrar encuesta", a.CerrarEncuesta(idE))
	revisar("Depto-4B vota después del cierre", a.Votar(idE, "Depto-4B", "Sí"))
	if res, err := a.ConsultarResultados(idE); revisar("Consultar resultados", err) {
		fmt.Println("    ", res)
	}
}

// demoAvisos junta en un solo slice valores de tres tipos distintos.
// Es posible porque el slice es de la interfaz Notificable, no de un tipo concreto.
func demoAvisos(c *comunicados.Cartelera, r *paqueteria.Recepcion, g *accesos.Garita, idPaquete string, idVisita string) {
	titulo("10. Avisos para los residentes (interfaz Notificable)")
	var avisos []Notificable
	for _, com := range c.Activos() {
		avisos = append(avisos, com)
	}
	if p, err := r.ObtenerPaquete(idPaquete); err == nil {
		avisos = append(avisos, p)
	} else {
		revisar("Buscar paquete", err)
	}
	if v, err := g.ObtenerVisita(idVisita); err == nil {
		avisos = append(avisos, v)
	} else {
		revisar("Buscar visita", err)
	}
	enviarAvisos(avisos)
}
