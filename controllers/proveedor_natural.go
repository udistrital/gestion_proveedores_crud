package controllers

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/beego/beego/v2/client/orm"
	"strconv"
	"strings"

	"github.com/udistrital/gestion_personas_crud/models"
	"github.com/udistrital/utils_oas/time_bogota"

	beeLogger "github.com/beego/bee/v2/logger"
	beego "github.com/beego/beego/v2/server/web"
)

// ProveedorNaturalController operations for ProveedorNatural
type ProveedorNaturalController struct {
	beego.Controller
}

// URLMapping ...
func (c *ProveedorNaturalController) URLMapping() {
	c.Mapping("Post", c.Post)
	c.Mapping("GetOne", c.GetOne)
	c.Mapping("GetAll", c.GetAll)
	c.Mapping("Put", c.Put)
	c.Mapping("Patch", c.Patch)
	c.Mapping("Delete", c.Delete)
}

// Post ...
// @Title Post
// @Description create ProveedorNatural
// @Param	body		body 	models.ProveedorNatural	true		"body for ProveedorNatural content"
// @Success 201 {int} models.ProveedorNatural
// @Failure 400 the request contains incorrect syntax
// @router / [post]
func (c *ProveedorNaturalController) Post() {
	var v models.ProveedorNatural
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err == nil {
		if v.Id <= 0 {
			c.Data["message"] = "Error service POST: Id must be a positive Id of an existing proveedor"
			c.Abort("400")
			c.ServeJSON()
			return
		}

		if _, err := models.GetProveedorById(v.Id); err != nil {
			beeLogger.Log.Error(err.Error())

			if errors.Is(err, orm.ErrNoRows) {
				c.Data["message"] = "Error service POST: The referenced proveedor does not exist"
				c.Abort("400")
			} else {
				c.Data["message"] = "Error service POST: database query failed"
				c.Abort("500")
			}

			c.ServeJSON()
			return
		}

		v.Activo = true
		v.FechaCreacion = time_bogota.Tiempo_bogota()
		v.FechaModificacion = time_bogota.Tiempo_bogota()
		if _, err := models.AddProveedorNatural(&v); err == nil {
			c.Ctx.Output.SetStatus(201)
			c.Data["json"] = map[string]interface{}{"Success": true, "Status": "201", "Message": "Registration successful", "Data": v}
		} else {
			beeLogger.Log.Error(err.Error())
			c.Data["message"] = "Error service POST: The request contains an incorrect data type or an invalid parameter"
			c.Abort("400")
		}
	} else {
		beeLogger.Log.Error(err.Error())
		c.Data["message"] = "Error service POST: The request contains an incorrect data type or an invalid parameter"
		c.Abort("400")
	}
	c.ServeJSON()
}

// GetOne ...
// @Title Get One
// @Description get ProveedorNatural by id
// @Param	id		path 	string	true		"The key for staticblock"
// @Success 200 {object} models.ProveedorNatural
// @Failure 404 not found resource
// @router /:id [get]
func (c *ProveedorNaturalController) GetOne() {
	idStr := c.Ctx.Input.Param(":id")
	id, _ := strconv.Atoi(idStr)
	v, err := models.GetProveedorNaturalById(id)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		c.Data["message"] = "Error service GetOne: The request contains an incorrect parameter or no record exists"
		c.Abort("404")
	} else {
		c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Request successful", "Data": v}
	}
	c.ServeJSON()
}

