// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas de paginación del GetAll de PersonaJuridicaTipoEntidadController (/v1/persona_juridica_tipo_entidad), sin base de datos.

const rutaPaginacionPersonaJuridicaTipoEntidad = "/v1/persona_juridica_tipo_entidad"

// GetAll con limit u offset no válidos responde 400 sin consultar la base.
func TestPersonaJuridicaTipoEntidadGetAllPaginacionInvalida(t *testing.T) {
	for _, parametros := range []string{"limit=-1", "limit=abc", "limit=1.5", "offset=-1", "offset=abc"} {
		t.Run(parametros, func(t *testing.T) {
			helpers.LimpiarSentencia()
			helpers.DefinirFilas(map[string]interface{}{"id": 1})
			helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaPaginacionPersonaJuridicaTipoEntidad+"?"+parametros, ""), http.StatusBadRequest)
			helpers.VerificarSinConsulta(t)
		})
	}
}

// GetAll sin limit ni offset usa limit 10 y offset 0.
func TestPersonaJuridicaTipoEntidadGetAllPaginacionPorDefecto(t *testing.T) {
	helpers.ConsultarOrdenado(t, rutaPaginacionPersonaJuridicaTipoEntidad, "", "LIMIT 10")
}

// GetAll con limit=0 no lleva LIMIT: significa sin límite.
func TestPersonaJuridicaTipoEntidadGetAllPaginacionSinLimite(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.ConsultarPagina(t, rutaPaginacionPersonaJuridicaTipoEntidad, "limit=0")
	helpers.VerificarSQLAusente(t, "LIMIT")
}
