package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// ProductoInfo define el comportamiento que debe ofrecer cualquier producto.
type ProductoInfo interface {
	MostrarDetalle() string
	CalcularSubtotal(cantidad int) (float64, error)
}

// Reportable permite obtener información resumida del sistema.
type Reportable interface {
	GenerarReporte() string
}

// Producto mantiene sus atributos privados para aplicar encapsulación.
type Producto struct {
	id       int
	nombre   string
	precio   float64
	stock    int
}

func NuevoProducto(id int, nombre string, precio float64, stock int) (*Producto, error) {
	if id <= 0 || strings.TrimSpace(nombre) == "" || precio <= 0 || stock < 0 {
		return nil, errors.New("datos de producto inválidos")
	}
	return &Producto{id: id, nombre: nombre, precio: precio, stock: stock}, nil
}

func (p *Producto) ID() int       { return p.id }
func (p *Producto) Nombre() string { return p.nombre }
func (p *Producto) Precio() float64 { return p.precio }
func (p *Producto) Stock() int     { return p.stock }

func (p *Producto) MostrarDetalle() string {
	return fmt.Sprintf("ID: %d | Producto: %s | Precio: $%.2f | Stock: %d", p.id, p.nombre, p.precio, p.stock)
}

func (p *Producto) CalcularSubtotal(cantidad int) (float64, error) {
	if cantidad <= 0 {
		return 0, errors.New("la cantidad debe ser mayor que cero")
	}
	return p.precio * float64(cantidad), nil
}

func (p *Producto) agregarStock(cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad a ingresar debe ser positiva")
	}
	p.stock += cantidad
	return nil
}

func (p *Producto) descontarStock(cantidad int) error {
	if cantidad <= 0 {
		return errors.New("la cantidad debe ser positiva")
	}
	if cantidad > p.stock {
		return fmt.Errorf("stock insuficiente: disponible %d, solicitado %d", p.stock, cantidad)
	}
	p.stock -= cantidad
	return nil
}

// Usuario también protege sus datos y los modifica mediante métodos.
type Usuario struct {
	id     int
	nombre string
	email  string
}

func NuevoUsuario(id int, nombre, email string) (*Usuario, error) {
	if id <= 0 || strings.TrimSpace(nombre) == "" || !strings.Contains(email, "@") {
		return nil, errors.New("datos de usuario inválidos")
	}
	return &Usuario{id: id, nombre: nombre, email: email}, nil
}

func (u *Usuario) Nombre() string { return u.nombre }

// ItemCarrito representa un producto y su cantidad dentro del carrito.
type ItemCarrito struct {
	ProductoID int
	Cantidad   int
}

// Carrito agrupa los productos seleccionados por un usuario.
type Carrito struct {
	usuarioID int
	items     []ItemCarrito
}

func NuevoCarrito(usuarioID int) *Carrito {
	return &Carrito{usuarioID: usuarioID, items: []ItemCarrito{}}
}

func (c *Carrito) Agregar(producto *Producto, cantidad int) error {
	if producto == nil {
		return errors.New("el producto no existe")
	}
	if cantidad <= 0 {
		return errors.New("la cantidad debe ser mayor que cero")
	}
	for i := range c.items {
		if c.items[i].ProductoID == producto.ID() {
			c.items[i].Cantidad += cantidad
			return nil
		}
	}
	c.items = append(c.items, ItemCarrito{ProductoID: producto.ID(), Cantidad: cantidad})
	return nil
}

// Pedido registra la compra confirmada.
type Pedido struct {
	ID        int       `json:"id"`
	UsuarioID int       `json:"usuario_id"`
	Total     float64   `json:"total"`
	Fecha     time.Time `json:"fecha"`
	Estado    string    `json:"estado"`
}

type GestorInventario interface {
	Ingresar(productoID, cantidad int) error
	Consultar(productoID int) (*Producto, error)
}

