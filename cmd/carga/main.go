// carga envía muchas solicitudes simultáneas a un servidor BarrioGest encendido,
// para demostrar que atiende la concurrencia sin corromper los datos.
//
// Uso (con el servidor corriendo en otra terminal: go run .):
//
//	go run ./cmd/carga
//	go run ./cmd/carga -n 500 -url http://localhost:8080
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"sync"
	"time"
)

// cliente reutiliza las conexiones TCP. Con el cliente por defecto solo se guardan 2 conexiones
// libres por servidor: con cientos de solicitudes a la vez se abren cientos de conexiones nuevas
// y Windows rechaza las que no caben en su cola ("connection refused"), antes de llegar al servidor.
var cliente = &http.Client{
	Timeout:   10 * time.Second,
	Transport: &http.Transport{MaxIdleConnsPerHost: 100, MaxConnsPerHost: 100},
}

func main() {
	url := flag.String("url", "http://localhost:8080", "dirección del servidor")
	n := flag.Int("n", 200, "cantidad de solicitudes simultáneas")
	flag.Parse()

	// Prefijo único por ejecución: así se puede correr varias veces contra el mismo servidor.
	prefijo := fmt.Sprintf("C%d", time.Now().UnixNano()%10000000)

	fmt.Printf("Prueba 1: %d solicitudes POST /unidades al mismo tiempo\n", *n)
	inicio := time.Now()
	codigos := lanzar(*n, func(i int) int {
		return enviar(*url+"/unidades", fmt.Sprintf(`{"codigo":"%s-%d","tipo":"Casa","bloque":"Carga"}`, prefijo, i))
	})
	fmt.Printf("  terminó en %v → %s\n", time.Since(inicio).Round(time.Millisecond), resumen(codigos))
	fmt.Printf("  unidades con el prefijo %s en el servidor: %d (se esperaban %d)\n\n", prefijo, contarUnidades(*url, prefijo), *n)

	// Preparación de la prueba 2: una unidad al día, un residente y un área.
	unidad := prefijo + "-0"
	cedula := fmt.Sprintf("09%08d", time.Now().UnixNano()%100000000)
	enviar(*url+"/residentes", fmt.Sprintf(
		`{"nombre":"Residente de prueba","cedula":"%s","email":"carga@mail.ec","telefono":"0990000000","codigoUnidad":"%s"}`, cedula, unidad))
	area := "Cancha " + prefijo
	enviar(*url+"/areas", fmt.Sprintf(`{"nombre":"%s","horaInicio":"07:00","horaFin":"20:00"}`, area))

	fmt.Printf("Prueba 2: %d solicitudes reservan el MISMO horario al mismo tiempo\n", *n)
	codigos = lanzar(*n, func(int) int {
		return enviar(*url+"/reservas", fmt.Sprintf(
			`{"cedula":"%s","codigoUnidad":"%s","area":"%s","fecha":"2026-12-31","horaInicio":"10:00","horaFin":"12:00"}`,
			cedula, unidad, area))
	})
	fmt.Printf("  → %s\n", resumen(codigos))
	if codigos[201] == 1 && codigos[409] == *n-1 {
		fmt.Println("  Correcto: solo una reserva quedó registrada; las demás recibieron 409 (choque de horario).")
	} else {
		fmt.Println("  ATENCIÓN: se esperaba exactamente 1 reserva creada.")
		os.Exit(1)
	}
}

// lanzar ejecuta f n veces, cada una en su propia goroutine, y cuenta los códigos HTTP.
func lanzar(n int, f func(i int) int) map[int]int {
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		codigos = make(map[int]int)
	)
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := f(i)
			mu.Lock() // el map de códigos también es compartido entre goroutines
			codigos[c]++
			mu.Unlock()
		}()
	}
	wg.Wait()
	return codigos
}

// enviar hace un POST con JSON y devuelve el código de estado (0 si no hubo conexión).
func enviar(url, cuerpo string) int {
	resp, err := cliente.Post(url, "application/json", bytes.NewBufferString(cuerpo))
	if err != nil {
		fmt.Fprintln(os.Stderr, "  error de conexión:", err)
		return 0
	}
	resp.Body.Close()
	return resp.StatusCode
}

func contarUnidades(url, prefijo string) int {
	resp, err := cliente.Get(url + "/unidades")
	if err != nil {
		return -1
	}
	defer resp.Body.Close()
	var lista []struct {
		Codigo string `json:"codigo"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&lista); err != nil {
		return -1
	}
	total := 0
	for _, u := range lista {
		if len(u.Codigo) > len(prefijo) && u.Codigo[:len(prefijo)+1] == prefijo+"-" {
			total++
		}
	}
	return total
}

func resumen(codigos map[int]int) string {
	s := ""
	for _, c := range []int{201, 400, 404, 409, 0} {
		if codigos[c] > 0 {
			s += fmt.Sprintf("%d×%d  ", codigos[c], c)
		}
	}
	return s
}
