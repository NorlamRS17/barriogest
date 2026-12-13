# BarrioGest

Sistema de gestión para **conjuntos residenciales, condominios, urbanizaciones cerradas y barrios**.  
Centraliza administración, finanzas (alícuotas), reservas de áreas comunes y control de visitas en garita.  
Esta versión lo expone como **aplicación web**: servicios que reciben y responden **JSON**.

| | |
|---|---|
| **Autor** | Marlon Ivan Pacheco Granizo |
| **Asignatura** | Programación Orientada a Objetos (Go) |
| **Universidad** | Universidad Internacional del Ecuador (UIDE) |
| **Entrega** | Generación de Servicios Web del Sistema |
| **Fecha** | 13 de diciembre de 2026 |

---

## Inicio rápido

```bash
go run .                         # servidor en http://localhost:8080
bash pruebas/demo_servicios.sh   # (otra terminal, Git Bash) recorre todos los servicios
go run ./cmd/carga               # (otra terminal) 200 solicitudes simultáneas
go test ./...                    # pruebas unitarias, de servicios, de aceptación y de concurrencia
go run . -demo                   # recorrido por consola del avance anterior
```

Para probar los servicios desde Postman, importa `pruebas/BarrioGest.postman_collection.json` y ejecuta las solicitudes en orden.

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

## Servicios web

El servidor (`go run .`) escucha en `http://localhost:8080`. Todos los cuerpos y respuestas son JSON.
Los errores responden siempre `{"error": "mensaje"}` con el código HTTP que corresponde.

| # | Servicio | Qué hace | Respuesta correcta | Errores posibles |
|---|---|---|---|---|
| 1 | `POST /unidades` | Registra una casa o departamento | 201 | 400 tipo inválido · 409 código repetido |
| 2 | `GET /unidades` | Lista las unidades ordenadas por código | 200 | — |
| 3 | `POST /residentes` | Registra un residente y lo asigna a su unidad | 201 | 400 cédula inválida · 404 unidad inexistente · 409 cédula repetida |
| 4 | `POST /alicuotas` | Cobra un mes a todas las unidades del padrón | 201 | 400 mes o monto inválido · 409 mes ya cobrado |
| 5 | `POST /pagos` | El residente reporta un pago (queda *Pendiente*) | 201 | 400 monto inválido o unidad ajena · 404 residente inexistente |
| 6 | `PUT /pagos/{id}/aprobar` | El administrador aprueba el pago | 200 | 404 pago inexistente · 409 ya revisado |
| 7 | `GET /unidades/{codigo}/estado-cuenta` | Saldo de la unidad y si está en mora | 200 | 404 unidad inexistente o sin alícuotas |
| 8 | `POST /areas` | Crea un área común con su horario | 201 | 400 horario inválido · 409 área repetida |
| 9 | `POST /reservas` | Reserva un área | 201 | 400 fuera de horario · 404 área o residente inexistente · 409 choque de horario o unidad en mora |
| 10 | `POST /encuestas` | Crea una encuesta | 201 | 400 menos de dos opciones |
| 11 | `POST /encuestas/{id}/votos` | Registra un voto (uno por unidad) | 201 | 400 opción inválida · 404 encuesta inexistente · 409 ya votó o cerrada |
| 12 | `GET /encuestas/{id}/resultados` | Conteo de votos por opción | 200 | 404 encuesta inexistente |

`GET /` devuelve la lista de servicios.

### Por qué estos servicios

Cubren el recorrido completo del objetivo del sistema, en el orden en que ocurre en un conjunto real:
**registrar casas y residentes → cobrar la alícuota → reportar y aprobar pagos → consultar quién debe →
reservar áreas (solo quien está al día) → votar en asamblea.**
Son las funcionalidades de los tres objetivos específicos (finanzas, reservas, comunidad) y las que más
reglas de negocio combinan: la reserva, por ejemplo, consulta a la vez el directorio, el padrón y el libro.
Accesos, paquetería, incidencias y comunicados siguen funcionando en el código (`go run . -demo`),
pero no se expusieron todavía para mantener la entrega acotada.

### Ejemplo

```http
POST /pagos
{"cedula":"1712345678","codigoUnidad":"Casa-10","monto":50,"referencia":"TRF-8841","comprobante":"ana-dic.pdf"}

201 Created
{"id":"P-001","codigoUnidad":"Casa-10","monto":50,"estado":"Pendiente"}
```

```http
POST /reservas
{"cedula":"1723456789","codigoUnidad":"Casa-12","area":"Salón comunal","fecha":"2026-12-20","horaInicio":"16:00","horaFin":"17:00"}

409 Conflict
{"error":"Casa-12: la unidad está en mora y no puede reservar"}
```

