# BarrioGest

Sistema de gestión para **conjuntos residenciales, condominios, urbanizaciones cerradas y barrios**.  
Centraliza administración, finanzas (alícuotas), reservas de áreas comunes y control de visitas en garita.

---

## Concepto clave: módulo ≠ paquete ≠ `go.mod`

| Concepto | Qué es | En BarrioGest |
|---|---|---|
| **Módulo del sistema** | Área funcional del negocio (finanzas, reservas…) | 9 módulos |
| **Paquete Go** | Carpeta de código que implementa ese módulo | una carpeta por módulo, ej. `finanzas/` |
| **Módulo de Go** | El proyecto completo: la carpeta con **un solo** `go.mod` | `barriogest` (este repositorio) |

Reglas:

- **Un solo `go.mod`** en todo el repo.
- **Un paquete por módulo del sistema** (mismo nombre que la carpeta, minúsculas, sin guiones bajos).
- `main.go` solo arranca; no concentra la lógica.
- Lo exportado empieza con **Mayúscula**; los campos de los structs van en minúscula (encapsulación).
- Evitar paquetes genéricos tipo `utils`.
- Los paquetes no deben importarse entre sí en ciclo.

---

## Objetivo general

Desarrollar un sistema de gestión centralizada para optimizar procesos administrativos, financieros y de seguridad en conjuntos residenciales, mejorando la comunicación entre la administración y los residentes.

### Objetivos específicos

1. Finanzas: registro y control de alícuotas y conciliación de pagos.
2. Reservas: áreas comunes con validación de disponibilidad.
3. Accesos: pre-autorización de visitas y confirmación en garita.

---

## Roles

| Rol | Quién | Alcance |
|---|---|---|
| Administrador | Directiva o administrador contratado | Control total |
| Residente | Propietario o inquilino | Perfil, pagos, reservas, visitas |
| Guardia | Seguridad en garita | Visitas del día, ingreso/salida |

---

## Alcance

### Sí hace

- Unidades y asignación de residentes
- Alícuotas mensuales y pagos con comprobante (manual)
- Reservas de áreas comunes con validación de horario
- Visitas pre-autorizadas + confirmación del guardia

### No incluye esta versión

- SRI / facturación electrónica
- Pasarela de pagos (tarjeta, Stripe, PayPal)
- Hardware (cámaras, plumas)
- App móvil nativa (luego: web responsive)

---

## Módulos del sistema (9)

1. Unidades  
2. Residentes  
3. Finanzas (alícuotas y pagos)  
4. Reservas de áreas comunes  
5. Accesos / visitas (garita)  
6. Paquetería  
7. Incidencias / mantenimiento  
8. Comunicados / cartelera  
9. Votaciones / encuestas  

SRI, pasarela y hardware están **fuera** de alcance.

---

## Árbol del repositorio

```text
barriogest/                      ← módulo de Go (un solo go.mod)
├── go.mod
├── README.md
├── main.go                      ← package main: conecta los módulos y ejecuta la demostración
├── unidades/unidades.go
├── residentes/residentes.go
├── finanzas/finanzas.go
├── reservas/reservas.go
├── accesos/accesos.go
├── paqueteria/paqueteria.go
├── incidencias/incidencias.go
├── comunicados/comunicados.go
└── votaciones/votaciones.go
```

---

## Structs por módulo

Cada módulo tiene una **entidad** (lo que se gestiona) y un **registro** que la guarda y ofrece las funcionalidades.
Las funciones del diseño inicial ahora son **métodos del registro**, con el mismo nombre.

| Paquete | Entidad y constructor | Registro y constructor | Estructura de datos |
|---|---|---|---|
| `unidades` | `Unidad` · `NewUnidad` | `Padron` · `NewPadron` | `map[string]*Unidad` (por código) |
| `residentes` | `Residente` · `NewResidente` | `Directorio` · `NewDirectorio` | `map[string]*Residente` (por cédula) |
| `finanzas` | `Alicuota`, `Pago` · `NewPago` | `Libro` · `NewLibro` | `[]Alicuota` + `map[string]*Pago` |
| `reservas` | `Area` · `NewArea`, `Reserva` | `Agenda` · `NewAgenda` | `map[string]*Area` + `[]*Reserva` |
| `accesos` | `Visita` · `NewVisita` | `Garita` · `NewGarita` | `map[string]*Visita` + `[]string` (orden) |
| `paqueteria` | `Paquete` · `NewPaquete` | `Recepcion` · `NewRecepcion` | `map[string]*Paquete` + `[]string` (orden) |
| `incidencias` | `Ticket` · `NewTicket` | `Bandeja` · `NewBandeja` | `map[string]*Ticket` + `[]string` (orden) |
| `comunicados` | `Comunicado` · `NewComunicado` | `Cartelera` · `NewCartelera` | `[]*Comunicado` |
| `votaciones` | `Encuesta` · `NewEncuesta` | `Asamblea` · `NewAsamblea` | `map[string]*Encuesta`; dentro, `[]string` (opciones) + `map[string]string` (votos) |

