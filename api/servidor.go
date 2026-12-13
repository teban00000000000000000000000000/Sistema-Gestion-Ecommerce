
package api

import (
	"fmt"
	"log"
	"net/http"
)

func IniciarServidor() {
	mux := http.NewServeMux()

	// SERVICIO 1: Estado del servidor
	mux.HandleFunc("/api/estado", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"mensaje":"Servidor E-Commerce funcionando correctamente","estado":"Activo"}`)
	})

	// SERVICIOS 2 Y 3: Usuarios
	mux.HandleFunc("/api/usuarios", ObtenerUsuariosAPI)
	mux.HandleFunc("/api/usuarios/registrar", RegistrarUsuarioAPI)

	// SERVICIOS 4 Y 5: Productos
	mux.HandleFunc("/api/productos", ObtenerProductosAPI)
	mux.HandleFunc("/api/productos/registrar", RegistrarProductoAPI)

	// SERVICIOS 6 Y 7: Inventario
	mux.HandleFunc("/api/inventario", ObtenerInventarioAPI)
	mux.HandleFunc("/api/inventario/registrar", RegistrarInventarioAPI)

	// SERVICIOS 8 Y 9: Carrito
	mux.HandleFunc("/api/carrito", ObtenerCarritoAPI)
	mux.HandleFunc("/api/carrito/agregar", AgregarCarritoAPI)

	// SERVICIOS 10 Y 11: Pedidos
	mux.HandleFunc("/api/pedidos", ObtenerPedidosAPI)
	mux.HandleFunc("/api/pedidos/registrar", RegistrarPedidoAPI)

	fmt.Println("======================================")
	fmt.Println("       SERVIDOR WEB E-COMMERCE")
	fmt.Println("======================================")
	fmt.Println("Servidor: http://localhost:8090")
	fmt.Println("--------------------------------------")
	fmt.Println("GET  /api/estado")
	fmt.Println("GET  /api/usuarios")
	fmt.Println("POST /api/usuarios/registrar")
	fmt.Println("GET  /api/productos")
	fmt.Println("POST /api/productos/registrar")
	fmt.Println("GET  /api/inventario")
	fmt.Println("POST /api/inventario/registrar")
	fmt.Println("GET  /api/carrito")
	fmt.Println("POST /api/carrito/agregar")
	fmt.Println("GET  /api/pedidos")
	fmt.Println("POST /api/pedidos/registrar")
	fmt.Println("======================================")

	err := http.ListenAndServe(":8090", mux)
	if err != nil {
		log.Println("Error al iniciar el servidor:", err)
	}
}