---

## Diagrama de clases

```mermaid
classDiagram
    direction LR

    class Servidor {
        -mu sync.RWMutex
        +New() *Servidor
        +Rutas() http.Handler
    }
    class Padron {
        -unidades map[string]*Unidad
        +CrearUnidad(codigo, tipo, bloque) error
        +ObtenerUnidad(codigo) (*Unidad, error)
        +Codigos() []string
    }
    class Unidad {
        -codigo string
        -tipo string
        -bloque string
        +SetTipo(tipo) error
        +SetBloque(bloque) error
    }
    class Directorio {
        -residentes map[string]*Residente
        +CrearResidente(...) error
        +AsignarAUnidad(cedula, codigo) error
        +ObtenerPerfil(cedula) (*Residente, error)
    }
    class Residente {
        -cedula string
        -codigoUnidad string
        -contrasena string
        +SetEmail(email) error
        +CambiarContrasena(actual, nueva) error
    }
    class Libro {
        -alicuotas []Alicuota
        -pagos map[string]*Pago
        +GenerarAlicuotasMensuales(...) error
        +ReportarPago(...) (string, error)
        +AprobarPago(id) error
        +Saldo(codigo) (float64, error)
        +EstaEnMora(codigo) bool
    }
    class Alicuota {
        -codigoUnidad string
        -mes int
        -monto float64
    }
    class Pago {
        -estado string
        +Aprobar() error
        +Rechazar(motivo) error
    }
    class Agenda {
        -areas map[string]*Area
        -reservas []*Reserva
        -mora ConsultorMora
        +CrearArea(...) error
        +Reservar(...) (string, error)
    }
    class Area {
        -horaInicio string
        -horaFin string
        +SetHorario(inicio, fin) error
    }
    class Reserva {
        -estado string
    }
    class ConsultorMora {
        <<interface>>
        +EstaEnMora(codigoUnidad) bool
    }
    class Asamblea {
        -encuestas map[string]*Encuesta
        +CrearEncuesta(...) (string, error)
        +Votar(id, codigoUnidad, opcion) error
        +Resultados(id) ([]ResultadoOpcion, error)
    }
    class Encuesta {
        -opciones []string
        -votos map[string]string
    }

    Servidor --> Padron
    Servidor --> Directorio
    Servidor --> Libro
    Servidor --> Agenda
    Servidor --> Asamblea
    Padron "1" *-- "*" Unidad
    Directorio "1" *-- "*" Residente
    Libro "1" *-- "*" Alicuota
    Libro "1" *-- "*" Pago
    Agenda "1" *-- "*" Area
    Agenda "1" *-- "*" Reserva
    Asamblea "1" *-- "*" Encuesta
    Agenda --> ConsultorMora : consulta la mora
    Libro ..|> ConsultorMora : implementa
```

La segunda interfaz, `Notificable` (`demo.go`), la implementan `Comunicado`, `Paquete` y `Visita`,
y se usa en el recorrido por consola.

---

## Árbol del repositorio

