# validar_id

Valida que el id de la ruta sea numérico en los métodos `GetOne`, `Put` y `Delete` de los
controladores generados con beego. Está pensado para cualquier repositorio de la organización
que siga la forma de bee.

## Qué corrige

En cada método `GetOne`, `Put` y `Delete` de `controllers/*.go`, reemplaza la conversión
silenciosa del id de la ruta:

```go
id, _ := strconv.Atoi(idStr)
```

por un bloque que valida que el id sea numérico y responde **404** institucional sin
consultar la base de datos cuando no lo es:

```go
// El Id de la ruta debe ser numérico: no se convierte en 0 ni se consulta la base
id, err := strconv.Atoi(idStr)
if err != nil {
	beeLogger.Log.Error(err.Error())
	c.Data["message"] = "Error service GetOne: The request contains an incorrect parameter or no record exists"
	c.Abort("404")
}
```

El nombre del método (`GetOne`, `Put` o `Delete`) aparece en el mensaje de error según dónde
se inserte el bloque.

## Uso

Desde la raíz del proyecto beego:

```shell
go run ./scripts/validar_id
```

Para otra ruta raíz:

```shell
go run ./scripts/validar_id -raiz ruta/al/proyecto
```

## Comportamiento

- **Idempotente.** Un método que ya tiene la validación (`id, err := strconv.Atoi(idStr)`) se
  omite sin advertencia; una segunda ejecución no cambia nada.
- **Sin nombres propios.** No depende del módulo ni de las entidades del repositorio donde se
  ejecuta. Los controladores se descubren desde `controllers/*.go`.
- **Conservador.** Un método `GetOne`, `Put` o `Delete` que no contiene la asignación original
  ni la ya corregida se omite con una advertencia que nombra el archivo y el método.
- Formatea el resultado con `go/format`.

Las advertencias van a la salida de error con el prefijo `ADVERTENCIA:`. Un error de lectura o
escritura detiene la ejecución con código de salida 1.

## Pruebas

`scripts/validar_id/main_test.go` aplica el script a una copia del código original de
`notificacion` (`testdata/antes`) y compara el resultado con el código corregido
(`testdata/despues`). Las pruebas también verifican que una segunda ejecución no cambie nada y
que un método sin la forma esperada se omita con advertencia.

```shell
go test ./scripts/validar_id/
```

## Limitaciones

- Solo reemplaza la forma exacta `id, _ := strconv.Atoi(idStr)` de bee. Un controlador escrito
  a mano con otra forma se omite con advertencia y hay que corregirlo a mano.
