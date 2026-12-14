package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
)

var inventario = NuevoInventario()
var registro = NuevoRegistroVentas()
var mutex sync.Mutex

// Interfaz para generar reportes.
type Reporte interface {
	TotalIngresos() float64
}

func responder(w http.ResponseWriter, datos interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(datos)
}

func fallo(w http.ResponseWriter, mensaje string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{
		"error": mensaje,
	})
}

// Protege los datos compartidos entre solicitudes.
func proteger(f http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mutex.Lock()
		defer mutex.Unlock()
		f(w, r)
	}
}

func main() {

	// Servicio 1: listar productos.
	http.HandleFunc("GET /api/productos", proteger(func(w http.ResponseWriter, r *http.Request) {
		responder(w, inventario.Listar())
	}))

	// Servicio 2: buscar producto.
	http.HandleFunc("GET /api/productos/{id}", proteger(func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		p, err := inventario.Buscar(id)
		if err != nil {
			fallo(w, err.Error())
			return
		}
		responder(w, p)
	}))

	// Servicio 3: agregar producto.
	http.HandleFunc("POST /api/productos", proteger(func(w http.ResponseWriter, r *http.Request) {
		var p Producto
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			fallo(w, "Datos invalidos")
			return
		}
		nuevo, err := inventario.Agregar(p)
		if err != nil {
			fallo(w, err.Error())
			return
		}
		responder(w, nuevo)
	}))

	// Servicio 4: actualizar producto.
	http.HandleFunc("PUT /api/productos/{id}", proteger(func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		var p Producto
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			fallo(w, "Datos invalidos")
			return
		}
		if err := inventario.Actualizar(id, p); err != nil {
			fallo(w, err.Error())
			return
		}
		responder(w, map[string]string{"mensaje": "Producto actualizado"})
	}))

	// Servicio 5: eliminar producto.
	http.HandleFunc("DELETE /api/productos/{id}", proteger(func(w http.ResponseWriter, r *http.Request) {
		id, _ := strconv.Atoi(r.PathValue("id"))
		if err := inventario.Eliminar(id); err != nil {
			fallo(w, err.Error())
			return
		}
		responder(w, map[string]string{"mensaje": "Producto eliminado"})
	}))

	// Servicio 6: registrar venta.
	http.HandleFunc("POST /api/ventas", proteger(func(w http.ResponseWriter, r *http.Request) {
		var datos struct {
			ProductoID int `json:"producto_id"`
			Cantidad   int `json:"cantidad"`
		}
		if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
			fallo(w, "Datos invalidos")
			return
		}
		venta, err := registro.Registrar(inventario, datos.ProductoID, datos.Cantidad)
		if err != nil {
			fallo(w, err.Error())
			return
		}
		responder(w, venta)
	}))

	// Servicio 7: consultar ventas.
	http.HandleFunc("GET /api/ventas", proteger(func(w http.ResponseWriter, r *http.Request) {
		responder(w, registro.Listar())
	}))

	// Servicio 8: consultar stock bajo.
	http.HandleFunc("GET /api/stock-bajo", proteger(func(w http.ResponseWriter, r *http.Request) {
		responder(w, inventario.StockBajo())
	}))

	// Servicio 9: reporte de ingresos.
	http.HandleFunc("GET /api/reporte", proteger(func(w http.ResponseWriter, r *http.Request) {
		var reporte Reporte = registro
		responder(w, map[string]interface{}{
			"ingresos": reporte.TotalIngresos(),
			"productos": len(inventario.Listar()),
			"ventas": len(registro.Listar()),
		})
	}))

	// Mostrar la interfaz del sistema.
	http.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	fmt.Println("Sistema de Inventario y Ventas iniciado")
	fmt.Println("Servidor disponible en el puerto 8080")

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Println("Error del servidor:", err)
	}
}