// GetAll ...
// @Title Get All
// @Description get ProveedorNatural
// @Param	query	query	string	false	"Filter. e.g. col1:v1,col2:v2 ..."
// @Param	fields	query	string	false	"Fields returned. e.g. col1,col2 ..."
// @Param	sortby	query	string	false	"Sorted-by fields. e.g. col1,col2 ..."
// @Param	order	query	string	false	"Order corresponding to each sortby field, if single value, apply to all sortby fields. e.g. desc,asc ..."
// @Param	limit	query	string	false	"Limit the size of result set. Must be an integer"
// @Param	offset	query	string	false	"Start position of result set. Must be an integer"
// @Success 200 {object} models.ProveedorNatural
// @Failure 404 not found resource
// @router / [get]
func (c *ProveedorNaturalController) GetAll() {
	var fields []string
	var sortby []string
	var order []string
	var query = make(map[string]string)
	var limit int64 = 10
	var offset int64

	// fields: col1,col2,entity.col3
	if v := c.GetString("fields"); v != "" {
		fields = strings.Split(v, ",")
	}
	// limit: 10 (default is 10)
	if v, err := c.GetInt64("limit"); err == nil {
		limit = v
	}
	// offset: 0 (default is 0)
	if v, err := c.GetInt64("offset"); err == nil {
		offset = v
	}
	// sortby: col1,col2
	if v := c.GetString("sortby"); v != "" {
		sortby = strings.Split(v, ",")
	}
	// order: desc,asc
	if v := c.GetString("order"); v != "" {
		order = strings.Split(v, ",")
	}
	// query: k:v,k:v
	if v := c.GetString("query"); v != "" {
		for _, cond := range strings.Split(v, ",") {
			kv := strings.SplitN(cond, ":", 2)
			if len(kv) != 2 {
				c.Ctx.Output.SetStatus(400)
				c.Data["json"] = map[string]interface{}{"Success": false, "Status": "400", "Message": "Error service GetAll: invalid query parameter. Expected format: query=campo:valor,campo2:valor2", "Data": nil}
				c.ServeJSON()
				return
			}
			k, v := kv[0], kv[1]
			query[k] = v
		}
	}

	l, err := models.GetAllProveedorNatural(query, fields, sortby, order, offset, limit)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		c.Data["message"] = "Error service GetAll: The request contains an incorrect parameter or no record exists"
		c.Abort("404")
	} else {
		if l == nil {
			l = []interface{}{}
		}
		c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Request successful", "Data": l}
	}
	c.ServeJSON()
}

