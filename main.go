package main

import (
	"fmt"
	"html/template"
	"net/http"
	"regexp"
	"strings"
	"unicode"
)

type Resultado struct {
	Tokens   []string
	CURP     string
	ErrorMsg string
}

var estados = map[string]string{
	"CHIHUAHUA": "CH",
	"VERACRUZ":  "VZ",
}

// =====================
// ANALISIS LEXICO
// =====================

func esLetras(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && r != ' ' {
			return false
		}
	}
	return true
}

func analizarLexico(nombre, paterno, materno, fecha, sexo, estado string) ([]string, bool) {

	tokens := []string{}

	if esLetras(nombre) {
		tokens = append(tokens, "NOMBRE → LETRAS")
	} else {
		return tokens, false
	}

	if esLetras(paterno) {
		tokens = append(tokens, "PATERNO → LETRAS")
	} else {
		return tokens, false
	}

	if esLetras(materno) {
		tokens = append(tokens, "MATERNO → LETRAS")
	} else {
		return tokens, false
	}

	regFecha := regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	if regFecha.MatchString(fecha) {
		tokens = append(tokens, "FECHA → AÑO-MES-DIA")
	} else {
		return tokens, false
	}

	if sexo == "H" || sexo == "M" {
		tokens = append(tokens, "SEXO → H | M")
	} else {
		return tokens, false
	}

	if _, ok := estados[strings.ToUpper(estado)]; ok {
		tokens = append(tokens, "ESTADO → CHIHUAHUA | VERACRUZ")
	} else {
		return tokens, false
	}

	return tokens, true
}

// =====================
// GENERAR CURP
// =====================

func consonanteInterna(s string) string {
	s = strings.ToUpper(s)
	for i := 1; i < len(s); i++ {
		if !strings.ContainsAny(string(s[i]), "AEIOU") {
			return string(s[i])
		}
	}
	return "X"
}

func generarCURP(nombre, paterno, materno, fecha, sexo, estado string) string {

nombre = strings.ToUpper(nombre)
paterno = limpiarApellido(paterno)
materno = limpiarApellido(materno)

	curp := string(paterno[0])

	for i := 1; i < len(paterno); i++ {
		if strings.ContainsAny(string(paterno[i]), "AEIOU") {
			curp += string(paterno[i])
			break
		}
	}

	curp += string(materno[0])
	curp += string(nombre[0])
	curp += fecha[2:4] + fecha[5:7] + fecha[8:10]
	curp += sexo
	curp += estados[strings.ToUpper(estado)]
	curp += consonanteInterna(paterno)
	curp += consonanteInterna(materno)
	curp += consonanteInterna(nombre)
	curp += "00"

	return curp
}

// =====================
// SERVIDOR
// =====================

func handler(w http.ResponseWriter, r *http.Request) {

	tmpl := template.Must(template.ParseFiles("templates/index.html"))

	if r.Method == http.MethodPost {

		nombre := r.FormValue("nombre")
		paterno := r.FormValue("paterno")
		materno := r.FormValue("materno")
		fecha := r.FormValue("fecha")
		sexo := r.FormValue("sexo")
		estado := r.FormValue("estado")

		tokens, ok := analizarLexico(nombre, paterno, materno, fecha, sexo, estado)

		res := Resultado{
			Tokens: tokens,
		}

		if !ok {
			res.ErrorMsg = "Error sintáctico: La entrada no cumple la gramática."
		} else {
			res.CURP = generarCURP(nombre, paterno, materno, fecha, sexo, estado)
		}

		tmpl.Execute(w, res)
		return
	}

	tmpl.Execute(w, nil)
}
func limpiarApellido(apellido string) string {
	particulas := []string{"DE", "DEL", "LA", "LAS", "LOS", "MC", "MAC", "VAN", "VON"}

	apellido = strings.ToUpper(apellido)
	palabras := strings.Fields(apellido)

	resultado := ""

	for _, palabra := range palabras {
		esParticula := false
		for _, p := range particulas {
			if palabra == p {
				esParticula = true
				break
			}
		}
		if !esParticula {
			resultado += palabra + " "
		}
	}

	return strings.TrimSpace(resultado)
}

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Servidor en http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}