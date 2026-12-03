// Command validar_obligatorios agrega la validación de campos obligatorios a los
// controladores generados con beego. Para cada entidad deriva, del script SQL y del modelo,
// la lista de campos de columnas NOT NULL que no son de servicio (obligatorios<Entidad>), e
// inserta en Post y Put la llamada a validarObligatorios. Deposita controllers/validacion.go
// con las funciones de apoyo si no existe.
//
// Uso:
//
//	go run ./scripts/validar_obligatorios            # corrige la raíz actual
//	go run ./scripts/validar_obligatorios -raiz ruta # corrige otra raíz
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// columnasServicio son las columnas que el servicio asigna por su cuenta; nunca entran en la
// lista de obligatorios aunque sean NOT NULL.
var columnasServicio = map[string]bool{
	"id":                      true,
	"activo":                  true,
	"fecha_creacion":          true,
	"fecha_modificacion":      true,
	"usuario_creacion_id":     true,
	"usuario_modificacion_id": true,
}

// archivoSQL es la ruta del script de la base de datos, relativa a la raíz.
const archivoSQL = "database/agora_proveedores.sql"

// plantillaValidacion es el contenido de controllers/validacion.go que se deposita.
const plantillaValidacion = `package controllers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// validarObligatorios comprueba que el cuerpo JSON incluya cada campo indicado (columnas
// NOT NULL que no son llave foránea) con un valor: el campo no puede faltar, ser null ni,
// si es texto, estar vacío o tener solo espacios. Sin esta validación, json.Unmarshal deja
// el valor cero de Go ("", 0, false o fecha cero) y la base de datos lo acepta.
// Los valores 0 y false enviados explícitamente son válidos.
func validarObligatorios(cuerpo []byte, campos ...string) error {
	var recibido map[string]json.RawMessage
	if err := json.Unmarshal(cuerpo, &recibido); err != nil {
		return err
	}
	for _, campo := range campos {
		valor, ok := buscarCampo(recibido, campo)
		if !ok || bytes.Equal(bytes.TrimSpace(valor), []byte("null")) {
			return fmt.Errorf("the field %s is required and cannot be null", campo)
		}
		var texto string
		if json.Unmarshal(valor, &texto) == nil && strings.TrimSpace(texto) == "" {
			return fmt.Errorf("the field %s cannot be empty", campo)
		}
	}
	return nil
}

// buscarCampo retorna el valor del campo en el cuerpo. Como json.Unmarshal, prefiere la
// coincidencia exacta y, si no existe, acepta el nombre sin distinguir mayúsculas.
func buscarCampo(recibido map[string]json.RawMessage, campo string) (json.RawMessage, bool) {
	if valor, ok := recibido[campo]; ok {
		return valor, true
	}
	for clave, valor := range recibido {
		if strings.EqualFold(clave, campo) {
			return valor, true
		}
	}
	return nil, false
}
`

// tabla describe las columnas NOT NULL no de servicio de una tabla, en orden de aparición.
type tabla struct {
	obligatorias []string // nombres de columna NOT NULL no de servicio, en orden del SQL
}

// validarObligatoriosRaiz aplica la corrección a todos los controladores bajo raiz.
func validarObligatoriosRaiz(raiz string, advertir func(string, ...interface{})) error {
	tablas, err := leerSQL(filepath.Join(raiz, archivoSQL))
	if err != nil {
		return err
	}
	columnaAField, entidadTabla, err := leerModelos(filepath.Join(raiz, "models"))
	if err != nil {
		return err
	}

	if err := depositarValidacion(raiz, advertir); err != nil {
		return err
	}

	dirControladores := filepath.Join(raiz, "controllers")
	entradas, err := os.ReadDir(dirControladores)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entrada := range entradas {
		nombre := entrada.Name()
		if entrada.IsDir() || !strings.HasSuffix(nombre, ".go") || strings.HasSuffix(nombre, "_test.go") {
			continue
		}
		if nombre == "validacion.go" || nombre == "errores.go" {
			continue
		}
		if err := corregirControlador(filepath.Join(dirControladores, nombre), tablas, columnaAField, entidadTabla, advertir); err != nil {
			return err
		}
	}
	return nil
}

