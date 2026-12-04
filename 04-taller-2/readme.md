# Taller 04-taller2: Calculadora en Go

## Descripción

Este programa es una calculadora que funciona desde la línea de comandos. Permite realizar operaciones matemáticas de suma, resta, multiplicación y división.

Utiliza os.Args para recibir los argumentos, strconv.ParseFloat para convertir los operandos y switch para seleccionar la operación.

También controla los errores mediante mensajes en stderr y códigos de salida.

## Cómo ejecutar

Primero, entrar en la carpeta del taller:

```powershell
cd 04-taller2
```

Compilar:

```powershell
go build -o calc.exe .
```

Ejecutar:

```powershell
.\calc.exe 250 x 1.12
```

Códigos de salida:

- Código 0: operación realizada correctamente.
- Código 1: error en los operandos, operador no válido o división por cero.
- Código 2: cantidad incorrecta de argumentos.

## Pruebas realizadas

| Comando | Resultado esperado | Código |
|---|---|---|
| `.\calc.exe 12.5 x 4` | `12.5 x 4 = 50` | 0 |
| `.\calc.exe 7 - 10` | `7 - 10 = -3` | 0 |
| `.\calc.exe 9 / 2` | `9 / 2 = 4.5` | 0 |
| `.\calc.exe 2 "*" 3` | `2 * 3 = 6` | 0 |
| `.\calc.exe 9 / 0` | `error: división por cero` | 1 |
| `.\calc.exe 3 % 2` | `operador no soportado: "%"` | 1 |
| `.\calc.exe a + 1` | `los operandos deben ser números` | 1 |
| `.\calc.exe 5 +` | Mensaje de uso | 2 |

## Preguntas

### a) ¿Por qué conviene aceptar x además de * como operador?

Conviene aceptar ambos porque algunas terminales como Bash y Git Bash interpretan el asterisco sin comillas como una búsqueda de archivos y lo reemplazan por los nombres de los archivos de la carpeta. Al utilizar x evitamos ese problema. En PowerShell el asterisco normalmente se pasa como argumento literal a un programa externo, pero escribirlo entre comillas también permite evitar problemas en otras terminales.

En el código se puede observar que ambos operadores se aceptan en el mismo case:

`case "x", "*":`

### b) ¿Por qué se comprueba b == 0 antes de dividir?

Se comprueba porque no se debe realizar una división entre cero, ya que no tiene un resultado matemático válido. Si quitáramos esa comprobación y ejecutáramos 9 / 0 con números float64 en Go, el programa imprimiría +Inf en lugar de mostrar un error. Por eso es importante validar antes de realizar la operación.
