package models

import (
	"fmt"

	"github.com/astaxie/beego/orm"
)

type Proveedor struct {
	Id                    int
	DescripcionPortafolio string
	Activo                bool
	UsuarioCreacionId     *int `orm:"column(usuario_creacion_id);null"`
	UsuarioModificacionId int
}

// UpdateProveedorById updates Proveedor by Id and returns error if
// the record to be updated doesn't exist
func UpdateProveedorById(m *Proveedor) (err error) {
	o := orm.NewOrm()
	v := Proveedor{Id: m.Id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Update(m, "DescripcionPortafolio", "Activo",
			"UsuarioModificacionId", "UsuarioCreacionId"); err == nil {
			fmt.Println("Number of records updated in database:", num)
		}
	}
	return
}