// depositarValidacion escribe controllers/validacion.go si no existe.
func depositarValidacion(raiz string, advertir func(string, ...interface{})) error {
	ruta := filepath.Join(raiz, "controllers", "validacion.go")
	if _, err := os.Stat(ruta); err == nil {
		return nil // ya existe: no se sobrescribe
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(ruta), 0o755); err != nil {
		return err
	}
	return os.WriteFile(ruta, []byte(plantillaValidacion), 0o644)
}

var reCreateTable = regexp.MustCompile(`(?i)CREATE TABLE\s+(?:"?[\w]+"?\.)?"?([\w]+)"?\s*\(`)
var reColumna = regexp.MustCompile(`^\s*"?([\w]+)"?\s+.*`)

// leerSQL extrae, por tabla, las columnas NOT NULL que no son de servicio, en orden.
func leerSQL(ruta string) (map[string]tabla, error) {
	datos, err := os.ReadFile(ruta)
	if err != nil {
		return nil, err
	}
	tablas := map[string]tabla{}
	lineas := strings.Split(string(datos), "\n")
	var actual string
	for _, linea := range lineas {
		if m := reCreateTable.FindStringSubmatch(linea); m != nil {
			actual = m[1]
			tablas[actual] = tabla{}
			continue
		}
		if actual == "" {
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(linea), ")") {
			actual = ""
			continue
		}
		trimmed := strings.TrimSpace(linea)
		if !strings.Contains(strings.ToUpper(trimmed), "NOT NULL") {
			continue
		}
		m := reColumna.FindStringSubmatch(linea)
		if m == nil {
			continue
		}
		col := m[1]
		if columnasServicio[col] {
			continue
		}
		t := tablas[actual]
		t.obligatorias = append(t.obligatorias, col)
		tablas[actual] = t
	}
	return tablas, nil
}

// leerModelos mapea, por tabla, el nombre de columna al nombre del campo Go del struct del
// modelo, leyendo las etiquetas orm:"column(...)" y la función TableName. También devuelve
// el mapa de nombre de entidad (struct) a nombre de tabla.
func leerModelos(dir string) (columnaAField map[string]map[string]string, entidadTabla map[string]string, err error) {
	columnaAField = map[string]map[string]string{}
	entidadTabla = map[string]string{}
	entradas, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return columnaAField, entidadTabla, nil
		}
		return nil, nil, err
	}
	reColumnTag := regexp.MustCompile(`column\(([\w]+)\)`)
	for _, entrada := range entradas {
		nombre := entrada.Name()
		if entrada.IsDir() || !strings.HasSuffix(nombre, ".go") || strings.HasSuffix(nombre, "_test.go") {
			continue
		}
		ruta := filepath.Join(dir, nombre)
		fset := token.NewFileSet()
		archivo, err := parser.ParseFile(fset, ruta, nil, 0)
		if err != nil {
			return nil, nil, err
		}
		for _, decl := range archivo.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.TYPE {
				continue
			}
			for _, spec := range gen.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				st, ok := ts.Type.(*ast.StructType)
				if !ok {
					continue
				}
				tabla := nombreTabla(archivo, ts.Name.Name)
				if tabla == "" {
					continue
				}
				entidadTabla[ts.Name.Name] = tabla
				mapa := map[string]string{}
				for _, campo := range st.Fields.List {
					if campo.Tag == nil || len(campo.Names) == 0 {
						continue
					}
					m := reColumnTag.FindStringSubmatch(campo.Tag.Value)
					if m == nil {
						continue
					}
					// Los campos de relación (rel(fk)) no entran en la lista de
					// obligatorios: su valor viaja como objeto anidado, no como escalar.
					if strings.Contains(campo.Tag.Value, "rel(fk)") {
						continue
					}
					mapa[m[1]] = campo.Names[0].Name
				}
				columnaAField[tabla] = mapa
			}
		}
	}
	return columnaAField, entidadTabla, nil
}

