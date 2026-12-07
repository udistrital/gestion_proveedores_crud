// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias del POST de PerfilProveedorController (/v1/perfil_proveedor), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaPerfilProveedor = "/v1/perfil_proveedor"

// ejemploPerfilProveedor retorna la entidad con todos sus campos de ejemplo.
func ejemploPerfilProveedor() *models.PerfilProveedor {
	return &models.PerfilProveedor{
		PerfilId:              1,
		ProveedorId:           &models.Proveedor{Id: 1},
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	}
}

func cuerpoPerfilProveedor(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploPerfilProveedor())
}

// TestPostPerfilProveedorOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostPerfilProveedorOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoPerfilProveedor(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaPerfilProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostPerfilProveedorOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostPerfilProveedorOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoPerfilProveedor(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaPerfilProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostPerfilProveedorOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostPerfilProveedorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploPerfilProveedor()
	helpers.ProbarPostOpcionales(t, rutaPerfilProveedor, cuerpoPerfilProveedor(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetPerfilProveedorOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetPerfilProveedorOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaPerfilProveedor, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetPerfilProveedorOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetPerfilProveedorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploPerfilProveedor()
	helpers.ProbarGetOpcionales(t, rutaPerfilProveedor, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutPerfilProveedorOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutPerfilProveedorOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoPerfilProveedor(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPutOpcionales(t, rutaPerfilProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutPerfilProveedorOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutPerfilProveedorOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoPerfilProveedor(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaPerfilProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutPerfilProveedorOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutPerfilProveedorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploPerfilProveedor()
	helpers.ProbarPutOpcionales(t, rutaPerfilProveedor, cuerpoPerfilProveedor(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}