type Tienda struct {
	productos map[int]*Producto
	usuarios  map[int]*Usuario
	pedidos   []Pedido
	siguientePedido int
}

func NuevaTienda() *Tienda {
	return &Tienda{
		productos: make(map[int]*Producto),
		usuarios: make(map[int]*Usuario),
		pedidos: []Pedido{},
		siguientePedido: 1,
	}
}

func (t *Tienda) AgregarProducto(p *Producto) error {
	if p == nil {
		return errors.New("no se puede registrar un producto vacío")
	}
	if _, existe := t.productos[p.ID()]; existe {
		return fmt.Errorf("ya existe un producto con ID %d", p.ID())
	}
	t.productos[p.ID()] = p
	return nil
}

func (t *Tienda) AgregarUsuario(u *Usuario) error {
	if u == nil {
		return errors.New("no se puede registrar un usuario vacío")
	}
	t.usuarios[u.id] = u
	return nil
}

func (t *Tienda) Ingresar(productoID, cantidad int) error {
	p, err := t.Consultar(productoID)
	if err != nil { return err }
	return p.agregarStock(cantidad)
}

func (t *Tienda) Consultar(productoID int) (*Producto, error) {
	p, existe := t.productos[productoID]
	if !existe {
		return nil, fmt.Errorf("no existe el producto con ID %d", productoID)
	}
	return p, nil
}

func (t *Tienda) CrearPedido(usuarioID int, carrito *Carrito) (Pedido, error) {
	if _, existe := t.usuarios[usuarioID]; !existe {
		return Pedido{}, errors.New("el usuario no está registrado")
	}
	if carrito == nil || len(carrito.items) == 0 {
		return Pedido{}, errors.New("el carrito está vacío")
	}

	// Primero se validan todos los productos y existencias. Así se evita
	// descontar parcialmente el inventario si un artículo no está disponible.
	total := 0.0
	for _, item := range carrito.items {
		p, err := t.Consultar(item.ProductoID)
		if err != nil { return Pedido{}, err }
		if item.Cantidad <= 0 || item.Cantidad > p.Stock() {
			return Pedido{}, fmt.Errorf("cantidad no disponible para %s", p.Nombre())
		}
		subtotal, err := p.CalcularSubtotal(item.Cantidad)
		if err != nil { return Pedido{}, err }
		total += subtotal
	}
	for _, item := range carrito.items {
		p, _ := t.Consultar(item.ProductoID)
		if err := p.descontarStock(item.Cantidad); err != nil { return Pedido{}, err }
	}
	pedido := Pedido{
		ID: t.siguientePedido, UsuarioID: usuarioID, Total: total,
		Fecha: time.Now(), Estado: "Confirmado",
	}
	t.siguientePedido++
	t.pedidos = append(t.pedidos, pedido)
	return pedido, nil
}

func (t *Tienda) GenerarReporte() string {
	total := 0.0
	for _, p := range t.pedidos { total += p.Total }
	return fmt.Sprintf("REPORTE DE VENTAS\nPedidos registrados: %d\nVentas acumuladas: $%.2f", len(t.pedidos), total)
}

func (t *Tienda) listarProductos() {
	fmt.Println("\n--- PRODUCTOS ---")
	for _, p := range t.productos { fmt.Println(p.MostrarDetalle()) }
}

func (t *Tienda) guardarPedidos(ruta string) error {
	data, err := json.MarshalIndent(t.pedidos, "", "  ")
	if err != nil { return fmt.Errorf("no se pudo convertir pedidos a JSON: %w", err) }
	if err := os.WriteFile(ruta, data, 0644); err != nil {
		return fmt.Errorf("no se pudo guardar el archivo: %w", err)
	}
	return nil
}

