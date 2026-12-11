# validar_obligatorios

Agrega la validación de campos obligatorios a los controladores generados con beego. Para
cada entidad deriva, del script SQL y del modelo, la lista `obligatorios<Entidad>` y agrega en
`Post` y `Put` la llamada a `validarObligatorios`, que responde **400** cuando un campo
obligatorio falta, es `null` o (si es texto) está vacío. Deposita `controllers/validacion.go`
con las funciones de apoyo.

## Qué corrige

1. Deposita `controllers/validacion.go` (`validarObligatorios` y `buscarCampo`) si no existe.
2. En cada controlador de entidad, inserta tras `URLMapping` la lista:

   ```go
   var obligatoriosEntidad = []string{ ... }
   ```

   con los campos de las columnas `NOT NULL` del SQL que no son de servicio
   (`id`, `activo`, `fecha_creacion`, `fecha_modificacion`, `usuario_creacion_id`,
   `usuario_modificacion_id`) ni campos de relación (`rel(fk)`), en el orden del SQL.
3. Agrega en `Post` y `Put`, como primera sentencia del bloque `json.Unmarshal`, la llamada:

   ```go
   if err := validarObligatorios(c.Ctx.Input.RequestBody, obligatoriosEntidad...); err != nil {
       c.Data["message"] = "Error service POST: " + err.Error()
       c.Abort("400")
   }
   ```

## Entradas que lo determinan

- `database/agora_proveedores.sql`: columnas y su `NOT NULL`.
- `models/*.go`: nombre de tabla (`TableName`), mapeo columna→campo Go y qué campos son
  `rel(fk)`.
- `controllers/*.go`: dónde insertar (`URLMapping`, `Post`, `Put`).

## Uso

```shell
go run ./scripts/validar_obligatorios
go run ./scripts/validar_obligatorios -raiz ruta/al/proyecto
```

## Comportamiento

- **Idempotente.** Un controlador que ya declara `obligatorios<Entidad>` se omite; una segunda
  ejecución no cambia nada.
- **No sobrescribe.** Si `controllers/validacion.go` ya existe, no lo reemplaza.
- **Sin lista vacía.** Una entidad cuyas columnas `NOT NULL` son todas de servicio o de
  relación no recibe lista ni validación.
- **Sin nombres propios.** Las entidades, tablas y campos se descubren desde el código y el SQL.

Las advertencias van a la salida de error con el prefijo `ADVERTENCIA:`. Un error de lectura o
escritura detiene la ejecución con código de salida 1.

## Pruebas

`scripts/validar_obligatorios/main_test.go` aplica el script a una copia del código original de
`notificacion` (`testdata/antes`, con su modelo y su SQL) y compara el controlador y
`validacion.go` con el oráculo (`testdata/despues`). También verifica la idempotencia y que no
se sobrescriba un `validacion.go` existente.

```shell
go test ./scripts/validar_obligatorios/
```

## Limitaciones

- Reconoce el patrón de bee: `URLMapping`, `Post` y `Put` con un bloque
  `if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err == nil {`.
- La lista depende del modelo y el SQL; si una columna `NOT NULL` no tiene campo escalar en el
  modelo se trata como relación y no entra en la lista.
