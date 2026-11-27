# errores_persistencia

Agrega la detección de base de datos no disponible a los controladores generados con beego.
En el manejo de error de `Post`, `GetOne`, `GetAll`, `Put` y `Delete` inserta la llamada a
`abortarSiBaseNoDisponible`, que responde **500** cuando el error proviene de una base de
datos caída o inaccesible, y corrige el mensaje de error del `Delete`. Deposita
`controllers/errores.go` con las funciones de apoyo.

## Qué corrige

1. Deposita `controllers/errores.go` (`abortarSiBaseNoDisponible` y `baseNoDisponible`) si no
   existe.
2. En cada controlador, tras cada `beeLogger.Log.Error(<err>.Error())` cuyo error proviene de
   una llamada a `models.*` (una operación de persistencia), inserta:

   ```go
   abortarSiBaseNoDisponible(&c.Controller, "<Servicio>", <err>)
   ```

   donde `<Servicio>` es el método (`POST`, `GetOne`, `GetAll`, `Put`, `Delete`). Los errores
   que no son de persistencia (`json.Unmarshal`, conversión del id de la ruta) no se tocan.
3. Corrige el mensaje de error del `Delete` que estaba copiado del `Put`
   (`Error service Put` → `Error service Delete`).

## Uso

```shell
go run ./scripts/errores_persistencia
go run ./scripts/errores_persistencia -raiz ruta/al/proyecto
```

## Comportamiento

- **Idempotente.** Un controlador que ya llama a `abortarSiBaseNoDisponible` se omite; una
  segunda ejecución no cambia nada.
- **No sobrescribe.** Si `controllers/errores.go` ya existe, no lo reemplaza.
- **Preciso.** Solo inserta la llamada en las ramas de error de operaciones de `models.*`; deja
  intactas las ramas de error de parseo (`json.Unmarshal`) y de id de ruta (`strconv`).
- **Sin nombres propios.** Las entidades se descubren desde el código.

Las advertencias van a la salida de error con el prefijo `ADVERTENCIA:`. Un error de lectura o
escritura detiene la ejecución con código de salida 1.

## Pruebas

`scripts/errores_persistencia/main_test.go` aplica el script a una copia del código original de
`notificacion` (`testdata/antes`) y compara el controlador y `errores.go` con el oráculo
(`testdata/despues`). También verifica la idempotencia y que no se sobrescriba un `errores.go`
existente.

```shell
go test ./scripts/errores_persistencia/
```

## Limitaciones

- Reconoce el patrón de bee: ramas `if err != nil` precedidas de `v, err := models.X(...)` y
  el `else` de `if _, err := models.X(...); err == nil { ... } else { ... }`.
