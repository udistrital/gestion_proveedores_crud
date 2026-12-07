// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias del POST de EstadoProveedorController (/v1/estado_proveedor), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaEstadoProveedor = "/v1/estado_proveedor"

// ejemploEstadoProveedor retorna la entidad con todos sus campos de ejemplo.
func ejemploEstadoProveedor() *models.EstadoProveedor {
	return &models.EstadoProveedor{
		EstadoId:              helpers.Ptr(1),
		ProveedorId:           &models.Proveedor{Id: 1},
		Observacion:           helpers.Ptr("Prueba"),
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	}
}

func cuerpoEstadoProveedor(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploEstadoProveedor())
}

// TestPostEstadoProveedorOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostEstadoProveedorOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoEstadoProveedor(t)
	delete(cuerpo, "EstadoId")
	delete(cuerpo, "Observacion")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaEstadoProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "EstadoId", Columna: "estado_id", Valor: nil},
		{Campo: "Observacion", Columna: "observacion", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostEstadoProveedorOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostEstadoProveedorOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoEstadoProveedor(t)
	cuerpo["EstadoId"] = nil
	cuerpo["Observacion"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaEstadoProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "EstadoId", Columna: "estado_id", Valor: nil},
		{Campo: "Observacion", Columna: "observacion", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostEstadoProveedorOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostEstadoProveedorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploEstadoProveedor()
	helpers.ProbarPostOpcionales(t, rutaEstadoProveedor, cuerpoEstadoProveedor(t), []helpers.CampoOpcional{
		{Campo: "EstadoId", Columna: "estado_id", Valor: helpers.Desreferenciar(ejemplo.EstadoId)},
		{Campo: "Observacion", Columna: "observacion", Valor: helpers.Desreferenciar(ejemplo.Observacion)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetEstadoProveedorOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetEstadoProveedorOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaEstadoProveedor, []helpers.CampoOpcional{
		{Campo: "EstadoId", Columna: "estado_id", Valor: nil},
		{Campo: "Observacion", Columna: "observacion", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetEstadoProveedorOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetEstadoProveedorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploEstadoProveedor()
	helpers.ProbarGetOpcionales(t, rutaEstadoProveedor, []helpers.CampoOpcional{
		{Campo: "EstadoId", Columna: "estado_id", Valor: helpers.Desreferenciar(ejemplo.EstadoId)},
		{Campo: "Observacion", Columna: "observacion", Valor: helpers.Desreferenciar(ejemplo.Observacion)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutEstadoProveedorOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutEstadoProveedorOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoEstadoProveedor(t)
	delete(cuerpo, "EstadoId")
	delete(cuerpo, "Observacion")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPutOpcionales(t, rutaEstadoProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "EstadoId", Columna: "estado_id", Valor: nil, NoEnviada: false},
		{Campo: "Observacion", Columna: "observacion", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutEstadoProveedorOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutEstadoProveedorOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoEstadoProveedor(t)
	cuerpo["EstadoId"] = nil
	cuerpo["Observacion"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaEstadoProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "EstadoId", Columna: "estado_id", Valor: nil, NoEnviada: false},
		{Campo: "Observacion", Columna: "observacion", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutEstadoProveedorOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutEstadoProveedorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploEstadoProveedor()
	helpers.ProbarPutOpcionales(t, rutaEstadoProveedor, cuerpoEstadoProveedor(t), []helpers.CampoOpcional{
		{Campo: "EstadoId", Columna: "estado_id", Valor: helpers.Desreferenciar(ejemplo.EstadoId)},
		{Campo: "Observacion", Columna: "observacion", Valor: helpers.Desreferenciar(ejemplo.Observacion)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}
