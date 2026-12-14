# Sistema de Inventario y Ventas

**Universidad Internacional del Ecuador (UIDE)**

**Carrera:** Ingeniería en Software

**Estudiante:** Lisbeth Valentina Carvajal Manzano

**Asignatura:** Programación Estructurada y Funcional

**Fecha:** 13 de diciembre de 2026

## Introducción

El presente proyecto consiste en el desarrollo de un sistema de gestión de inventario y ventas que permite administrar los productos de un negocio de una manera sencilla y organizada.

Para su desarrollo se utilizó el lenguaje de programación Go, junto con HTML, CSS y JavaScript, creando una interfaz web que facilita el manejo de la información.

## Objetivo general

Desarrollar un sistema web que permita gestionar productos, controlar las existencias, registrar ventas y consultar los ingresos generados por un negocio.

## Funcionalidades principales

1. Consultar todos los productos registrados.
2. Buscar productos mediante su ID.
3. Agregar nuevos productos.
4. Actualizar la información de los productos.
5. Eliminar productos del inventario.
6. Registrar ventas y descontar automáticamente las existencias.
7. Consultar el historial de ventas.
8. Consultar productos con stock bajo.
9. Generar reportes de ingresos y ventas.

## Tecnologías utilizadas

- Go: desarrollo de la lógica del sistema.
- HTML: estructura de la página web.
- CSS: diseño de la interfaz.
- JavaScript: interacción con el usuario.
- JSON: intercambio de información.
- GitHub: almacenamiento y control de versiones.
- GitHub Codespaces: ambiente de desarrollo.

## Estructura del proyecto

- main.go: contiene el servidor y los servicios web.
- productos.go: contiene las funciones relacionadas con el inventario.
- ventas.go: permite registrar ventas y calcular ingresos.
- index.html: contiene la interfaz gráfica del sistema.
- go.mod: configuración del módulo de Go.
- README.md: documentación general del proyecto.

## Servicios web implementados

| Método | Ruta | Funcionalidad |
|---|---|---|
| GET | /api/productos | Listar productos |
| GET | /api/productos/{id} | Buscar producto |
| POST | /api/productos | Registrar producto |
| PUT | /api/productos/{id} | Actualizar producto |
| DELETE | /api/productos/{id} | Eliminar producto |
| POST | /api/ventas | Registrar venta |
| GET | /api/ventas | Consultar ventas |
| GET | /api/stock-bajo | Consultar stock bajo |
| GET | /api/reporte | Generar reporte |

## Conceptos aplicados

Durante el desarrollo del proyecto se aplicaron conceptos como funciones, estructuras, encapsulación, interfaces, manejo de errores, concurrencia y serialización de datos mediante JSON.

También se utilizaron funciones para separar las responsabilidades de cada módulo y facilitar la comprensión del código.

## Instrucciones de ejecución

1. Abrir el repositorio en GitHub Codespaces.
2. Abrir la terminal.
3. Ejecutar el comando `go run .`
4. Abrir la aplicación en el puerto 8080.
5. Utilizar las diferentes funcionalidades del sistema.

## Pruebas realizadas

Se realizaron pruebas de registro, búsqueda, edición y eliminación de productos. También se comprobó el funcionamiento del registro de ventas, la actualización de existencias y el cálculo de ingresos.

## Limitaciones

Actualmente, el sistema almacena los datos en memoria, por lo que la información registrada se reinicia cuando se detiene el servidor.

## Visualización del futuro

En un futuro se podría mejorar el sistema mediante la incorporación de una base de datos, inicio de sesión, diferentes roles de usuario, facturación electrónica, reportes gráficos y una aplicación móvil.

Estas mejoras permitirían utilizar el sistema en pequeños y medianos negocios.

## Conclusión

El desarrollo de este proyecto permitió aplicar los conocimientos adquiridos durante la asignatura y comprender mejor el funcionamiento de los servicios web.

Una de las principales experiencias fue aprender a conectar la lógica del programa con una interfaz gráfica. Aunque existieron algunas dificultades durante el desarrollo, se logró obtener un sistema funcional que cumple con las principales necesidades de gestión de inventario y ventas.