```text
barriogest/                      ← módulo de Go (un solo go.mod)
├── go.mod
├── README.md
├── main.go                      ← arranca el servidor web (o la demo con -demo)
├── demo.go                      ← recorrido por consola de los nueve módulos
├── servidor/                    ← capa web: rutas, JSON, códigos HTTP y mutex
│   ├── servidor.go
│   ├── handlers.go
│   └── servidor_test.go         ← pruebas de servicios, aceptación y concurrencia
├── cmd/carga/main.go            ← cliente que envía cientos de solicitudes simultáneas
├── pruebas/
│   ├── demo_servicios.sh                  ← recorre los 12 servicios con curl
│   └── BarrioGest.postman_collection.json ← el mismo recorrido para importar en Postman
├── unidades/        (unidades.go, unidades_test.go)
├── residentes/      (residentes.go)
├── finanzas/        (finanzas.go, finanzas_test.go)
├── reservas/        (reservas.go, reservas_test.go)
├── votaciones/      (votaciones.go, votaciones_test.go)
├── accesos/  paqueteria/  incidencias/  comunicados/
└── .github/workflows/pruebas.yml ← go test -race en cada push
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
| `Notificable` (`Notificar() string`) | `demo.go` | `comunicados.Comunicado`, `paqueteria.Paquete`, `accesos.Visita` | `enviarAvisos([]Notificable)` recorre los tres tipos en un mismo slice |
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

En `NewEncuesta` se guarda una **copia** de las opciones con `copy`: dos slices pueden compartir el mismo arreglo, y sin la copia, si quien llama modifica su slice, cambiaría la encuesta (lo comprueba `TestOpcionesSeCopian`).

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

- En `demo.go` ningún error se descarta: todos pasan por `revisar(...)`, y en los casos importantes se decide qué hacer con `errors.Is`:

```go
if errors.Is(err, reservas.ErrUnidadEnMora) {
	fmt.Println("    → se le indica que primero debe ponerse al día")
}
```

- `errors.New` para mensajes fijos y `fmt.Errorf` cuando el mensaje lleva datos (`"monto inválido: %.2f"`).

### 7. Interfaces

- **`Notificable`**: comunicados, paquetes y visitas generan avisos distintos, pero el que los envía no necesita saber de qué tipo es cada uno. Se definió en `demo.go`, que es quien la usa, y cada tipo la cumple solo con tener `Notificar() string`. Si mañana se envían por correo, solo cambia `enviarAvisos`.
- **`ConsultorMora`**: la regla "no reserva quien está en mora" necesita datos de finanzas. En lugar de que `reservas` importe `finanzas`, pide una interfaz con el único método que necesita. Al crear la agenda (en `demo.go` y en `servidor.New`) se le pasa el `*finanzas.Libro`:

```go
agenda := reservas.NewAgenda(libro) // *finanzas.Libro cumple reservas.ConsultorMora
```

### 8. Los paquetes no se importan entre sí

Cada paquete solo usa la biblioteca estándar (`errors`, `fmt`, `strings`, `sort`, `time`; y en la capa web `net/http`, `encoding/json` y `sync`). **No hay paquetes de terceros.**
Los módulos de negocio no se importan entre sí; solo `servidor` (y `main`) importa varios de ellos.
Cuando un módulo necesita datos de otro, quien los conecta es `demo.go` (consola) o el paquete `servidor` (web):

- `GenerarAlicuotasMensuales` recibe los códigos con `padron.Codigos()`.
- `asignar(...)` en `demo.go` y `crearResidente` en el servidor comprueban en el padrón que la unidad exista antes de llamar a `AsignarAUnidad`.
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
Para la aplicación web se agregaron `Libro.ObtenerPago`, `Libro.Saldo` (el saldo como número) y `Asamblea.Resultados` (el conteo como datos y no como texto).

### 10. La capa web es un paquete aparte (`servidor`)

Los módulos de negocio **no saben que existe HTTP**: siguen devolviendo valores y errores.
El paquete `servidor` solo traduce:

1. lee el JSON de la solicitud (`encoding/json`, rechazando campos desconocidos);
2. llama al método del módulo;
3. convierte el resultado en JSON, o el error en un código HTTP.

La traducción de errores usa `errors.Is`, gracias a que los módulos envuelven sus errores con `%w`:
"no existe" → **404**, "choca con el estado actual" (duplicado, en mora, ya votó, choque de horario) → **409**,
cualquier otro dato inválido → **400**.

Las entidades tienen sus campos en minúscula, y `encoding/json` solo ve campos exportados. Por eso cada respuesta
se arma con los getters y se copia a un struct de salida con etiquetas `json:"..."`. Así la API decide qué se muestra:
la contraseña del residente nunca aparece en una respuesta (lo comprueba una prueba).

### 11. Concurrencia: un `sync.RWMutex` en el servidor

`net/http` atiende **cada solicitud en su propia goroutine**. Los registros guardan maps y slices que no son seguros
para el acceso simultáneo: escribir en un map desde dos goroutines a la vez detiene el programa.
Por eso el `Servidor` tiene un `sync.RWMutex`:

- `Lock` (exclusivo) en los servicios que modifican: crear, pagar, aprobar, reservar, votar.
- `RLock` (compartido) en las consultas: varios `GET` pueden ejecutarse a la vez.

**Por qué un solo mutex y no uno por registro:** varias operaciones tocan más de un registro a la vez (una reserva consulta
el directorio, el padrón y el libro). Con un mutex por registro habría que tomar varios en el mismo orden siempre,
con riesgo de bloqueo mutuo. Un solo mutex es más simple y, para el tamaño de un conjunto residencial, suficiente.

**Por qué revisar y guardar dentro del mismo `Lock`:** si "¿está libre el horario?" y "guardar la reserva" fueran
pasos separados, dos solicitudes podrían ver el horario libre al mismo tiempo y quedar las dos reservadas.
Dentro del mismo `Lock`, la segunda espera, ve la primera reserva y recibe 409.

Se descartó usar canales: el estado es un conjunto de maps que muchas operaciones consultan y modifican;
un mutex alrededor de ellos es la solución directa.

---

## Pruebas

```bash
go test ./...          # 22 pruebas (44 con subcasos), todas en verde
go test -v ./servidor  # ver cada caso de los servicios
go test -race ./...    # detector de carreras (en Windows necesita gcc; se ejecuta en GitHub Actions)
```

| Tipo | Archivo | Qué prueba |
|---|---|---|
| Unitarias | `unidades_test.go`, `finanzas_test.go`, `reservas_test.go`, `votaciones_test.go` | Reglas de cada módulo: duplicados, saldo solo con pagos aprobados, choques de horario, un voto por unidad, la copia de las opciones… |
| Unitaria con interfaz | `reservas_test.go` | `moraFalsa` cumple `ConsultorMora`: reservas se prueba **sin** finanzas |
| De servicios (`httptest`) | `servidor/servidor_test.go` | Cada servicio con casos válidos e inválidos y su código HTTP (201, 400, 404, 409) |
| Aceptación | `servidor/servidor_test.go` | Pasos de un usuario (ver abajo) |
| Concurrencia | `servidor/servidor_test.go`, `cmd/carga` | 200 altas simultáneas; 50 reservas simultáneas del mismo horario; 100 solicitudes reales por la red |

### Escenarios de aceptación

1. **Crear y consultar:** el administrador registra `Depto-4B` y luego la ve en `GET /unidades`.
2. **Residente al día reserva:** Ana paga, el administrador aprueba, su estado de cuenta queda en $0 y reserva el salón (201).
3. **Residente en mora no reserva:** Luis debe $50; al reservar recibe 409 con el mensaje de mora.

### Errores encontrados y cómo se corrigieron

| Problema | Cómo apareció | Corrección |
|---|---|---|
| `fatal error: concurrent map writes` | Se quitó el mutex en una copia del proyecto y se corrió `TestConcurrenciaCrearUnidades`: el programa se detuvo | `sync.RWMutex` en el `Servidor`, con `Lock` en toda operación que escribe |
| Las tildes llegaban dañadas (`Sal�n`) | En el script de demo, `curl` en Windows recibía el JSON como argumento y lo convertía a otra codificación | El script envía el JSON por la entrada estándar (`--data-binary @-`) |
| 85 de 300 solicitudes con "connection refused" | La primera versión del cliente de carga abría una conexión TCP nueva por solicitud; Windows rechazó las que no cabían en su cola | El cliente reutiliza conexiones (`http.Transport` con `MaxIdleConnsPerHost`) |
| La segunda ejecución de la carga daba 300×409 | El prefijo de los códigos usaba segundos y se repetía | Prefijo con nanosegundos |
| `go test -race` no corre en esta máquina | Windows necesita un compilador de C para el detector de carreras | Se ejecuta en GitHub Actions (`.github/workflows/pruebas.yml`) |

### Limitaciones

- **Los datos viven en memoria:** al detener el servidor se pierden. El siguiente paso sería una base de datos.
- **Un solo mutex** serializa todas las escrituras. Es suficiente para un conjunto residencial, pero con mucha carga convendría separar el estado.
- **No hay autenticación:** cualquiera puede llamar a `PUT /pagos/{id}/aprobar`. Los roles (administrador, residente, guardia) están en el diseño, pero no en la API.
- **Una carrera no siempre se ve:** sin el mutex, la prueba de reservas simultáneas a veces pasa igual. Por eso hace falta `-race` además de las pruebas.
- Accesos, paquetería, incidencias y comunicados aún no tienen servicios web.

---

## Cómo compilar y ejecutar

```bash
go build ./...
go vet ./...
go run .                 # servidor web en http://localhost:8080
go run . -addr :9090     # en otro puerto
go run . -demo           # recorrido por consola de los nueve módulos (avance anterior)
```

Con el servidor encendido, en otra terminal:

```bash
bash pruebas/demo_servicios.sh     # recorre los 12 servicios, con casos válidos y de error
go run ./cmd/carga                 # 200 solicitudes simultáneas
go run ./cmd/carga -n 500          # o las que quieras
```

En Postman: **Import** → `pruebas/BarrioGest.postman_collection.json`. Las solicitudes están numeradas en el orden en que deben enviarse (de la 0 a la 12, con los casos de error marcados con su código).

`go run . -demo` muestra cada operación de los nueve módulos con `[OK]` o `[ERROR]` (los errores son casos inválidos a propósito) y termina enviando los avisos a través de la interfaz `Notificable`.
