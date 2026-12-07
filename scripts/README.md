# Scripts de corrección y generación

Este documento indica el orden de ejecución de los scripts de `scripts/` en `gestion_personas_crud`. Todos se ejecutan desde la raíz del proyecto, con `go run`.

| Script | Qué hace | Modifica | Depende de | Idempotente |
|---|---|---|---|---|
| `corregir_sort` | Agrega ordenamiento validado a `GetAll` (`ErrSortInvalido`, `construirOrden`) | `models/orden.go` (crea), modelos y controladores con `GetAll` | Código generado por bee | Sí |
| `usuario_creacion` | Hace nullable y actualizable `UsuarioCreacionId` | Modelos, controladores `Post` y `Put` | Código generado por bee | Sí |
| `corregir_auditoria` | `usuario_creacion_id` inmutable cuando tiene valor; el PUT conserva `activo` y `usuario_modificacion_id` | Modelos `Update<E>ById`, `Put` de controladores | `usuario_creacion` (puntero) | Sí |
| `corregir_paginacion` | Valida `limit` y `offset` en `GetAll` (400 si no son válidos) | `controllers/paginacion.go` (crea), `GetAll` de controladores | Código generado por bee | Sí |
| `corregir_filtros` | Filtros validados en `GetAll`: campo inexistente, `\|` en `__in`, OR en `__contains` e `__icontains`, escape `\|` | `models/filtros.go` (crea), `GetAll` de modelos y documentación `@Param query` | `models/errores_filtro.go`, creado antes | Sí |
| `generar_pruebas` | Genera las pruebas de `tests/` a partir del SQL y del código | `tests/` | Código y `database/*.sql` | Sí |

Los scripts `validar_id`, `validar_obligatorios`, `errores_persistencia` y `migrar_opcionales` no cambian de orden.

## Orden de ejecución

Para un código recién generado por bee, en este orden:

1. `corregir_sort`. Crea `models/orden.go` con `ErrSortInvalido`.
2. `usuario_creacion`. Hace `UsuarioCreacionId` nullable y actualizable.
3. `corregir_auditoria`. Cambia `Update<E>ById` y `Put`. Debe ir después de `usuario_creacion`.
4. `corregir_paginacion`. Crea `controllers/paginacion.go`.
5. `corregir_filtros`. Crea `models/filtros.go`. Depende de `models/errores_filtro.go` (`ErrFiltroInvalido`), que se crea antes, igual que `ErrSortInvalido`.
6. `generar_pruebas`. Regenera `tests/` después de todos los cambios anteriores.

Después de cada script, verifique que el código compila:

```shell
go build ./...
```

Después de `generar_pruebas`, ejecute las pruebas:

```shell
go test ./scripts/... -count=1
go test ./tests/unitarias/... -count=1
```

## Lo que el orden no cubre

- **Swagger.** `bee generate docs` se ejecuta después de todo. En este equipo requiere `GOROOT=/usr/local/go`.
- **Rutas.** `bee generate routers` regenera `routers/commentsRouter.go` después de cambiar controladores.
- **Entidades no reconocidas.** Si un script no reconoce un patrón, lo omite y lo advierte por `stderr`. Esos archivos se corrigen a mano antes de volver a ejecutar.
