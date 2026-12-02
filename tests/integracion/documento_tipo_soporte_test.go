package integracion

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

const (
	rutaDocumentoSoporte  = "/v1/documento"
	tablaDocumentoSoporte = "documento"
)

func cuerpoDocumentoSoporte(
	t *testing.T,
	proveedorId int,
	tipoSoporte string,
	enlace string,
) map[string]interface{} {
	t.Helper()
	return map[string]interface{}{
		"TipoDocumentoId":       207,
		"TipoSoporte":           tipoSoporte,
		"NuxeoId":               1,
		"Enlace":                enlace,
		"Nombre":                "documento.pdf",
		"Descripcion":           "Documento de prueba",
		"Tamano":                1024,
		"ProveedorId":           map[string]interface{}{"Id": proveedorId},
		"UsuarioCreacionId":     1,
		"UsuarioModificacionId": 1,
	}
}

func TestDocumentoTipoSoporteObligatorio(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	proveedor := helpers.CrearProveedor(t)
	cuerpo := cuerpoDocumentoSoporte(
		t,
		proveedor.Id,
		"RUT",
		"4f2b6c1e-8a4d-4f5e-9b7a-1c2d3e4f5a6b",
	)
	delete(cuerpo, "TipoSoporte")

	helpers.VerificarError(
		t,
		helpers.Peticion(http.MethodPost, rutaDocumentoSoporte+"/", helpers.JSON(t, cuerpo)),
		http.StatusBadRequest,
	)
}

func TestDocumentoSinDuplicadosPorTipoSoporte(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	proveedor := helpers.CrearProveedor(t)

	rut := cuerpoDocumentoSoporte(
		t,
		proveedor.Id,
		"RUT",
		"5f2b6c1e-8a4d-4f5e-9b7a-1c2d3e4f5a6b",
	)
	rutId := helpers.CrearPorPost(
		t,
		rutaDocumentoSoporte,
		tablaDocumentoSoporte,
		rut,
	)

	duplicado := cuerpoDocumentoSoporte(
		t,
		proveedor.Id,
		"RUT",
		"6f2b6c1e-8a4d-4f5e-9b7a-1c2d3e4f5a6b",
	)
	helpers.VerificarError(
		t,
		helpers.Peticion(http.MethodPost, rutaDocumentoSoporte+"/", helpers.JSON(t, duplicado)),
		http.StatusBadRequest,
	)

	rup := cuerpoDocumentoSoporte(
		t,
		proveedor.Id,
		"RUP",
		"7f2b6c1e-8a4d-4f5e-9b7a-1c2d3e4f5a6b",
	)
	helpers.CrearPorPost(
		t,
		rutaDocumentoSoporte,
		tablaDocumentoSoporte,
		rup,
	)

	lista := helpers.ConsultarGetAll(
		t,
		rutaDocumentoSoporte,
		fmt.Sprintf(
			"query=proveedor_id:%d,tipo_documento_id:207,tipo_soporte:RUT,activo:true",
			proveedor.Id,
		),
	)
	if len(lista) != 1 || !helpers.ContieneId(lista, rutId) {
		t.Fatalf("se esperaba un único RUT activo para el proveedor %d y se obtuvo %+v", proveedor.Id, lista)
	}
}

func TestDocumentoReactivacionTipoSoporte(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	proveedor := helpers.CrearProveedor(t)
	cuerpo := cuerpoDocumentoSoporte(
		t,
		proveedor.Id,
		"DECLARACION_RENTA",
		"8f2b6c1e-8a4d-4f5e-9b7a-1c2d3e4f5a6b",
	)
	id := helpers.CrearPorPost(
		t,
		rutaDocumentoSoporte,
		tablaDocumentoSoporte,
		cuerpo,
	)

	helpers.VerificarExito(
		t,
		helpers.Peticion(
			http.MethodDelete,
			fmt.Sprintf("%s/%d", rutaDocumentoSoporte, id),
			"",
		),
		http.StatusOK,
	)

	actual := helpers.ProbarGetOne(t, rutaDocumentoSoporte, id)
	delete(actual, "FechaCreacion")
	delete(actual, "FechaModificacion")
	actual["Activo"] = true
	actual["Enlace"] = "9f2b6c1e-8a4d-4f5e-9b7a-1c2d3e4f5a6b"

	helpers.VerificarExito(
		t,
		helpers.Peticion(
			http.MethodPut,
			fmt.Sprintf("%s/%d", rutaDocumentoSoporte, id),
			helpers.JSON(t, actual),
		),
		http.StatusOK,
	)

	reactivado := helpers.ProbarGetOne(t, rutaDocumentoSoporte, id)
	if reactivado["Activo"] != true {
		t.Errorf("se esperaba Activo=true tras la reactivación y se obtuvo %v", reactivado["Activo"])
	}
	if reactivado["Enlace"] != actual["Enlace"] {
		t.Errorf("se esperaba el nuevo Enlace %v y se obtuvo %v", actual["Enlace"], reactivado["Enlace"])
	}
}
