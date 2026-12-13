
package api

import (
	"encoding/json"
	"net/http"

	"sistema-gestion-ecommerce/inventario"
)

// GET: consultar movimientos de inventario
func ObtenerInventarioAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	respuesta := map[string]interface{}{
		"mensaje":    "Inventario obtenido correctamente",
		"total":      inventario.ObtenerTotalMovimientos(),
		"movimientos": inventario.ObtenerMovimientos(),
	}

	json.NewEncoder(w).Encode(respuesta)
}

// POST: registrar entrada o salida de inventario
func RegistrarInventarioAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	var datos struct {
		Producto string `json:"producto"`
		Tipo     string `json:"tipo"`
		Cantidad int    `json:"cantidad"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		http.Error(w, "JSON invalido", http.StatusBadRequest)
		return
	}

	movimiento, err := inventario.RegistrarMovimientoWeb(
		datos.Producto,
		datos.Tipo,
		datos.Cantidad,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"mensaje":    "Movimiento registrado correctamente",
		"movimiento": movimiento,
	})
}
