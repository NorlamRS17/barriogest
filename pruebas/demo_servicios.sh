#!/usr/bin/env bash
# Recorre los servicios de BarrioGest con curl, en el orden en que los usaría el conjunto.
# Antes, en otra terminal: go run .
# Ejecutar (Git Bash): bash pruebas/demo_servicios.sh

URL="${URL:-http://localhost:8080}"

paso() {
  echo
  echo "=== $1 ==="
  echo "$2 $3"
  if [ -n "$4" ]; then echo "  enviado: $4"; fi
  # El JSON se envía por la entrada estándar (@-): en Windows, pasarlo como argumento
  # de curl daña las tildes (ó, í) porque la consola lo convierte a otra codificación.
  if [ -n "$4" ]; then
    printf '%s' "$4" | curl -s -X "$2" "$URL$3" -H "Content-Type: application/json" --data-binary @- -w "\n  -> HTTP %{http_code}\n"
  else
    curl -s -X "$2" "$URL$3" -w "\n  -> HTTP %{http_code}\n"
  fi
}

paso "0. Servicios disponibles" GET /

paso "1. Registrar unidades" POST /unidades '{"codigo":"Casa-10","tipo":"Casa","bloque":"A"}'
paso "1b. Otra unidad" POST /unidades '{"codigo":"Casa-12","tipo":"Casa","bloque":"A"}'
paso "1c. Unidad repetida (error 409)" POST /unidades '{"codigo":"Casa-10","tipo":"Casa","bloque":"A"}'
paso "1d. Tipo inválido (error 400)" POST /unidades '{"codigo":"Of-1","tipo":"Oficina","bloque":"C"}'

paso "2. Listar unidades" GET /unidades

paso "3. Registrar residentes" POST /residentes '{"nombre":"Ana Torres","cedula":"1712345678","email":"ana@mail.ec","telefono":"0991234567","codigoUnidad":"Casa-10"}'
paso "3b. Otro residente" POST /residentes '{"nombre":"Luis Vera","cedula":"1723456789","email":"luis@mail.ec","telefono":"0987654321","codigoUnidad":"Casa-12"}'
paso "3c. Unidad que no existe (error 404)" POST /residentes '{"nombre":"María Paz","cedula":"1734567890","email":"maria@mail.ec","telefono":"0976543210","codigoUnidad":"Casa-99"}'

paso "4. Generar alícuotas de diciembre" POST /alicuotas '{"anio":2026,"mes":12,"monto":50}'
paso "4b. Cobrar diciembre otra vez (error 409)" POST /alicuotas '{"anio":2026,"mes":12,"monto":50}'

paso "5. Ana reporta su pago" POST /pagos '{"cedula":"1712345678","codigoUnidad":"Casa-10","monto":50,"referencia":"TRF-8841","comprobante":"ana-dic.pdf"}'
paso "6. El administrador aprueba P-001" PUT /pagos/P-001/aprobar
paso "6b. Aprobar P-001 otra vez (error 409)" PUT /pagos/P-001/aprobar

paso "7. Estado de cuenta de Casa-10 (al día)" GET /unidades/Casa-10/estado-cuenta
paso "7b. Estado de cuenta de Casa-12 (en mora)" GET /unidades/Casa-12/estado-cuenta

paso "8. Crear un área común" POST /areas '{"nombre":"Salón comunal","horaInicio":"08:00","horaFin":"22:00"}'

paso "9. Ana reserva el salón" POST /reservas '{"cedula":"1712345678","codigoUnidad":"Casa-10","area":"Salón comunal","fecha":"2026-12-20","horaInicio":"10:00","horaFin":"12:00"}'
paso "9b. Horario que se cruza (error 409)" POST /reservas '{"cedula":"1712345678","codigoUnidad":"Casa-10","area":"Salón comunal","fecha":"2026-12-20","horaInicio":"11:00","horaFin":"13:00"}'
paso "9c. Luis está en mora (error 409)" POST /reservas '{"cedula":"1723456789","codigoUnidad":"Casa-12","area":"Salón comunal","fecha":"2026-12-20","horaInicio":"16:00","horaFin":"17:00"}'

paso "10. Crear una encuesta" POST /encuestas '{"titulo":"¿Pintar la fachada en enero?","opciones":["Sí","No"],"fechaCierre":"2026-12-31"}'

paso "11. Casa-10 vota" POST /encuestas/E-001/votos '{"codigoUnidad":"Casa-10","opcion":"Sí"}'
paso "11b. Casa-12 vota" POST /encuestas/E-001/votos '{"codigoUnidad":"Casa-12","opcion":"No"}'
paso "11c. Casa-10 vota otra vez (error 409)" POST /encuestas/E-001/votos '{"codigoUnidad":"Casa-10","opcion":"No"}'

paso "12. Resultados de la encuesta" GET /encuestas/E-001/resultados
