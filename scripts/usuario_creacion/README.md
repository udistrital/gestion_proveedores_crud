# usuario_creacion

Implementa el manejo de `usuario_creacion_id` en las entidades cuya tabla tiene esa columna:
agrega el campo `UsuarioCreacionId` al modelo, lo exige en el `Post` (responde **400** si no
viene) y lo conserva en el `Put` (no se puede modificar).

## Qué corrige

Solo en las entidades cuya tabla declara la columna `usuario_creacion_id` en el SQL:

1. **Modelo:** inserta el campo tras `FechaCreacion`:

   ```go
   UsuarioCreacionId int `orm:"column(usuario_creacion_id);null"`
   ```

   No modifica la lista de columnas de `Update<Entidad>ById`: al no incluir el campo, el PUT
   no lo sobrescribe.
2. **Controlador `Post`:** tras `v.Activo = true`, rechaza con 400 si el valor no viene:

   ```go
   // usuario_creacion_id es obligatorio en el POST; no lo asigna el servidor
   if v.UsuarioCreacionId <= 0 {
       c.Data["message"] = "Error service POST: usuario_creacion_id is required"
       c.Abort("400")
   }
   ```
3. **Controlador `Put`:** antes de asignar `FechaModificacion`, lee el registro actual y
   conserva su `UsuarioCreacionId`:

   ```go
   // usuario_creacion_id no se modifica en PUT: se conserva el valor almacenado
   actual, errActual := models.GetEntidadById(id)
   if errActual != nil {
       beeLogger.Log.Error(errActual.Error())
       abortarSiBaseNoDisponible(&c.Controller, "Put", errActual)
       c.Data["message"] = "Error service Put: The request contains an incorrect parameter or no record exists"
       c.Abort("404")
   }
   v.UsuarioCreacionId = actual.UsuarioCreacionId
   ```

El bloque del `Put` usa `abortarSiBaseNoDisponible`, así que este script debe aplicarse
**después** de `errores_persistencia`.

## Uso

```shell
go run ./scripts/usuario_creacion
go run ./scripts/usuario_creacion -raiz ruta/al/proyecto
```

## Comportamiento

- **Idempotente.** Un modelo que ya declara `UsuarioCreacionId` o un controlador que ya
  conserva el valor se omite; una segunda ejecución no cambia nada.
- **Solo donde aplica.** Una entidad cuya tabla no tiene `usuario_creacion_id` no se toca.
- **Sin nombres propios.** Las entidades y tablas se descubren desde el código y el SQL.

Las advertencias van a la salida de error con el prefijo `ADVERTENCIA:`. Un error de lectura o
escritura detiene la ejecución con código de salida 1.

## Pruebas

`scripts/usuario_creacion/main_test.go` aplica el script a una copia de `notificacion`
(`testdata/antes`, con su modelo, controlador y SQL) y compara el modelo y el controlador con
el oráculo (`testdata/despues`). También verifica la idempotencia y que una entidad sin la
columna no se modifique.

```shell
go test ./scripts/usuario_creacion/
```

## Limitaciones

- Reconoce el patrón de bee: `Post` con `v.Activo = true` y `Put` con
  `v.FechaModificacion = ...`.
