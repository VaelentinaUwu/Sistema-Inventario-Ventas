package main

import (
	"errors"
	"strings"
)

type Producto struct {
	ID     int     `json:"id"`
	Nombre string  `json:"nombre"`
	Precio float64 `json:"precio"`
	Stock  int     `json:"stock"`
}

type Inventario struct {
	productos   []Producto
	siguienteID int
}

func NuevoInventario() *Inventario {
	return &Inventario{
		productos: []Producto{
			{1, "Laptop", 650, 10},
			{2, "Mouse", 15, 25},
			{3, "Teclado", 30, 20},
			{4, "Monitor", 180, 8},
		},
		siguienteID: 5,
	}
}

// Consultar todos los productos.
func (i *Inventario) Listar() []Producto {
	return i.productos
}

// Buscar un producto por su ID.
func (i *Inventario) Buscar(id int) (*Producto, error) {
	for n := range i.productos {
		if i.productos[n].ID == id {
			return &i.productos[n], nil
		}
	}
	return nil, errors.New("Producto no encontrado")
}

// Validar los datos del producto.
func validarProducto(p Producto) error {
	if strings.TrimSpace(p.Nombre) == "" || p.Precio <= 0 || p.Stock < 0 {
		return errors.New("Datos del producto invalidos")
	}
	return nil
}

// Registrar un producto nuevo.
func (i *Inventario) Agregar(p Producto) (Producto, error) {
	if err := validarProducto(p); err != nil {
		return Producto{}, err
	}
	p.ID = i.siguienteID
	i.siguienteID++
	i.productos = append(i.productos, p)
	return p, nil
}

// Actualizar un producto existente.
func (i *Inventario) Actualizar(id int, p Producto) error {
	if err := validarProducto(p); err != nil {
		return err
	}
	producto, err := i.Buscar(id)
	if err != nil {
		return err
	}
	p.ID = id
	*producto = p
	return nil
}

// Eliminar un producto.
func (i *Inventario) Eliminar(id int) error {
	for n, p := range i.productos {
		if p.ID == id {
			i.productos = append(i.productos[:n], i.productos[n+1:]...)
			return nil
		}
	}
	return errors.New("Producto no encontrado")
}

// Consultar productos con pocas existencias.
func (i *Inventario) StockBajo() []Producto {
	resultado := []Producto{}
	for _, p := range i.productos {
		if p.Stock <= 10 {
			resultado = append(resultado, p)
		}
	}
	return resultado
}
