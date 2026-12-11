// Command validar_id reemplaza, en los métodos GetOne, Put y Delete de los controladores,
// la conversión silenciosa del id de la ruta (id, _ := strconv.Atoi(idStr)) por un bloque
// que valida que el id sea numérico y responde 404 institucional sin consultar la base.
//
// Uso:
//
//	go run ./scripts/validar_id            # corrige la raíz actual
//	go run ./scripts/validar_id -raiz ruta # corrige otra raíz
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
	"strings"
)

// metodosObjetivo son los métodos del controlador donde se valida el id de la ruta.
var metodosObjetivo = []string{"GetOne", "Put", "Delete"}

// asignacionOriginal es la sentencia de bee que convierte el id sin validar el error.
const asignacionOriginal = "id, _ := strconv.Atoi(idStr)"

// bloqueValidacion arma el reemplazo para un método dado. El nombre del método aparece en
// el mensaje de error, igual que en el commit de origen.
func bloqueValidacion(metodo string) string {
	return "// El Id de la ruta debe ser numérico: no se convierte en 0 ni se consulta la base\n" +
		"\tid, err := strconv.Atoi(idStr)\n" +
		"\tif err != nil {\n" +
		"\t\tbeeLogger.Log.Error(err.Error())\n" +
		"\t\tc.Data[\"message\"] = \"Error service " + metodo + ": The request contains an incorrect parameter or no record exists\"\n" +
		"\t\tc.Abort(\"404\")\n" +
		"\t}"
}

// yaCorregido indica si el cuerpo del método ya tiene la validación del id.
func yaCorregido(cuerpo string) bool {
	return strings.Contains(cuerpo, "id, err := strconv.Atoi(idStr)")
}

// validarIdRaiz recorre los controladores bajo raiz y, en los métodos GetOne, Put y Delete,
// reemplaza la conversión del id por el bloque que valida que sea numérico. advertir recibe
// los métodos que no tienen la forma esperada (ni la original ni la ya corregida); esos
// métodos no se modifican. Es idempotente: una segunda ejecución no cambia nada.
func validarIdRaiz(raiz string, advertir func(string, ...interface{})) error {
	dirControladores := filepath.Join(raiz, "controllers")
	entradas, err := os.ReadDir(dirControladores)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, entrada := range entradas {
		if entrada.IsDir() || !strings.HasSuffix(entrada.Name(), ".go") {
			continue
		}
		if strings.HasSuffix(entrada.Name(), "_test.go") {
			continue
		}
		ruta := filepath.Join(dirControladores, entrada.Name())
		if err := corregirArchivo(ruta, advertir); err != nil {
			return err
		}
	}
	return nil
}

// corregirArchivo aplica la validación del id a los métodos objetivo del archivo indicado.
func corregirArchivo(ruta string, advertir func(string, ...interface{})) error {
	origen, err := os.ReadFile(ruta)
	if err != nil {
		return err
	}
	fset := token.NewFileSet()
	archivo, err := parser.ParseFile(fset, ruta, origen, parser.ParseComments)
	if err != nil {
		return err
	}

	// Recolecta los rangos de bytes de cada método objetivo en orden de aparición.
	type objetivo struct {
		metodo      string
		inicio, fin int
	}
	var objetivos []objetivo
	for _, decl := range archivo.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv == nil || fn.Body == nil {
			continue
		}
		if !contiene(metodosObjetivo, fn.Name.Name) {
			continue
		}
		objetivos = append(objetivos, objetivo{
			metodo: fn.Name.Name,
			inicio: fset.Position(fn.Body.Lbrace).Offset,
			fin:    fset.Position(fn.Body.Rbrace).Offset,
		})
	}

	// Reescribe de atrás hacia adelante para no invalidar los offsets.
	resultado := origen
	cambiado := false
	for i := len(objetivos) - 1; i >= 0; i-- {
		o := objetivos[i]
		cuerpo := string(resultado[o.inicio:o.fin])
		if yaCorregido(cuerpo) {
			continue
		}
		if !strings.Contains(cuerpo, asignacionOriginal) {
			advertir("%s: %s no tiene la asignación del id esperada; se omite", filepath.Base(ruta), o.metodo)
			continue
		}
		nuevoCuerpo := strings.Replace(cuerpo, asignacionOriginal, bloqueValidacion(o.metodo), 1)
		var buf bytes.Buffer
		buf.Write(resultado[:o.inicio])
		buf.WriteString(nuevoCuerpo)
		buf.Write(resultado[o.fin:])
		resultado = buf.Bytes()
		cambiado = true
	}

	if !cambiado {
		return nil
	}

	formateado, err := format.Source(resultado)
	if err != nil {
		return fmt.Errorf("%s: no se pudo formatear tras la corrección: %w", ruta, err)
	}
	return os.WriteFile(ruta, formateado, 0o644)
}

// contiene indica si lista incluye valor.
func contiene(lista []string, valor string) bool {
	for _, v := range lista {
		if v == valor {
			return true
		}
	}
	return false
}

func main() {
	raiz := flag.String("raiz", ".", "raíz del repositorio a corregir")
	flag.Parse()
	advertir := func(formato string, args ...interface{}) {
		fmt.Fprintf(os.Stderr, "ADVERTENCIA: "+formato+"\n", args...)
	}
	if err := validarIdRaiz(*raiz, advertir); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Println("Validación de id no numérico completada")
}
