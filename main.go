// BarrioGest: gestión de condominios, conjuntos residenciales y barrios.
//
// Por defecto arranca el servidor web (servicios que reciben y responden JSON):
//
//	go run .                 → servidor en http://localhost:8080
//	go run . -addr :9090     → otro puerto
//	go run . -demo           → recorrido de demostración por consola (segundo avance)
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"barriogest/servidor"
)

func main() {
	demo := flag.Bool("demo", false, "ejecuta el recorrido de demostración por consola")
	addr := flag.String("addr", ":8080", "dirección donde escucha el servidor")
	flag.Parse()

	if *demo {
		ejecutarDemo()
		return
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           servidor.New().Rutas(),
		ReadHeaderTimeout: 5 * time.Second, // evita que un cliente lento retenga la conexión
	}
	log.Printf("BarrioGest escuchando en http://localhost%s (Ctrl+C para detener)", *addr)
	log.Fatal(srv.ListenAndServe())
}
