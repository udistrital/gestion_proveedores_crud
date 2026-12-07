// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias del POST de ActividadEconomicaProveedorController (/v1/actividad_economica_proveedor), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaActividadEconomicaProveedor = "/v1/actividad_economica_proveedor"

// ejemploActividadEconomicaProveedor retorna la entidad con todos sus campos de ejemplo.
func ejemploActividadEconomicaProveedor() *models.ActividadEconomicaProveedor {
	return &models.ActividadEconomicaProveedor{
		ProveedorId:           &models.Proveedor{Id: 1},
		ActividadEconomicaId:  1,
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	}
}

func cuerpoActividadEconomicaProveedor(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploActividadEconomicaProveedor())
}

// TestPostActividadEconomicaProveedorOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostActividadEconomicaProveedorOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoActividadEconomicaProveedor(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaActividadEconomicaProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostActividadEconomicaProveedorOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostActividadEconomicaProveedorOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoActividadEconomicaProveedor(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaActividadEconomicaProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostActividadEconomicaProveedorOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostActividadEconomicaProveedorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploActividadEconomicaProveedor()
	helpers.ProbarPostOpcionales(t, rutaActividadEconomicaProveedor, cuerpoActividadEconomicaProveedor(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetActividadEconomicaProveedorOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetActividadEconomicaProveedorOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaActividadEconomicaProveedor, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetActividadEconomicaProveedorOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetActividadEconomicaProveedorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploActividadEconomicaProveedor()
	helpers.ProbarGetOpcionales(t, rutaActividadEconomicaProveedor, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutActividadEconomicaProveedorOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutActividadEconomicaProveedorOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoActividadEconomicaProveedor(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPutOpcionales(t, rutaActividadEconomicaProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutActividadEconomicaProveedorOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutActividadEconomicaProveedorOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoActividadEconomicaProveedor(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaActividadEconomicaProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutActividadEconomicaProveedorOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutActividadEconomicaProveedorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploActividadEconomicaProveedor()
	helpers.ProbarPutOpcionales(t, rutaActividadEconomicaProveedor, cuerpoActividadEconomicaProveedor(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}
