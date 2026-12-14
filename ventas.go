package main

import (
	"errors"
	"time"
)

type Venta struct {
	ID         int     `json:"id"`
	ProductoID int     `json:"producto_id"`
	Producto   string  `json:"producto"`
	Cantidad   int     `json:"cantidad"`
	Total      float64 `json:"total"`
	Fecha      string  `json:"fecha"`
}

type RegistroVentas struct {
	ventas []Venta
}

func NuevoRegistroVentas() *RegistroVentas {
	return &RegistroVentas{
		ventas: []Venta{},
	}
}

// Registrar una venta y descontar el stock.
func (r *RegistroVentas) Registrar(i *Inventario, id int, cantidad int) (Venta, error) {
	if cantidad <= 0 {
		return Venta{}, errors.New("Cantidad invalida")
	}

	producto, err := i.Buscar(id)
	if err != nil {
		return Venta{}, err
	}

	if producto.Stock < cantidad {
		return Venta{}, errors.New("Stock insuficiente")
	}

	venta := Venta{
		ID:         len(r.ventas) + 1,
		ProductoID: id,
		Producto:   producto.Nombre,
		Cantidad:   cantidad,
		Total:      producto.Precio * float64(cantidad),
		Fecha:      time.Now().Format("02/01/2006 15:04"),
	}

	producto.Stock -= cantidad
	r.ventas = append(r.ventas, venta)

	return venta, nil
}

// Consultar el historial de ventas.
func (r *RegistroVentas) Listar() []Venta {
	return r.ventas
}

// Calcular los ingresos totales.
func (r *RegistroVentas) TotalIngresos() float64 {
	total := 0.0
	for _, venta := range r.ventas {
		total += venta.Total
	}
	return total
}