// nombreTabla retorna el valor devuelto por el método TableName del tipo indicado.
func nombreTabla(archivo *ast.File, tipo string) string {
	var tabla string
	ast.Inspect(archivo, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "TableName" || fn.Recv == nil {
			return true
		}
		if !receptorEs(fn.Recv, tipo) {
			return true
		}
		ast.Inspect(fn.Body, func(m ast.Node) bool {
			if lit, ok := m.(*ast.BasicLit); ok && lit.Kind == token.STRING {
				tabla = strings.Trim(lit.Value, "\"`")
				return false
			}
			return true
		})
		return false
	})
	return tabla
}

// receptorEs indica si el receptor de un método apunta al tipo indicado.
func receptorEs(recv *ast.FieldList, tipo string) bool {
	if recv == nil || len(recv.List) == 0 {
		return false
	}
	switch t := recv.List[0].Type.(type) {
	case *ast.StarExpr:
		if id, ok := t.X.(*ast.Ident); ok {
			return id.Name == tipo
		}
	case *ast.Ident:
		return t.Name == tipo
	}
	return false
}

// corregirControlador inserta la lista obligatorios<E> y las llamadas a validarObligatorios
// en Post y Put del controlador indicado.
func corregirControlador(ruta string, tablas map[string]tabla, columnaAField map[string]map[string]string, entidadTabla map[string]string, advertir func(string, ...interface{})) error {
	origen, err := os.ReadFile(ruta)
	if err != nil {
		return err
	}
	fset := token.NewFileSet()
	archivo, err := parser.ParseFile(fset, ruta, origen, parser.ParseComments)
	if err != nil {
		return err
	}

	entidad := entidadDeControlador(archivo)
	if entidad == "" {
		return nil // no es un controlador de entidad
	}
	if strings.Contains(string(origen), "obligatorios"+entidad) {
		return nil // ya corregido
	}
	tablaNombre, ok := entidadTabla[entidad]
	if !ok {
		tablaNombre = aSnake(entidad) // sin modelo asociado: se usa la convención snake_case
	}

	t, ok := tablas[tablaNombre]
	if !ok {
		advertir("%s: no se encontró la tabla %s en el SQL; se omite", filepath.Base(ruta), tablaNombre)
		return nil
	}
	mapa := columnaAField[tablaNombre]
	var campos []string
	for _, col := range t.obligatorias {
		field, ok := mapa[col]
		if !ok {
			// Columna NOT NULL sin campo escalar en el modelo: es un campo de relación
			// (rel(fk)); no entra en la lista de obligatorios.
			continue
		}
		campos = append(campos, field)
	}
	if len(campos) == 0 {
		// Sin columnas obligatorias propias (todas son de servicio o de relación): no se
		// agrega lista ni validación, igual que el commit de origen.
		return nil
	}

	// Localiza el cierre de URLMapping y el inicio de los cuerpos de Post y Put.
	var finURLMapping int
	type punto struct {
		metodo string
		offset int
	}
	var inserciones []punto
	for _, decl := range archivo.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Body == nil {
			continue
		}
		switch fn.Name.Name {
		case "URLMapping":
			finURLMapping = fset.Position(fn.Body.Rbrace).Offset + 1
		case "Post", "Put":
			off := offsetTrasUnmarshal(fset, fn)
			if off < 0 {
				advertir("%s: %s no tiene el if json.Unmarshal esperado; se omite", filepath.Base(ruta), fn.Name.Name)
				continue
			}
			inserciones = append(inserciones, punto{metodo: fn.Name.Name, offset: off})
		}
	}
	if finURLMapping == 0 {
		advertir("%s: no se encontró URLMapping; se omite", filepath.Base(ruta))
		return nil
	}

	servicio := map[string]string{"Post": "POST", "Put": "Put"}
	resultado := origen
	// Inserta de atrás hacia adelante para no invalidar offsets.
	sort.Slice(inserciones, func(i, j int) bool { return inserciones[i].offset > inserciones[j].offset })
	for _, ins := range inserciones {
		bloque := "\n\t\t// Columnas NOT NULL que no son llave foránea: no pueden faltar, ser null ni estar vacías\n" +
			"\t\tif err := validarObligatorios(c.Ctx.Input.RequestBody, obligatorios" + entidad + "...); err != nil {\n" +
			"\t\t\tc.Data[\"message\"] = \"Error service " + servicio[ins.metodo] + ": \" + err.Error()\n" +
			"\t\t\tc.Abort(\"400\")\n" +
			"\t\t}"
		resultado = insertar(resultado, ins.offset, bloque)
	}

	bloqueVar := "\n\n// obligatorios" + entidad + " son los campos de columnas NOT NULL que no son llave foránea: en POST y PUT\n" +
		"// no pueden faltar, ser null ni, si son texto, estar vacíos.\n" +
		"var obligatorios" + entidad + " = []string{\n"
	for _, c := range campos {
		bloqueVar += "\t\"" + c + "\",\n"
	}
	bloqueVar += "}"
	resultado = insertar(resultado, finURLMapping, bloqueVar)

	formateado, err := format.Source(resultado)
	if err != nil {
		return fmt.Errorf("%s: no se pudo formatear: %w", ruta, err)
	}
	return os.WriteFile(ruta, formateado, 0o644)
}