// Put ...
// @Title Put
// @Description update the ProveedorNatural
// @Param	id		path 	string	true		"The id you want to update"
// @Param	body		body 	models.ProveedorNatural	true		"body for ProveedorNatural content"
// @Success 200 {object} models.ProveedorNatural
// @Failure 400 the request contains incorrect syntax
// @router /:id [put]
func (c *ProveedorNaturalController) Put() {
	id, err := strconv.Atoi(c.Ctx.Input.Param(":id"))
	if err != nil || id <= 0 {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  "400",
			"Message": "Error service Put: invalid proveedor natural ID",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	existing, err := models.GetProveedorNaturalById(id)
	if err != nil {
		beeLogger.Log.Error(err.Error())

		status := 500
		message := "Error service Put: database query failed"

		if errors.Is(err, orm.ErrNoRows) {
			status = 404
			message = "Error service Put: proveedor natural not found"
		}

		c.Ctx.Output.SetStatus(status)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  strconv.Itoa(status),
			"Message": message,
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	var payload map[string]json.RawMessage
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &payload); err != nil || len(payload) == 0 {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  "400",
			"Message": "Error service Put: invalid or empty JSON body",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	for key, rawID := range payload {
		if strings.EqualFold(key, "id") {
			var bodyID int
			if err := json.Unmarshal(rawID, &bodyID); err != nil || bodyID != id {
				c.Ctx.Output.SetStatus(400)
				c.Data["json"] = map[string]interface{}{
					"Success": false,
					"Status":  "400",
					"Message": "Error service Put: the ID cannot be modified",
					"Data":    nil,
				}
				c.ServeJSON()
				return
			}
		}
	}

	protectedFields := map[string]bool{
		"fecha_creacion":          true,
		"fechacreacion":           true,
		"fecha_modificacion":      true,
		"fechamodificacion":       true,
		"usuario_modificacion_id": true,
		"usuariomodificacionid":   true,
		"activo":                  true,
	}

	for key := range payload {
		if protectedFields[strings.ToLower(key)] {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{
				"Success": false,
				"Status":  "400",
				"Message": "Error service Put: field cannot be modified: " + key,
				"Data":    nil,
			}
			c.ServeJSON()
			return
		}
	}

	goFields := map[string]string{
		"id":                                   "Id",
		"paisnacimientoid":                     "PaisNacimientoId",
		"pais_nacimiento_id":                   "PaisNacimientoId",
		"cargo":                                "Cargo",
		"medicinaprepagada":                    "MedicinaPrepagada",
		"medicina_prepagada":                   "MedicinaPrepagada",
		"valoruvtprepagada":                    "ValorUvtPrepagada",
		"valor_uvt_prepagada":                  "ValorUvtPrepagada",
		"interesviviendaafc":                   "InteresViviendaAfc",
		"interes_vivienda_afc":                 "InteresViviendaAfc",
		"dependientehijomejoredad":             "DependienteHijoMejorEdad",
		"dependiente_hijo_mejor_edad":          "DependienteHijoMejorEdad",
		"dependientehijomenos23estudiando":     "DependienteHijoMenos23Estudiando",
		"dependiente_hijo_menos23_estudiando":  "DependienteHijoMenos23Estudiando",
		"dependientehijomas23discapacitado":    "DependienteHijoMas23Discapacitado",
		"dependiente_hijo_mas23_discapacitado": "DependienteHijoMas23Discapacitado",
		"dependienteconyuge":                   "DependienteConyuge",
		"dependiente_conyuge":                  "DependienteConyuge",
		"dependientepadreohermano":             "DependientePadreOHermano",
		"dependiente_padre_o_hermano":          "DependientePadreOHermano",
		"pensionado":                           "Pensionado",
		"valorafc":                             "ValorAfc",
		"valor_afc":                            "ValorAfc",
		"responsableiva":                       "ResponsableIva",
		"responsable_iva":                      "ResponsableIva",
		"residecolombia":                       "ResideColombia",
		"reside_colombia":                      "ResideColombia",
		"pensionvoluntaria":                    "PensionVoluntaria",
		"pension_voluntaria":                   "PensionVoluntaria",
		"valorpensionvoluntaria":               "ValorPensionVoluntaria",
		"valor_pension_voluntaria":             "ValorPensionVoluntaria",
		"experiencialaboral":                   "ExperienciaLaboral",
		"experiencia_laboral":                  "ExperienciaLaboral",
		"experienciaprofesional":               "ExperienciaProfesional",
		"experiencia_profesional":              "ExperienciaProfesional",
	}

	canonicalPayload := make(map[string]json.RawMessage)
	seenFields := make(map[string]bool)

	for key, rawValue := range payload {
		field, allowed := goFields[strings.ToLower(key)]
		if !allowed {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{
				"Success": false,
				"Status":  "400",
				"Message": "Error service Put: unknown field: " + key,
				"Data":    nil,
			}
			c.ServeJSON()
			return
		}

		if bytes.Equal(bytes.TrimSpace(rawValue), []byte("null")) {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{
				"Success": false,
				"Status":  "400",
				"Message": "Error service Put: null values are not allowed",
				"Data":    nil,
			}
			c.ServeJSON()
			return
		}

		if field == "Id" {
			continue
		}

		if seenFields[field] {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{
				"Success": false,
				"Status":  "400",
				"Message": "Error service Put: duplicated field: " + field,
				"Data":    nil,
			}
			c.ServeJSON()
			return
		}

		seenFields[field] = true
		canonicalPayload[field] = rawValue
	}

	canonicalJSON, err := json.Marshal(canonicalPayload)
	if err != nil {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  "400",
			"Message": "Error service Put: invalid JSON fields",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	fechaCreacionOriginal := existing.FechaCreacion

	if err := json.Unmarshal(canonicalJSON, existing); err != nil {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  "400",
			"Message": "Error service Put: invalid field value or data type",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	existing.Id = id
	existing.FechaCreacion = fechaCreacionOriginal
	existing.FechaModificacion = time_bogota.Tiempo_bogota()

	if err := models.UpdateProveedorNaturalById(existing); err != nil {
		beeLogger.Log.Error(err.Error())
		c.Ctx.Output.SetStatus(500)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  "500",
			"Message": "Error service Put: update failed",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	updated, err := models.GetProveedorNaturalById(id)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		c.Ctx.Output.SetStatus(500)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  "500",
			"Message": "Error service Put: could not retrieve updated record",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	c.Ctx.Output.SetStatus(200)
	c.Data["json"] = map[string]interface{}{
		"Success": true,
		"Status":  "200",
		"Message": "Update successful",
		"Data":    updated,
	}
	c.ServeJSON()
}

// Delete ...
// @Title Delete
// @Description delete the ProveedorNatural
// @Param	id		path 	string	true		"The id you want to delete"
// @Success 200 {string} delete success!
// @Failure 404 not found resource
// @router /:id [delete]
func (c *ProveedorNaturalController) Delete() {
	id, err := strconv.Atoi(c.Ctx.Input.Param(":id"))
	if err != nil || id <= 0 {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  "400",
			"Message": "Error service Delete: invalid proveedor natural ID",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	existing, err := models.GetProveedorNaturalById(id)
	if err != nil {
		beeLogger.Log.Error(err.Error())

		status := 500
		message := "Error service Delete: database query failed"

		if errors.Is(err, orm.ErrNoRows) {
			status = 404
			message = "Error service Delete: proveedor natural not found"
		}

		c.Ctx.Output.SetStatus(status)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  strconv.Itoa(status),
			"Message": message,
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	existing.Activo = false
	existing.FechaModificacion = time_bogota.Tiempo_bogota()

	if err := models.UpdateProveedorNaturalFields(
		existing,
		[]string{"activo", "fecha_modificacion"},
	); err != nil {
		beeLogger.Log.Error(err.Error())
		c.Ctx.Output.SetStatus(500)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  "500",
			"Message": "Error service Delete: update failed",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	updated, err := models.GetProveedorNaturalById(id)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		c.Ctx.Output.SetStatus(500)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  "500",
			"Message": "Error service Delete: could not retrieve updated record",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	c.Ctx.Output.SetStatus(200)
	c.Data["json"] = map[string]interface{}{
		"Success": true,
		"Status":  "200",
		"Message": "Delete successful",
		"Data":    updated,
	}
	c.ServeJSON()
}

// Patch updates only the fields provided in the request body.
// @Title Patch
// @Description partially update ProveedorNatural
// @Param id path string true "The id you want to update"
// @Param body body object true "Fields to update"
// @Success 200 {object} models.ProveedorNatural
// @Failure 400 invalid request
// @Failure 404 record not found
// @router /:id [patch]
func (c *ProveedorNaturalController) Patch() {
	id, err := strconv.Atoi(c.Ctx.Input.Param(":id"))
	if err != nil || id <= 0 {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  "400",
			"Message": "Error service Patch: invalid proveedor natural ID",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	var payload map[string]json.RawMessage
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &payload); err != nil || len(payload) == 0 {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  "400",
			"Message": "Error service Patch: invalid or empty JSON body",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	// Map both Go field names and PostgreSQL column names to ORM columns.
	patchFields := map[string]string{
		"PaisNacimientoId":                     "pais_nacimiento_id",
		"pais_nacimiento_id":                   "pais_nacimiento_id",
		"Cargo":                                "cargo",
		"cargo":                                "cargo",
		"MedicinaPrepagada":                    "medicina_prepagada",
		"medicina_prepagada":                   "medicina_prepagada",
		"ValorUvtPrepagada":                    "valor_uvt_prepagada",
		"valor_uvt_prepagada":                  "valor_uvt_prepagada",
		"InteresViviendaAfc":                   "interes_vivienda_afc",
		"interes_vivienda_afc":                 "interes_vivienda_afc",
		"DependienteHijoMejorEdad":             "dependiente_hijo_mejor_edad",
		"dependiente_hijo_mejor_edad":          "dependiente_hijo_mejor_edad",
		"DependienteHijoMenos23Estudiando":     "dependiente_hijo_menos23_estudiando",
		"dependiente_hijo_menos23_estudiando":  "dependiente_hijo_menos23_estudiando",
		"DependienteHijoMas23Discapacitado":    "dependiente_hijo_mas23_discapacitado",
		"dependiente_hijo_mas23_discapacitado": "dependiente_hijo_mas23_discapacitado",
		"DependienteConyuge":                   "dependiente_conyuge",
		"dependiente_conyuge":                  "dependiente_conyuge",
		"DependientePadreOHermano":             "dependiente_padre_o_hermano",
		"dependiente_padre_o_hermano":          "dependiente_padre_o_hermano",
		"Pensionado":                           "pensionado",
		"pensionado":                           "pensionado",
		"ValorAfc":                             "valor_afc",
		"valor_afc":                            "valor_afc",
		"ResponsableIva":                       "responsable_iva",
		"responsable_iva":                      "responsable_iva",
		"ResideColombia":                       "reside_colombia",
		"reside_colombia":                      "reside_colombia",
		"PensionVoluntaria":                    "pension_voluntaria",
		"pension_voluntaria":                   "pension_voluntaria",
		"ValorPensionVoluntaria":               "valor_pension_voluntaria",
		"valor_pension_voluntaria":             "valor_pension_voluntaria",
		"ExperienciaLaboral":                   "experiencia_laboral",
		"experiencia_laboral":                  "experiencia_laboral",
		"ExperienciaProfesional":               "experiencia_profesional",
		"experiencia_profesional":              "experiencia_profesional",
	}

	// Convert accepted request keys to Go struct field names for JSON decoding.
	goFields := map[string]string{
		"pais_nacimiento_id":                   "PaisNacimientoId",
		"cargo":                                "Cargo",
		"medicina_prepagada":                   "MedicinaPrepagada",
		"valor_uvt_prepagada":                  "ValorUvtPrepagada",
		"interes_vivienda_afc":                 "InteresViviendaAfc",
		"dependiente_hijo_mejor_edad":          "DependienteHijoMejorEdad",
		"dependiente_hijo_menos23_estudiando":  "DependienteHijoMenos23Estudiando",
		"dependiente_hijo_mas23_discapacitado": "DependienteHijoMas23Discapacitado",
		"dependiente_conyuge":                  "DependienteConyuge",
		"dependiente_padre_o_hermano":          "DependientePadreOHermano",
		"pensionado":                           "Pensionado",
		"valor_afc":                            "ValorAfc",
		"responsable_iva":                      "ResponsableIva",
		"reside_colombia":                      "ResideColombia",
		"pension_voluntaria":                   "PensionVoluntaria",
		"valor_pension_voluntaria":             "ValorPensionVoluntaria",
		"experiencia_laboral":                  "ExperienciaLaboral",
		"experiencia_profesional":              "ExperienciaProfesional",
	}

	canonicalPayload := make(map[string]json.RawMessage)
	columns := make([]string, 0, len(payload))
	seenColumns := make(map[string]bool)

	for key, rawValue := range payload {
		column, allowed := patchFields[key]
		if !allowed {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{
				"Success": false,
				"Status":  "400",
				"Message": "Error service Patch: field not allowed: " + key,
				"Data":    nil,
			}
			c.ServeJSON()
			return
		}

		if bytes.Equal(bytes.TrimSpace(rawValue), []byte("null")) {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{
				"Success": false,
				"Status":  "400",
				"Message": "Error service Patch: null values are not allowed",
				"Data":    nil,
			}
			c.ServeJSON()
			return
		}

		if seenColumns[column] {
			c.Ctx.Output.SetStatus(400)
			c.Data["json"] = map[string]interface{}{
				"Success": false,
				"Status":  "400",
				"Message": "Error service Patch: duplicated field: " + column,
				"Data":    nil,
			}
			c.ServeJSON()
			return
		}

		seenColumns[column] = true
		canonicalPayload[goFields[column]] = rawValue
		columns = append(columns, column)
	}

	existing, err := models.GetProveedorNaturalById(id)
	if err != nil {
		beeLogger.Log.Error(err.Error())

		status := 500
		message := "Error service Patch: database query failed"

		if errors.Is(err, orm.ErrNoRows) {
			status = 404
			message = "Error service Patch: proveedor natural not found"
		}

		c.Ctx.Output.SetStatus(status)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  strconv.Itoa(status),
			"Message": message,
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	canonicalJSON, err := json.Marshal(canonicalPayload)
	if err != nil {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  "400",
			"Message": "Error service Patch: invalid JSON fields",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	if err := json.Unmarshal(canonicalJSON, existing); err != nil {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  "400",
			"Message": "Error service Patch: invalid field value or data type",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	existing.FechaModificacion = time_bogota.Tiempo_bogota()
	columns = append(columns, "fecha_modificacion")

	if err := models.UpdateProveedorNaturalFields(existing, columns); err != nil {
		beeLogger.Log.Error(err.Error())
		c.Ctx.Output.SetStatus(500)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  "500",
			"Message": "Error service Patch: update failed",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	updated, err := models.GetProveedorNaturalById(id)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		c.Ctx.Output.SetStatus(500)
		c.Data["json"] = map[string]interface{}{
			"Success": false,
			"Status":  "500",
			"Message": "Error service Patch: could not retrieve updated record",
			"Data":    nil,
		}
		c.ServeJSON()
		return
	}

	c.Ctx.Output.SetStatus(200)
	c.Data["json"] = map[string]interface{}{
		"Success": true,
		"Status":  "200",
		"Message": "Update successful",
		"Data":    updated,
	}
	c.ServeJSON()
}
