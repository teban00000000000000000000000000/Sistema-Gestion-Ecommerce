
package api

import (
	"encoding/json"
	"net/http"

	"sistema-gestion-ecommerce/pedidos"
)

// GET: consultar todos los pedidos
func ObtenerPedidosAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	respuesta := map[string]interface{}{
		"mensaje": "Pedidos obtenidos correctamente",
		"total":   pedidos.ObtenerTotalPedidos(),
		"pedidos": pedidos.ObtenerPedidos(),
		"ventas":  pedidos.ObtenerTotalVentas(),
	}

	json.NewEncoder(w).Encode(respuesta)
}

// POST: registrar un pedido
func RegistrarPedidoAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	var datos struct {
		Cliente  string `json:"cliente"`
		Producto string `json:"producto"`
		Cantidad int    `json:"cantidad"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		http.Error(w, "JSON invalido", http.StatusBadRequest)
		return
	}

	pedido, err := pedidos.RegistrarPedidoWeb(
		datos.Cliente,
		datos.Producto,
		datos.Cantidad,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"mensaje": "Pedido registrado correctamente",
		"pedido":  pedido,
	})
}