func cargarPedidos(ruta string) ([]Pedido, error) {
	data, err := os.ReadFile(ruta)
	if err != nil {
		if os.IsNotExist(err) { return []Pedido{}, nil }
		return nil, fmt.Errorf("no se pudo leer el archivo: %w", err)
	}
	var pedidos []Pedido
	if err := json.Unmarshal(data, &pedidos); err != nil {
		return nil, fmt.Errorf("archivo de pedidos inválido: %w", err)
	}
	return pedidos, nil
}

func leerEntero(scanner *bufio.Scanner, mensaje string) (int, error) {
	fmt.Print(mensaje)
	if !scanner.Scan() { return 0, errors.New("no se pudo leer la entrada") }
	n, err := strconv.Atoi(strings.TrimSpace(scanner.Text()))
	if err != nil { return 0, errors.New("ingrese un número entero válido") }
	return n, nil
}

func main() {
	tienda := NuevaTienda()
	laptop, err := NuevoProducto(1, "Laptop", 500, 5)
	if err != nil { fmt.Println("Error:", err); return }
	usuario, err := NuevoUsuario(1, "Cliente Demo", "cliente@correo.com")
	if err != nil { fmt.Println("Error:", err); return }
	_ = tienda.AgregarProducto(laptop)
	_ = tienda.AgregarUsuario(usuario)

	pedidosGuardados, err := cargarPedidos("pedidos.json")
	if err != nil { fmt.Println("Aviso:", err) } else {
		tienda.pedidos = pedidosGuardados
		for _, p := range pedidosGuardados {
			if p.ID >= tienda.siguientePedido { tienda.siguientePedido = p.ID + 1 }
		}
	}

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Println("\n===== SISTEMA DE GESTIÓN DE E-COMMERCE =====")
		fmt.Println("1. Listar productos")
		fmt.Println("2. Ingresar inventario")
		fmt.Println("3. Crear pedido de prueba")
		fmt.Println("4. Mostrar reporte de ventas")
		fmt.Println("5. Guardar pedidos")
		fmt.Println("0. Salir")
		opcion, err := leerEntero(scanner, "Seleccione una opción: ")
		if err != nil { fmt.Println("Error:", err); continue }

		switch opcion {
		case 1:
			tienda.listarProductos()
		case 2:
			id, e1 := leerEntero(scanner, "ID del producto: ")
			cantidad, e2 := leerEntero(scanner, "Cantidad a ingresar: ")
			if e1 != nil || e2 != nil { fmt.Println("Error: datos ingresados incorrectamente"); continue }
			if err := tienda.Ingresar(id, cantidad); err != nil { fmt.Println("Error:", err) } else { fmt.Println("Inventario actualizado correctamente.") }
		case 3:
			id, e1 := leerEntero(scanner, "ID del producto: ")
			cantidad, e2 := leerEntero(scanner, "Cantidad a comprar: ")
			if e1 != nil || e2 != nil { fmt.Println("Error: datos ingresados incorrectamente"); continue }
			p, err := tienda.Consultar(id)
			if err != nil { fmt.Println("Error:", err); continue }
			carrito := NuevoCarrito(1)
			if err := carrito.Agregar(p, cantidad); err != nil { fmt.Println("Error:", err); continue }
			pedido, err := tienda.CrearPedido(1, carrito)
			if err != nil { fmt.Println("Error:", err) } else { fmt.Printf("Pedido #%d creado. Total: $%.2f\n", pedido.ID, pedido.Total) }
		case 4:
			var reporte Reportable = tienda
			fmt.Println(reporte.GenerarReporte())
		case 5:
			if err := tienda.guardarPedidos("pedidos.json"); err != nil { fmt.Println("Error:", err) } else { fmt.Println("Pedidos guardados en pedidos.json") }
		case 0:
			if err := tienda.guardarPedidos("pedidos.json"); err != nil { fmt.Println("Aviso:", err) }
			fmt.Println("Sistema finalizado.")
			return
		default:
			fmt.Println("Opción no válida.")
		}
	}
}
