package models

import (
	"fmt"
	"reflect"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

type PersonaJuridicaTipoEntidad struct {
	Id                    int                `orm:"column(id);pk;auto"`
	NombrePerfilEntidad   *string            `orm:"column(nombre_perfil_entidad);null"`
	TipoEntidadId         int                `orm:"column(tipo_entidad_id)"`
	PersonaJuridicaId     *ProveedorJuridico `orm:"column(persona_juridica_id);rel(fk)"`
	Activo                bool               `orm:"column(activo)"`
	FechaCreacion         time.Time          `orm:"column(fecha_creacion);type(timestamp without time zone)"`
	UsuarioCreacionId     *int               `orm:"column(usuario_creacion_id);null"`
	FechaModificacion     time.Time          `orm:"column(fecha_modificacion);type(timestamp without time zone);null"`
	UsuarioModificacionId int                `orm:"column(usuario_modificacion_id);null"`
}

func (t *PersonaJuridicaTipoEntidad) TableName() string {
	return "persona_juridica_tipo_entidad"
}

func init() {
	orm.RegisterModel(new(PersonaJuridicaTipoEntidad))
}

// AddPersonaJuridicaTipoEntidad insert a new PersonaJuridicaTipoEntidad into database and returns
// last inserted Id on success.
func AddPersonaJuridicaTipoEntidad(m *PersonaJuridicaTipoEntidad) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

// GetPersonaJuridicaTipoEntidadById retrieves PersonaJuridicaTipoEntidad by Id. Returns error if
// Id doesn't exist
func GetPersonaJuridicaTipoEntidadById(id int) (v *PersonaJuridicaTipoEntidad, err error) {
	o := orm.NewOrm()
	v = &PersonaJuridicaTipoEntidad{}
	// RelatedSel expande las FK, igual que en GetAllPersonaJuridicaTipoEntidad
	if err = o.QueryTable(new(PersonaJuridicaTipoEntidad)).Filter("Id", id).RelatedSel().One(v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllPersonaJuridicaTipoEntidad retrieves all PersonaJuridicaTipoEntidad matches certain condition. Returns empty list if
// no records exist
// Total is the number of records matching the query filters, ignoring offset and limit.
func GetAllPersonaJuridicaTipoEntidad(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, total int64, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(PersonaJuridicaTipoEntidad)).RelatedSel()
	// query k=v: los nombres de campo se validan contra el modelo (ErrFiltroInvalido) y los
	// valores con | se separan en construirCondicion
	cond, err := construirCondicion(reflect.TypeOf(PersonaJuridicaTipoEntidad{}), query)
	if err != nil {
		return nil, 0, err
	}
	qs = qs.SetCond(cond)
	// order by: sortby sin order se ordena ascendente; los campos inválidos y el order
	// incorrecto se rechazan con ErrSortInvalido antes de consultar la base de datos
	sortFields, err := construirOrden(reflect.TypeOf(PersonaJuridicaTipoEntidad{}), sortby, order)
	if err != nil {
		return nil, 0, err
	}

	total, err = qs.Count()
	if err != nil {
		return nil, 0, err
	}
	var l []PersonaJuridicaTipoEntidad
	qs = qs.OrderBy(sortFields...)
	if _, err = qs.Limit(limit, offset).All(&l, fields...); err == nil {
		if len(fields) == 0 {
			for _, v := range l {
				ml = append(ml, v)
			}
		} else {
			// trim unused fields
			for _, v := range l {
				m := make(map[string]interface{})
				val := reflect.ValueOf(v)
				for _, fname := range fields {
					m[fname] = val.FieldByName(fname).Interface()
				}
				ml = append(ml, m)
			}
		}
		return ml, total, nil
	}
	return nil, 0, err
}

// UpdatePersonaJuridicaTipoEntidad updates PersonaJuridicaTipoEntidad by Id and returns error if
// the record to be updated doesn't exist
func UpdatePersonaJuridicaTipoEntidadById(m *PersonaJuridicaTipoEntidad, columnas ...string) (err error) {
	o := orm.NewOrm()
	v := PersonaJuridicaTipoEntidad{Id: m.Id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if len(columnas) == 0 {
			columnas = []string{"NombrePerfilEntidad", "TipoEntidadId", "PersonaJuridicaId", "Activo",
				"FechaModificacion", "UsuarioModificacionId"}
			// usuario_creacion_id solo se asigna cuando el almacenado es null (D1); con valor no cambia (D2)
			if v.UsuarioCreacionId == nil && m.UsuarioCreacionId != nil {
				columnas = append(columnas, "UsuarioCreacionId")
			}
		}
		if num, err = o.Update(m, columnas...); err == nil {
			fmt.Println("Number of records updated in database:", num)
		}
	}
	return
}

// DeletePersonaJuridicaTipoEntidad deletes PersonaJuridicaTipoEntidad by Id and returns error if
// the record to be deleted doesn't exist
func DeletePersonaJuridicaTipoEntidad(id int) (err error) {
	o := orm.NewOrm()
	v := PersonaJuridicaTipoEntidad{Id: id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&PersonaJuridicaTipoEntidad{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