Interfaces:

| Interfaz | Dónde | Implementaciones | Uso polimórfico |
|---|---|---|---|
| `Notificable` (`Notificar() string`) | `main.go` | `comunicados.Comunicado`, `paqueteria.Paquete`, `accesos.Visita` | `enviarAvisos([]Notificable)` recorre los tres tipos en un mismo slice |
| `ConsultorMora` (`EstaEnMora(codigo string) bool`) | `reservas` | `*finanzas.Libro` | `Agenda.Reservar` bloquea a la unidad en mora sin conocer finanzas |

---

## Decisiones de diseño

### 1. Entidad + registro en cada paquete

Separé **qué es** cada cosa (la entidad, con sus reglas) de **dónde se guarda** (el registro).
Así la entidad valida sus propios datos y el registro solo busca, agrega y lista.

```go
// finanzas: el Pago sabe si puede aprobarse; el Libro solo lo busca.
func (l *Libro) AprobarPago(idPago string) error {
	p, err := l.buscarPago(idPago)
	if err != nil {
		return err
	}
	return p.Aprobar() // la regla "solo un pago Pendiente se revisa" vive en Pago
}
```

### 2. Constructores `NewX` que validan

Todo constructor devuelve `(*X, error)`: no puede existir una entidad con datos inválidos.
Para no repetir validaciones, el constructor **reutiliza los setters**:

```go
func NewUnidad(codigo, tipo, bloque string) (*Unidad, error) {
	...
	u := &Unidad{codigo: codigo}
	if err := u.SetTipo(tipo); err != nil { // la misma regla que al modificar
		return nil, err
	}
	...
}
```

Los registros (`NewPadron`, `NewLibro`…) inicializan sus maps con `make`, porque escribir en un map `nil` provoca *panic*.

### 3. Receptor de valor o puntero

- **Valor** cuando el método solo lee: getters (`Codigo()`, `Saldo`…), `Resumen()`, `Notificar()`.
  Ejemplo: `func (u Unidad) Resumen() string`.
- **Puntero** cuando el método modifica: setters y cambios de estado.
  Ejemplo: `func (p *Pago) Aprobar() error`. Con receptor de valor, `Aprobar` cambiaría una copia y el pago original seguiría *Pendiente*.
- Los **registros** siempre usan puntero (`func (p *Padron) CrearUnidad(...)`): agregan elementos y además así no se copia el map en cada llamada.

### 4. Slice o map

| Dato | Elección | Por qué |
|---|---|---|
| Unidades, residentes, pagos, áreas | **map** | Se buscan siempre por clave (código, cédula, id). Con un map la búsqueda es directa, sin recorrer todo. |
| Alícuotas | **slice** | Se agregan mes a mes; el orden cronológico importa y se recorren completas para calcular el saldo. |
| Reservas | **slice** | Para detectar choques hay que revisar todas las reservas del área de todos modos. |
| Comunicados | **slice** | El orden de publicación es lo que ve el residente, y son pocos. |
| Visitas, paquetes, tickets, encuestas | **map + slice de ids** | El map permite buscar por id (el guardia registra el ingreso de `V-001`); el slice `orden` conserva el orden de llegada, porque un map **no garantiza orden** al recorrerlo. |
| Votos de una encuesta | **map unidad → opción** | La clave es la unidad: comprobar si ya votó es una sola consulta «coma ok». |
| Opciones de una encuesta | **slice** | Los resultados se muestran en el orden en que se crearon las opciones. |

Cuando un listado sale de un map, las claves se ordenan con `sort.Strings` para que la salida sea siempre igual.

En `NewEncuesta` se guarda una **copia** de las opciones con `copy`: dos slices pueden compartir el mismo arreglo, y sin la copia, si quien llama modifica su slice, cambiaría la encuesta (se demuestra en `main.go`).

### 5. Encapsulación

