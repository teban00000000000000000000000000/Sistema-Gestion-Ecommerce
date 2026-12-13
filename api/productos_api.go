
package api

import (
	"encoding/json"
	"net/http"

	"sistema-gestion-ecommerce/productos"
)

// SERVICIO GET: consultar productos
func ObtenerProductosAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	respuesta := map[string]interface{}{
		"mensaje":   "Productos obtenidos correctamente",
		"total":     productos.ObtenerTotalProductos(),
		"productos": productos.ObtenerProductos(),
	}

	json.NewEncoder(w).Encode(respuesta)
}

// SERVICIO POST: registrar productos
func RegistrarProductoAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	var datos struct {
		Nombre   string  `json:"nombre"`
		Precio   float64 `json:"precio"`
		Cantidad int     `json:"cantidad"`
	}

	err := json.NewDecoder(r.Body).Decode(&datos)
	if err != nil {
		http.Error(w, "JSON invalido", http.StatusBadRequest)
		return
	}

	producto, err := productos.RegistrarProductoWeb(
		datos.Nombre,
		datos.Precio,
		datos.Cantidad,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	respuesta := map[string]interface{}{
		"mensaje":  "Producto registrado correctamente",
		"producto": producto,
	}

	json.NewEncoder(w).Encode(respuesta)
}
