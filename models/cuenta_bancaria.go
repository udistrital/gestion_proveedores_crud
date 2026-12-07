package models

import (
	"fmt"
	"reflect"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

type CuentaBancaria struct {
	Id                     int        `orm:"column(id);pk;auto"`
	TipoCuentaId           int        `orm:"column(tipo_cuenta_id)"`
	NumeroCuenta           string     `orm:"column(numero_cuenta)"`
	EntidadBancariaId      int        `orm:"column(entidad_bancaria_id)"`
	ContactoId             *Contacto  `orm:"column(contacto_id);rel(fk);null"`
	MontoCapitalAutorizado *float64   `orm:"column(monto_capital_autorizado);null"`
	ProveedorId            *Proveedor `orm:"column(proveedor_id);rel(fk)"`
	Activo                 bool       `orm:"column(activo)"`
	FechaCreacion          time.Time  `orm:"column(fecha_creacion);type(timestamp without time zone)"`
	UsuarioCreacionId      *int       `orm:"column(usuario_creacion_id);null"`
	FechaModificacion      time.Time  `orm:"column(fecha_modificacion);type(timestamp without time zone);null"`
	UsuarioModificacionId  int        `orm:"column(usuario_modificacion_id);null"`
}

func (t *CuentaBancaria) TableName() string {
	return "cuenta_bancaria"
}

func init() {
	orm.RegisterModel(new(CuentaBancaria))
}

// AddCuentaBancaria insert a new CuentaBancaria into database and returns
// last inserted Id on success.
func AddCuentaBancaria(m *CuentaBancaria) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

// GetCuentaBancariaById retrieves CuentaBancaria by Id. Returns error if
// Id doesn't exist
func GetCuentaBancariaById(id int) (v *CuentaBancaria, err error) {
	o := orm.NewOrm()
	v = &CuentaBancaria{}
	// RelatedSel expande las FK, igual que en GetAllCuentaBancaria
	if err = o.QueryTable(new(CuentaBancaria)).Filter("Id", id).RelatedSel().One(v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllCuentaBancaria retrieves all CuentaBancaria matches certain condition. Returns empty list if
// no records exist
// Total is the number of records matching the query filters, ignoring offset and limit.
func GetAllCuentaBancaria(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, total int64, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(CuentaBancaria)).RelatedSel()
	// query k=v: los nombres de campo se validan contra el modelo (ErrFiltroInvalido) y los
	// valores con | se separan en construirCondicion
	cond, err := construirCondicion(reflect.TypeOf(CuentaBancaria{}), query)
	if err != nil {
		return nil, 0, err
	}
	qs = qs.SetCond(cond)
	// order by: sortby sin order se ordena ascendente; los campos inválidos y el order
	// incorrecto se rechazan con ErrSortInvalido antes de consultar la base de datos
	sortFields, err := construirOrden(reflect.TypeOf(CuentaBancaria{}), sortby, order)
	if err != nil {
		return nil, 0, err
	}

	total, err = qs.Count()
	if err != nil {
		return nil, 0, err
	}
	var l []CuentaBancaria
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

// UpdateCuentaBancaria updates CuentaBancaria by Id and returns error if
// the record to be updated doesn't exist
func UpdateCuentaBancariaById(m *CuentaBancaria, columnas ...string) (err error) {
	o := orm.NewOrm()
	v := CuentaBancaria{Id: m.Id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if len(columnas) == 0 {
			columnas = []string{"TipoCuentaId", "NumeroCuenta", "EntidadBancariaId", "ContactoId",
				"MontoCapitalAutorizado", "ProveedorId", "Activo", "FechaModificacion",
				"UsuarioModificacionId"}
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

// DeleteCuentaBancaria deletes CuentaBancaria by Id and returns error if
// the record to be deleted doesn't exist
func DeleteCuentaBancaria(id int) (err error) {
	o := orm.NewOrm()
	v := CuentaBancaria{Id: id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&CuentaBancaria{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
