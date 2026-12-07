// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas de auditoría del PUT de ProveedorNaturalController (/v1/proveedor_natural), sin base de datos.

// TestPutProveedorNaturalUsuarioCreacionIdInmutable: con usuario_creacion_id ya asignado, el PUT
// responde 200, no incluye la columna en el UPDATE y devuelve el valor almacenado.
func TestPutProveedorNaturalUsuarioCreacionIdInmutable(t *testing.T) {
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
	cuerpo := cuerpoValidacionProveedorNatural(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 999
	r := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaProveedorNatural+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	helpers.VerificarValorLeido(t, "UsuarioCreacionId", float64(5), r.Dato(t)["UsuarioCreacionId"])
}

// TestPutProveedorNaturalUsuarioCreacionIdAsignaNull: con usuario_creacion_id null, el PUT
// asigna el valor enviado.
func TestPutProveedorNaturalUsuarioCreacionIdAsignaNull(t *testing.T) {
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
	cuerpo := cuerpoValidacionProveedorNatural(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 999
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaProveedorNatural+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 999)
}

// TestPutProveedorNaturalAuditoriaConservada: un PUT sin activo ni usuario_modificacion_id
// conserva los valores almacenados y no escribe ceros.
func TestPutProveedorNaturalAuditoriaConservada(t *testing.T) {
	helpers.DefinirFila(map[string]interface{}{"activo": true, "usuario_modificacion_id": 7})
	cuerpo := cuerpoValidacionProveedorNatural(t)
	cuerpo["Id"] = 1
	delete(cuerpo, "Activo")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaProveedorNatural+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "activo", true)
	helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", 7)
}
