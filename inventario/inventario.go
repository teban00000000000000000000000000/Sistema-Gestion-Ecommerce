
package inventario

import (
	"bufio"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"sistema-gestion-ecommerce/almacenamiento"
	"sistema-gestion-ecommerce/productos"
)

type Movimiento struct {
	ID       int
	Producto string
	Tipo     string
	Cantidad int
}

var movimientos []Movimiento

func init() {
	err := almacenamiento.CargarJSON("datos/inventario.json", &movimientos)
	if err != nil {
		fmt.Println("Error al cargar inventario:", err)
	}
}

func GestionarInventario(lector *bufio.Reader) {
	for {
		fmt.Println("\n===== GESTION DE INVENTARIO =====")
		fmt.Println("1. Registrar entrada de productos")
		fmt.Println("2. Registrar salida de productos")
		fmt.Println("3. Mostrar movimientos")
		fmt.Println("0. Volver al menu principal")
		fmt.Print("Seleccione una opcion: ")

		entrada, _ := lector.ReadString('\n')
		opcion := strings.TrimSpace(entrada)

		switch opcion {
		case "1":
			registrarMovimiento(lector, "Entrada")
		case "2":
			registrarMovimiento(lector, "Salida")
		case "3":
			mostrarMovimientos()
		case "0":
			return
		default:
			fmt.Println("Opcion no valida.")
		}
	}
}

func registrarMovimiento(lector *bufio.Reader, tipo string) {
	fmt.Print("Ingrese el nombre del producto: ")
	nombre, _ := lector.ReadString('\n')

	fmt.Print("Ingrese la cantidad: ")
	texto, _ := lector.ReadString('\n')
	cantidad, err := strconv.Atoi(strings.TrimSpace(texto))

	if err != nil {
		fmt.Println("Ingrese una cantidad valida.")
		return
	}

	_, err = RegistrarMovimientoWeb(strings.TrimSpace(nombre), tipo, cantidad)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println(tipo, "registrada correctamente.")
	fmt.Println("Las existencias del producto se actualizaron.")
}

func mostrarMovimientos() {
	fmt.Println("\n===== MOVIMIENTOS DE INVENTARIO =====")

	if len(movimientos) == 0 {
		fmt.Println("No existen movimientos registrados.")
		return
	}

	for _, movimiento := range movimientos {
		fmt.Printf("\nID: %d\n", movimiento.ID)
		fmt.Printf("Producto: %s\n", movimiento.Producto)
		fmt.Printf("Tipo: %s\n", movimiento.Tipo)
		fmt.Printf("Cantidad: %d\n", movimiento.Cantidad)
	}
}

func ObtenerTotalMovimientos() int {
	return len(movimientos)
}

func ObtenerMovimientos() []Movimiento {
	return movimientos
}

// RegistrarMovimientoWeb permite registrar movimientos desde la API.
func RegistrarMovimientoWeb(nombre, tipo string, cantidad int) (Movimiento, error) {
	nombre = strings.TrimSpace(nombre)
	tipo = strings.ToLower(strings.TrimSpace(tipo))

	if nombre == "" {
		return Movimiento{}, errors.New("el nombre del producto es obligatorio")
	}

	if cantidad <= 0 {
		return Movimiento{}, errors.New("la cantidad debe ser mayor que cero")
	}

	if tipo != "entrada" && tipo != "salida" {
		return Movimiento{}, errors.New("el tipo debe ser Entrada o Salida")
	}

	tipoFinal := "Entrada"
	cambio := cantidad

	if tipo == "salida" {
		tipoFinal = "Salida"
		cambio = -cantidad
	}

	err := productos.ActualizarStock(nombre, cambio)
	if err != nil {
		return Movimiento{}, err
	}

	movimiento := Movimiento{
		ID:       len(movimientos) + 1,
		Producto: nombre,
		Tipo:     tipoFinal,
		Cantidad: cantidad,
	}

	movimientos = append(movimientos, movimiento)

	err = almacenamiento.GuardarJSON("datos/inventario.json", movimientos)
	if err != nil {
		movimientos = movimientos[:len(movimientos)-1]
		productos.ActualizarStock(nombre, -cambio)
		return Movimiento{}, err
	}

	return movimiento, nil
}
