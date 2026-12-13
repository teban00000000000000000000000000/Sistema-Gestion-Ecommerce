
package api

import (
	"encoding/json"
	"net/http"

	"sistema-gestion-ecommerce/usuarios"
)

// GET: consultar usuarios
func ObtenerUsuariosAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	respuesta := map[string]interface{}{
		"mensaje":  "Usuarios obtenidos correctamente",
		"total":    usuarios.ObtenerTotalUsuarios(),
		"usuarios": usuarios.ObtenerUsuarios(),
	}

	json.NewEncoder(w).Encode(respuesta)
}

// POST: registrar usuarios
func RegistrarUsuarioAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Metodo no permitido", http.StatusMethodNotAllowed)
		return
	}

	var datos struct {
		Nombre   string `json:"nombre"`
		Correo   string `json:"correo"`
		Telefono string `json:"telefono"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		http.Error(w, "JSON invalido", http.StatusBadRequest)
		return
	}

	usuario, err := usuarios.RegistrarUsuarioWeb(
		datos.Nombre,
		datos.Correo,
		datos.Telefono,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(map[string]interface{}{
		"mensaje": "Usuario registrado correctamente",
		"usuario": usuario,
	})
}
