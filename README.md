# Sistema de Gestión E-commerce

## 1. Descripción del proyecto

Sistema de gestión de comercio electrónico desarrollado en Go, cuyo objetivo es facilitar la administración de las operaciones principales de una tienda virtual.

El sistema permite gestionar usuarios, productos, inventario, carritos de compras, pedidos y reportes. Además, incorpora un servidor web con una API REST para consultar y registrar información mediante solicitudes HTTP.

## 2. Objetivo

Desarrollar una aplicación modular utilizando el lenguaje Go, aplicando los conceptos de programación aprendidos durante el curso y permitiendo administrar las operaciones de un comercio electrónico mediante un sistema de consola y servicios web.

## 3. Tecnologías utilizadas

- Go: desarrollo de la lógica del sistema.
- JSON: almacenamiento y serialización de datos.
- API REST: comunicación mediante solicitudes HTTP.
- Visual Studio Code: entorno de desarrollo.
- Git y GitHub: control de versiones y alojamiento del proyecto.

## 4. Módulos del sistema

1. Gestión de usuarios: registro y consulta de usuarios.
2. Gestión de productos: registro, consulta y actualización de productos.
3. Gestión de inventario: entradas, salidas y control de existencias.
4. Carrito de compras: agregar productos y calcular totales.
5. Gestión de pedidos: registro y consulta de pedidos.
6. Reportes: generación e historial de reportes generales.
7. Servidor web: ejecución de los servicios REST.

## 5. Servicios web API REST

El sistema implementa 11 servicios web:

| Método | Endpoint | Funcionalidad |
|---|---|---|
| GET | /api/estado | Consultar estado del servidor |
| GET | /api/usuarios | Obtener usuarios |
| POST | /api/usuarios/registrar | Registrar usuario |
| GET | /api/productos | Obtener productos |
| POST | /api/productos/registrar | Registrar producto |
| GET | /api/inventario | Consultar inventario |
| POST | /api/inventario/registrar | Registrar movimiento |
| GET | /api/carrito | Consultar carrito |
| POST | /api/carrito/agregar | Agregar producto al carrito |
| GET | /api/pedidos | Consultar pedidos |
| POST | /api/pedidos/registrar | Registrar pedido |

## 6. Almacenamiento de datos

El sistema utiliza archivos JSON para guardar y recuperar información de usuarios, productos, inventario, carrito y pedidos.

La serialización permite convertir estructuras de datos de Go en formato JSON, mientras que la deserialización permite recuperar esa información para utilizarla dentro del programa.

## 7. Ejecución del proyecto

### Requisitos

- Tener instalado Go.
- Contar con una terminal compatible.

### Iniciar el sistema

Desde la carpeta principal del proyecto, ejecutar:

```bash
go run .
```

Se mostrará un menú con las opciones disponibles.

### Iniciar el servidor web

Dentro del menú principal, seleccionar la opción:

```text
7. Iniciar servidor web
```

El servidor estará disponible en:

```text
http://localhost:8090
```

Para comprobar su funcionamiento, acceder a:

```text
http://localhost:8090/api/estado
```

## 8. Estructura del proyecto

- api/: servicios web y servidor HTTP.
- almacenamiento/: funciones de lectura y escritura JSON.
- usuarios/: gestión de usuarios.
- productos/: gestión de productos.
- inventario/: control de existencias.
- carrito/: administración del carrito.
- pedidos/: gestión de pedidos.
- reportes/: generación de reportes.
- datos/: archivos JSON.
- Unidad3/: ejercicios y aplicación de conceptos de programación.

## 9. Integrantes

Integrantes:Esteban Valdez.

## 10. Fecha

13 de diciembre de 2026.
