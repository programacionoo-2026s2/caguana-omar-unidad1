
# Taller 3: Tienda con Agregar y Buscar

## Objetivo

Implementar los métodos Agregar y Buscar en Go utilizando estructuras, slices y punteros.

## Funcionamiento

Se creó una tienda llamada Papeleria Sol que permite agregar productos y buscarlos mediante su código. También se probó la venta de productos y la actualización de su stock.

## Qué se evalúa

### 1. De UML a Go

Se agregó un puntero (*Producto) para poder modificar el producto original y un error para indicar cuando no se encuentra. Esto permite controlar los resultados de la búsqueda.

### 2. Puntero al elemento

El stock cambió porque Buscar devuelve la dirección del producto original dentro del slice. Si se utilizara `for _, p := range` y se devolviera `&p`, se devolvería la dirección de una copia y no se modificaría el producto original.

### 3. Valor o puntero

Agregar utiliza un receptor por puntero `(*Tienda)` porque necesita modificar el slice Productos de la tienda original. Así, los productos agregados permanecen guardados en la tienda.

## Resultado de ejecución

```text
2
<nil> 10
10
true
```
