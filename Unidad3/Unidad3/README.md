# Sistema de Gestión de E-commerce – Unidad 3

Proyecto académico en Go que demuestra encapsulación, interfaces, manejo de errores y documentación de funciones.

## Requisitos
- Go 1.22 o superior.

## Ejecución
Desde la carpeta del proyecto:

```bash
go run .
```

## Funcionalidades
1. Listar productos.
2. Ingresar inventario.
3. Crear pedidos de prueba.
4. Mostrar reporte de ventas.
5. Guardar pedidos en `pedidos.json`.

El sistema inicia con un producto de demostración: Laptop, precio $500 y stock inicial de 5 unidades, y un usuario de prueba.

## Contenidos de la Unidad 3
- **Encapsulación:** los campos de `Producto`, `Usuario`, `Carrito` y `Tienda` que representan estado interno se declaran con inicial minúscula.
- **Interfaces:** `ProductoInfo`, `Reportable` y `GestorInventario`.
- **Manejo de errores:** constructores y operaciones devuelven `error`; se validan datos, stock y archivos.
- **Comentarios:** se documentan tipos y lógica de validación de pedidos.

## Pruebas manuales sugeridas
- Listar productos: debe mostrar Laptop con precio $500 y stock 5.
- Ingresar inventario: producto 1, cantidad 5; el stock debe aumentar a 10.
- Crear pedido: producto 1, cantidad 2; el total debe ser $1000.
- Crear pedido con cantidad mayor al stock: debe mostrar un error.
- Mostrar reporte: debe reflejar los pedidos creados.
