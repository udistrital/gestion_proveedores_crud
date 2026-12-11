# usuario_creacion

Implementa el manejo nullable y actualizable de `usuario_creacion_id` en las entidades cuya
tabla tiene esa columna.

## Qué corrige

Solo en las entidades cuya tabla declara la columna `usuario_creacion_id` en el SQL:

1. **Modelo:** inserta el campo nullable tras `FechaCreacion`:

   ```go
   UsuarioCreacionId *int `orm:"column(usuario_creacion_id);null"`
   ```

   También incorpora `UsuarioCreacionId` en las columnas actualizables por defecto de
   `Update<Entidad>ById`.
2. **Controlador `Post`:** no exige `UsuarioCreacionId`; el modelo nullable permite omitirlo
   o enviarlo como `null`.
3. **Controlador `Put`:** antes de asignar `FechaModificacion`, comprueba que el registro exista:

   ```go
   _, errActual := models.GetEntidadById(id)
   if errActual != nil {
       beeLogger.Log.Error(errActual.Error())
       abortarSiBaseNoDisponible(&c.Controller, "Put", errActual)
       c.Data["message"] = "Error service Put: The request contains an incorrect parameter or no record exists"
       c.Abort("404")
   }
   ```

   El `UsuarioCreacionId` recibido en el body se conserva y se persiste.

## Uso

```shell
go run ./scripts/usuario_creacion
go run ./scripts/usuario_creacion -raiz ruta/al/proyecto
```

## Comportamiento

- **Idempotente.** El modelo y el controlador solo se modifican si aún no tienen el campo,
  columna actualizable o verificación de existencia; una segunda ejecución no cambia nada.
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
