package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// dirFixtures contiene el código antes (HEAD, sin validar el id) y después (corregido,
// usado como oráculo) de notificacion.
const dirFixtures = "testdata"

// copiarArbol copia el árbol src dentro de dst.
func copiarArbol(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, ruta)
		b, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}
		destino := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
			return err
		}
		return os.WriteFile(destino, b, 0o644)
	})
	if err != nil {
		t.Fatal("No se pudo copiar el fixture:", err)
	}
}

// recolector guarda las advertencias que emite el script.
type recolector struct{ avisos []string }

func (r *recolector) advertir(formato string, args ...interface{}) {
	r.avisos = append(r.avisos, fmt.Sprintf(formato, args...))
}

func leerArchivo(t *testing.T, ruta string) []byte {
	t.Helper()
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal("No se pudo leer:", err)
	}
	return b
}

// TestValidarIdReproduceNotificacion: aplicado al código original de notificacion, el
// script produce el mismo código que se corrigió en el commit origen. Es el oráculo.
func TestValidarIdReproduceNotificacion(t *testing.T) {
	raiz := t.TempDir()
	copiarArbol(t, filepath.Join(dirFixtures, "antes"), raiz)
	var r recolector
	if err := validarIdRaiz(raiz, r.advertir); err != nil {
		t.Fatal("El script falló:", err)
	}
	if len(r.avisos) != 0 {
		t.Errorf("No se esperaban advertencias y se obtuvieron: %v", r.avisos)
	}
	ruta := "controllers/notificacion.go"
	esperado := leerArchivo(t, filepath.Join(dirFixtures, "despues", ruta))
	obtenido := leerArchivo(t, filepath.Join(raiz, ruta))
	if !bytes.Equal(obtenido, esperado) {
		t.Errorf("%s no coincide con el código corregido.\n--- obtenido ---\n%s", ruta, obtenido)
	}
}

// TestValidarIdEsIdempotente: una segunda ejecución no modifica ningún archivo.
func TestValidarIdEsIdempotente(t *testing.T) {
	raiz := t.TempDir()
	copiarArbol(t, filepath.Join(dirFixtures, "antes"), raiz)
	if err := validarIdRaiz(raiz, (&recolector{}).advertir); err != nil {
		t.Fatal("La primera ejecución falló:", err)
	}
	ruta := filepath.Join(raiz, "controllers/notificacion.go")
	primera := leerArchivo(t, ruta)

	var r recolector
	if err := validarIdRaiz(raiz, r.advertir); err != nil {
		t.Fatal("La segunda ejecución falló:", err)
	}
	if !bytes.Equal(primera, leerArchivo(t, ruta)) {
		t.Error("La segunda ejecución cambió controllers/notificacion.go")
	}
	if len(r.avisos) != 0 {
		t.Errorf("La segunda ejecución no debía advertir y advirtió: %v", r.avisos)
	}
}

// TestValidarIdOmiteMetodoNoReconocido: un método GetOne/Put/Delete sin la asignación
// original esperada se advierte por su nombre y su archivo no cambia.
func TestValidarIdOmiteMetodoNoReconocido(t *testing.T) {
	raiz := t.TempDir()
	const original = `package controllers

import (
	beego "github.com/beego/beego/v2/server/web"
)

type OtroController struct {
	beego.Controller
}

func (c *OtroController) GetOne() {
	idStr := c.Ctx.Input.Param(":id")
	_ = idStr
}
`
	if err := os.MkdirAll(filepath.Join(raiz, "controllers"), 0o755); err != nil {
		t.Fatal(err)
	}
	ruta := filepath.Join(raiz, "controllers", "otro.go")
	if err := os.WriteFile(ruta, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	var r recolector
	if err := validarIdRaiz(raiz, r.advertir); err != nil {
		t.Fatal("El script falló:", err)
	}
	if !bytes.Equal(leerArchivo(t, ruta), []byte(original)) {
		t.Error("El script modificó un método que no contiene la asignación esperada")
	}
	if !strings.Contains(strings.Join(r.avisos, "\n"), "GetOne") {
		t.Errorf("Se esperaba una advertencia que nombre el método GetOne y se obtuvo: %v", r.avisos)
	}
}
