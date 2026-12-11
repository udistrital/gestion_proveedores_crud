package models

import (
	"fmt"
	"reflect"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

type Proveedor struct {
	Id                    int       `orm:"column(id);pk;auto"`
	TipoProveedor         int       `orm:"column(tipo_proveedor)"`
	DescripcionPortafolio *string   `orm:"column(descripcion_portafolio);null"`
	Consentimiento        *bool     `orm:"column(consentimiento);null"`
	TerceroId             *int      `orm:"column(tercero_id)"`
	Activo                bool      `orm:"column(activo)"`
	FechaCreacion         time.Time `orm:"column(fecha_creacion);type(timestamp without time zone)"`
	UsuarioCreacionId     *int      `orm:"column(usuario_creacion_id);null"`
	FechaModificacion     time.Time `orm:"column(fecha_modificacion);type(timestamp without time zone);null"`
	UsuarioModificacionId int       `orm:"column(usuario_modificacion_id);null"`
}

func (t *Proveedor) TableName() string {
	return "proveedor"
}

func init() {
	orm.RegisterModel(new(Proveedor))
}

// AddProveedor insert a new Proveedor into database and returns
// last inserted Id on success.
func AddProveedor(m *Proveedor) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

// GetProveedorById retrieves Proveedor by Id. Returns error if
// Id doesn't exist
func GetProveedorById(id int) (v *Proveedor, err error) {
	o := orm.NewOrm()
	v = &Proveedor{Id: id}
	if err = o.Read(v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllProveedor retrieves all Proveedor matches certain condition. Returns empty list if
// no records exist
// Total is the number of records matching the query filters, ignoring offset and limit.
func GetAllProveedor(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, total int64, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(Proveedor)).RelatedSel()
	// query k=v: los nombres de campo se validan contra el modelo (ErrFiltroInvalido) y los
	// valores con | se separan en construirCondicion
	cond, err := construirCondicion(reflect.TypeOf(Proveedor{}), query)
	if err != nil {
		return nil, 0, err
	}
	qs = qs.SetCond(cond)
	// order by: sortby sin order se ordena ascendente; los campos inválidos y el order
	// incorrecto se rechazan con ErrSortInvalido antes de consultar la base de datos
	sortFields, err := construirOrden(reflect.TypeOf(Proveedor{}), sortby, order)
	if err != nil {
		return nil, 0, err
	}

	total, err = qs.Count()
	if err != nil {
		return nil, 0, err
	}
	var l []Proveedor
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

// UpdateProveedor updates Proveedor by Id and returns error if
// the record to be updated doesn't exist
func UpdateProveedorById(m *Proveedor, columnas ...string) (err error) {
	o := orm.NewOrm()
	v := Proveedor{Id: m.Id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if len(columnas) == 0 {
			columnas = []string{"TipoProveedor", "DescripcionPortafolio", "Consentimiento", "TerceroId", "Activo",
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

// DeleteProveedor deletes Proveedor by Id and returns error if
// the record to be deleted doesn't exist
func DeleteProveedor(id int) (err error) {
	o := orm.NewOrm()
	v := Proveedor{Id: id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&Proveedor{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
