
package api

import (
	"encoding/json"
	"net/http"

	"sistema-gestion-ecommerce/carrito"
)

// GET: consultar productos del carrito
func ObtenerCarritoAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	respuesta := map[string]interface{}{
		"mensaje":  "Carrito obtenido correctamente",
		"total":    carrito.ObtenerTotalCarrito(),
		"productos": carrito.ObtenerItems(),
	}

	json.NewEncoder(w).Encode(respuesta)
}

// POST: agregar productos al carrito
func AgregarCarritoAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	var datos struct {
		Producto string `json:"producto"`
		Cantidad int    `json:"cantidad"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		http.Error(w, "JSON invalido", http.StatusBadRequest)
		return
	}

	item, err := carrito.AgregarProductoWeb(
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
		"mensaje": "Producto agregado al carrito correctamente",
		"item":    item,
		"total":   carrito.ObtenerTotalCarrito(),
	})
}