- **Todos los campos están en minúscula**: desde otro paquete no se puede escribir `pago.estado = "Aprobado"` y saltarse la revisión.
- Getters al estilo Go, sin `Get`: `Codigo()`, `Estado()`, `Titulo()`.
- Setters con **receptor puntero que validan y devuelven `error`**: `SetTipo`, `SetBloque`, `SetEmail`, `SetTelefono`, `SetHorario`, `SetTitulo`, `SetEstado`…
- Algunos campos **no tienen setter a propósito**: el `codigo` de la unidad y la `cedula` del residente son la clave del registro; cambiarlos rompería las búsquedas.
- La `contrasena` del residente **no tiene getter**: solo se cambia con `CambiarContrasena`, que pide la actual.
- Los cambios de estado no son setters libres: `Pago` solo pasa de *Pendiente* a *Aprobado/Rechazado*, `Visita` sigue *Preautorizada → En conjunto → Salió* y `Ticket` sigue *Abierto → En progreso → Resuelto* (sin saltos ni retrocesos).
- Cuando un método cambia dos campos (`ModificarUnidad`, `ActualizarContacto`, `Editar`), valida sobre una **copia** y solo al final la guarda, para no dejar la entidad a medio modificar si el segundo dato es inválido.

### 6. Manejo de errores

- Toda operación que puede fallar devuelve `error` como último valor; `nil` significa que salió bien.
- Cada paquete declara **errores con nombre** (`ErrUnidadNoExiste`, `ErrUnidadEnMora`, `ErrYaVoto`…) y los envuelve con `%w` para agregar datos sin perder el error original:

```go
return "", fmt.Errorf("%s: %w", codigoUnidad, ErrUnidadEnMora)
```

- En `main.go` ningún error se descarta: todos pasan por `revisar(...)`, y en los casos importantes se decide qué hacer con `errors.Is`:

```go
if errors.Is(err, reservas.ErrUnidadEnMora) {
	fmt.Println("    → se le indica que primero debe ponerse al día")
}
```

- `errors.New` para mensajes fijos y `fmt.Errorf` cuando el mensaje lleva datos (`"monto inválido: %.2f"`).

### 7. Interfaces

- **`Notificable`**: comunicados, paquetes y visitas generan avisos distintos, pero el que los envía no necesita saber de qué tipo es cada uno. Se definió en `main.go`, que es quien la usa, y cada tipo la cumple solo con tener `Notificar() string`. Si mañana se envían por correo, solo cambia `enviarAvisos`.
- **`ConsultorMora`**: la regla "no reserva quien está en mora" necesita datos de finanzas. En lugar de que `reservas` importe `finanzas`, pide una interfaz con el único método que necesita. En `main.go` se le pasa el `*finanzas.Libro`:

```go
agenda := reservas.NewAgenda(libro) // *finanzas.Libro cumple reservas.ConsultorMora
```

### 8. Los paquetes no se importan entre sí

Cada paquete solo usa la biblioteca estándar (`errors`, `fmt`, `strings`, `sort`, `time`). **No hay paquetes de terceros.**
Cuando un módulo necesita datos de otro, `main.go` los conecta:

- `GenerarAlicuotasMensuales` recibe los códigos con `padron.Codigos()`.
- `asignar(...)` en `main.go` comprueba en el padrón que la unidad exista antes de llamar a `AsignarAUnidad`.
- `reservas` consulta la mora a través de la interfaz `ConsultorMora`.

### 9. Cambios respecto al diseño inicial

| Función | Antes | Ahora | Motivo |
|---|---|---|---|
| Todas | funciones sueltas | métodos del registro de cada paquete | los datos viven en el registro, no en variables globales |
| `ObtenerUnidad`, `ObtenerPerfil`, `ObtenerTicket`, `ObtenerComunicado` | `(string, error)` | `(*Entidad, error)` | quien llama usa los getters de la entidad |
| `ReportarPago`, `PreautorizarVisita`, `Reservar` | `error` | `(string, error)` | devuelven el id para poder aprobar, registrar ingreso o cancelar después |
| `GenerarAlicuotasMensuales` | `(anio, mes, monto)` | `(codigos, anio, mes, monto)` | recibe las unidades sin importar el paquete `unidades` |
| `Reservar` | sin unidad | con `codigoUnidad` | la mora es de la unidad, no de la persona |
| `NotificarResidente` | `error` | `(string, error)` | devuelve el aviso generado |

Se agregaron algunos métodos de apoyo: `Padron.Codigos`, `Libro.EstaEnMora`, `Agenda.ListarReservas`, `Garita.ObtenerVisita`, `Recepcion.ObtenerPaquete`, `Cartelera.Activos` y `Asamblea.ObtenerEncuesta`.

---

## Cómo compilar y ejecutar

```bash
go build ./...
go vet ./...
go run .
```

`go run .` ejecuta un recorrido de demostración de los nueve módulos: muestra cada operación con `[OK]` o `[ERROR]` (los errores son casos inválidos a propósito, para mostrar que el sistema los detecta) y termina enviando los avisos a través de la interfaz `Notificable`.
