// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package integracion

import (
	"testing"

	"github.com/udistrital/gestion_personas_crud/tests/helpers"
)

// Pruebas del controlador ProveedorController (/v1/proveedor).

const (
	rutaProveedor  = "/v1/proveedor"
	tablaProveedor = "proveedor"
)

// cuerpoPostProveedor retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente y un Id (lo asigna la base de datos).
func cuerpoPostProveedor(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoProveedor(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	cuerpo["Id"] = helpers.IdInexistente
	return cuerpo
}

func TestProveedorPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id lo asigna la base de datos (autoincremental) y se ignora el enviado
	id := helpers.CrearPorPost(t, rutaProveedor, tablaProveedor, cuerpoPostProveedor(t))
	id2 := helpers.CrearPorPost(t, rutaProveedor, tablaProveedor, cuerpoPostProveedor(t))
	if id <= 0 || id == helpers.IdInexistente || id2 <= id {
		t.Errorf("Se esperaban Id autoincrementales asignados por la base de datos y se obtuvo %d y %d", id, id2)
	}

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaProveedor, id)

	helpers.ProbarPostInvalido(t, rutaProveedor)
	t.Log("TestProveedorPost Finalizado Correctamente (OK)")
}

func TestProveedorGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearProveedor(t)
	helpers.ProbarGetOne(t, rutaProveedor, creado.Id)

	helpers.ProbarGetOneInexistente(t, rutaProveedor)
	t.Log("TestProveedorGetOne Finalizado Correctamente (OK)")
}

func TestProveedorGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearProveedor(t)
	helpers.ProbarGetAll(t, rutaProveedor, tablaProveedor, creado.Id)
	t.Log("TestProveedorGetAll Finalizado Correctamente (OK)")
}

func TestProveedorPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearProveedor(t)
	helpers.ProbarPut(t, rutaProveedor, tablaProveedor, creado.Id, "TipoProveedor", 2, "tipo_proveedor")
	t.Log("TestProveedorPut Finalizado Correctamente (OK)")
}

func TestProveedorDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearProveedor(t)
	helpers.ProbarDelete(t, rutaProveedor, tablaProveedor, creado.Id)
	t.Log("TestProveedorDelete Finalizado Correctamente (OK)")
}

// El campo DescripcionPortafolio es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorDescripcionPortafolioOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedor(t)
	delete(cuerpo, "DescripcionPortafolio")
	id := helpers.CrearPorPost(t, rutaProveedor, tablaProveedor, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedor, id); dato["DescripcionPortafolio"] != nil {
		t.Error("Se esperaba DescripcionPortafolio nulo al omitirlo y se obtuvo", dato["DescripcionPortafolio"])
	}
	if valor := helpers.Fila(t, tablaProveedor, id)["descripcion_portafolio"]; valor != nil {
		t.Error("Se esperaba descripcion_portafolio NULL en la base de datos al omitir DescripcionPortafolio y se obtuvo", valor)
	}
	t.Log("TestProveedorDescripcionPortafolioOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorDescripcionPortafolioOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedor(t)
	cuerpo["DescripcionPortafolio"] = nil
	id := helpers.CrearPorPost(t, rutaProveedor, tablaProveedor, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedor, id); dato["DescripcionPortafolio"] != nil {
		t.Error("Se esperaba DescripcionPortafolio nulo al enviar null y se obtuvo", dato["DescripcionPortafolio"])
	}
	if valor := helpers.Fila(t, tablaProveedor, id)["descripcion_portafolio"]; valor != nil {
		t.Error("Se esperaba descripcion_portafolio NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorDescripcionPortafolioOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo Consentimiento es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorConsentimientoOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedor(t)
	delete(cuerpo, "Consentimiento")
	id := helpers.CrearPorPost(t, rutaProveedor, tablaProveedor, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedor, id); dato["Consentimiento"] != nil {
		t.Error("Se esperaba Consentimiento nulo al omitirlo y se obtuvo", dato["Consentimiento"])
	}
	if valor := helpers.Fila(t, tablaProveedor, id)["consentimiento"]; valor != nil {
		t.Error("Se esperaba consentimiento NULL en la base de datos al omitir Consentimiento y se obtuvo", valor)
	}
	t.Log("TestProveedorConsentimientoOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorConsentimientoOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedor(t)
	cuerpo["Consentimiento"] = nil
	id := helpers.CrearPorPost(t, rutaProveedor, tablaProveedor, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedor, id); dato["Consentimiento"] != nil {
		t.Error("Se esperaba Consentimiento nulo al enviar null y se obtuvo", dato["Consentimiento"])
	}
	if valor := helpers.Fila(t, tablaProveedor, id)["consentimiento"]; valor != nil {
		t.Error("Se esperaba consentimiento NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorConsentimientoOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo TerceroId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorTerceroIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedor(t)
	delete(cuerpo, "TerceroId")
	id := helpers.CrearPorPost(t, rutaProveedor, tablaProveedor, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedor, id); dato["TerceroId"] != nil {
		t.Error("Se esperaba TerceroId nulo al omitirlo y se obtuvo", dato["TerceroId"])
	}
	if valor := helpers.Fila(t, tablaProveedor, id)["tercero_id"]; valor != nil {
		t.Error("Se esperaba tercero_id NULL en la base de datos al omitir TerceroId y se obtuvo", valor)
	}
	t.Log("TestProveedorTerceroIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorTerceroIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedor(t)
	cuerpo["TerceroId"] = nil
	id := helpers.CrearPorPost(t, rutaProveedor, tablaProveedor, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedor, id); dato["TerceroId"] != nil {
		t.Error("Se esperaba TerceroId nulo al enviar null y se obtuvo", dato["TerceroId"])
	}
	if valor := helpers.Fila(t, tablaProveedor, id)["tercero_id"]; valor != nil {
		t.Error("Se esperaba tercero_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorTerceroIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestProveedorUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedor(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaProveedor, tablaProveedor, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedor, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaProveedor, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestProveedorUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestProveedorUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostProveedor(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaProveedor, tablaProveedor, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaProveedor, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaProveedor, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestProveedorUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
