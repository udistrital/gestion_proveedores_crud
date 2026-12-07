// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas unitarias del POST de ProveedorController (/v1/proveedor), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaProveedor = "/v1/proveedor"

// ejemploProveedor retorna la entidad con todos sus campos de ejemplo.
func ejemploProveedor() *models.Proveedor {
	return &models.Proveedor{
		TipoProveedor:         1,
		DescripcionPortafolio: helpers.Ptr("Prueba"),
		Consentimiento:        helpers.Ptr(true),
		TerceroId:             helpers.Ptr(1),
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	}
}

func cuerpoProveedor(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploProveedor())
}

// TestPostProveedorOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostProveedorOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoProveedor(t)
	delete(cuerpo, "DescripcionPortafolio")
	delete(cuerpo, "Consentimiento")
	delete(cuerpo, "TerceroId")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "DescripcionPortafolio", Columna: "descripcion_portafolio", Valor: nil},
		{Campo: "Consentimiento", Columna: "consentimiento", Valor: nil},
		{Campo: "TerceroId", Columna: "tercero_id", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostProveedorOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostProveedorOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoProveedor(t)
	cuerpo["DescripcionPortafolio"] = nil
	cuerpo["Consentimiento"] = nil
	cuerpo["TerceroId"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "DescripcionPortafolio", Columna: "descripcion_portafolio", Valor: nil},
		{Campo: "Consentimiento", Columna: "consentimiento", Valor: nil},
		{Campo: "TerceroId", Columna: "tercero_id", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostProveedorOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostProveedorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploProveedor()
	helpers.ProbarPostOpcionales(t, rutaProveedor, cuerpoProveedor(t), []helpers.CampoOpcional{
		{Campo: "DescripcionPortafolio", Columna: "descripcion_portafolio", Valor: helpers.Desreferenciar(ejemplo.DescripcionPortafolio)},
		{Campo: "Consentimiento", Columna: "consentimiento", Valor: helpers.Desreferenciar(ejemplo.Consentimiento)},
		{Campo: "TerceroId", Columna: "tercero_id", Valor: helpers.Desreferenciar(ejemplo.TerceroId)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetProveedorOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetProveedorOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaProveedor, []helpers.CampoOpcional{
		{Campo: "DescripcionPortafolio", Columna: "descripcion_portafolio", Valor: nil},
		{Campo: "Consentimiento", Columna: "consentimiento", Valor: nil},
		{Campo: "TerceroId", Columna: "tercero_id", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetProveedorOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetProveedorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploProveedor()
	helpers.ProbarGetOpcionales(t, rutaProveedor, []helpers.CampoOpcional{
		{Campo: "DescripcionPortafolio", Columna: "descripcion_portafolio", Valor: helpers.Desreferenciar(ejemplo.DescripcionPortafolio)},
		{Campo: "Consentimiento", Columna: "consentimiento", Valor: helpers.Desreferenciar(ejemplo.Consentimiento)},
		{Campo: "TerceroId", Columna: "tercero_id", Valor: helpers.Desreferenciar(ejemplo.TerceroId)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutProveedorOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutProveedorOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoProveedor(t)
	delete(cuerpo, "DescripcionPortafolio")
	delete(cuerpo, "Consentimiento")
	delete(cuerpo, "TerceroId")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPutOpcionales(t, rutaProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "DescripcionPortafolio", Columna: "descripcion_portafolio", Valor: nil, NoEnviada: false},
		{Campo: "Consentimiento", Columna: "consentimiento", Valor: nil, NoEnviada: false},
		{Campo: "TerceroId", Columna: "tercero_id", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutProveedorOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutProveedorOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoProveedor(t)
	cuerpo["DescripcionPortafolio"] = nil
	cuerpo["Consentimiento"] = nil
	cuerpo["TerceroId"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "DescripcionPortafolio", Columna: "descripcion_portafolio", Valor: nil, NoEnviada: false},
		{Campo: "Consentimiento", Columna: "consentimiento", Valor: nil, NoEnviada: false},
		{Campo: "TerceroId", Columna: "tercero_id", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutProveedorOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutProveedorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploProveedor()
	helpers.ProbarPutOpcionales(t, rutaProveedor, cuerpoProveedor(t), []helpers.CampoOpcional{
		{Campo: "DescripcionPortafolio", Columna: "descripcion_portafolio", Valor: helpers.Desreferenciar(ejemplo.DescripcionPortafolio)},
		{Campo: "Consentimiento", Columna: "consentimiento", Valor: helpers.Desreferenciar(ejemplo.Consentimiento)},
		{Campo: "TerceroId", Columna: "tercero_id", Valor: helpers.Desreferenciar(ejemplo.TerceroId)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}
