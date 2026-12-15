package main

import "fmt"

type Autor struct {
	Nombre string
	Pais   string
}

type Libro struct {
	Titulo  string
	Paginas int
	Precio  float64
	Autor   Autor
}

func main() {

	// Crear el primer libro usando nombres de campos
	l1 := Libro{
		Titulo:  "Cuentos de la luna",
		Paginas: 180,
		Precio:  12.5,
	}

	fmt.Printf("%+v\n", l1)

	// Crear el segundo libro de forma posicional
	l2 := Libro{"Atlas del mar", 320, 25, Autor{"Rosa Vega", "Peru"}}

	fmt.Printf("%+v\n", l2)

	// Modificar el precio del primer libro
	l1.Precio = 10
	fmt.Println(l1.Titulo, l1.Precio)

	// Aplicar descuento por copia
	aplicarDescuentoCopia(l2, 20)
	fmt.Println("copia:", l2.Precio)

	// Aplicar descuento por puntero
	aplicarDescuento(&l2, 20)
	fmt.Println("puntero:", l2.Precio)

	// Asignar autor al primer libro
	l1.Autor = Autor{Nombre: "Ana Mora", Pais: "Chile"}

	fmt.Printf("%s de %s (%s)\n", l1.Titulo, l1.Autor.Nombre, l1.Autor.Pais)
	fmt.Printf("%s de %s (%s)\n", l2.Titulo, l2.Autor.Nombre, l2.Autor.Pais)
}

// Función que recibe una copia del libro
func aplicarDescuentoCopia(l Libro, pct float64) {
	l.Precio -= l.Precio * pct / 100
}

// Función que recibe un puntero al libro original
func aplicarDescuento(l *Libro, pct float64) {
	l.Precio -= l.Precio * pct / 100
}
