// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package integracion

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas de integración de los filtros del GetAll de Contacto contra la base de datos.

// Un campo de filtro inexistente responde 400 con la base real.
func TestContactoGetAllFiltroInexistente400Integracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaContacto+"?query=CampoInexistente:1", ""), http.StatusBadRequest)
}

// Id__in con el Id creado y uno inexistente devuelve el registro creado.
func TestContactoGetAllFiltroInIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearContacto(t)
	lista := helpers.ConsultarGetAll(t, rutaContacto, fmt.Sprintf("query=Id__in:%d|%d", creado.Id, helpers.IdInexistente))
	if !helpers.ContieneId(lista, creado.Id) {
		t.Error("Id__in con dos valores debía incluir el registro creado")
	}
}

// __icontains con | devuelve el registro creado si contiene cualquiera de los textos.
func TestContactoGetAllFiltroIcontainsOrIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearContacto(t)
	lista := helpers.ConsultarGetAll(t, rutaContacto, "query=NombreContacto__icontains:zzzzzz|pru")
	if !helpers.ContieneId(lista, creado.Id) {
		t.Error("__icontains con | debía incluir el registro creado")
	}
}