// offsetTrasUnmarshal retorna el offset justo después de la llave de apertura del bloque
// `if ...json.Unmarshal...; err == nil {` del cuerpo de la función, o -1 si no lo encuentra.
func offsetTrasUnmarshal(fset *token.FileSet, fn *ast.FuncDecl) int {
	var off = -1
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		ifStmt, ok := n.(*ast.IfStmt)
		if !ok || off >= 0 {
			return true
		}
		assign, ok := ifStmt.Init.(*ast.AssignStmt)
		if !ok || len(assign.Rhs) != 1 {
			return true
		}
		call, ok := assign.Rhs[0].(*ast.CallExpr)
		if !ok {
			return true
		}
		if !contieneUnmarshal(call) {
			return true
		}
		off = fset.Position(ifStmt.Body.Lbrace).Offset + 1
		return false
	})
	return off
}

// contieneUnmarshal indica si la llamada es json.Unmarshal.
func contieneUnmarshal(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	return ok && pkg.Name == "json" && sel.Sel.Name == "Unmarshal"
}

// entidadDeControlador retorna el nombre de la entidad (p. ej. Notificacion) y el nombre de
// entidadDeControlador retorna el nombre de la entidad (p. ej. Notificacion) a partir del
// tipo <Entidad>Controller declarado en el archivo.
func entidadDeControlador(archivo *ast.File) (entidad string) {
	for _, decl := range archivo.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}
			if strings.HasSuffix(ts.Name.Name, "Controller") {
				entidad = strings.TrimSuffix(ts.Name.Name, "Controller")
			}
		}
	}
	return entidad
}

// aSnake convierte CamelCase en snake_case (Notificacion -> notificacion,
// MstCotizacion -> mst_cotizacion).
func aSnake(s string) string {
	var b strings.Builder
	for i, r := range s {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(r - 'A' + 'a')
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// insertar devuelve datos con texto insertado en el offset indicado.
func insertar(datos []byte, offset int, texto string) []byte {
	var buf bytes.Buffer
	buf.Write(datos[:offset])
	buf.WriteString(texto)
	buf.Write(datos[offset:])
	return buf.Bytes()
}

func main() {
	raiz := flag.String("raiz", ".", "raíz del repositorio a corregir")
	flag.Parse()
	advertir := func(formato string, args ...interface{}) {
		fmt.Fprintf(os.Stderr, "ADVERTENCIA: "+formato+"\n", args...)
	}
	if err := validarObligatoriosRaiz(*raiz, advertir); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("Validación de obligatorios completada")
}
