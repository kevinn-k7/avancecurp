package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"
	"unicode"
)

type Resultado struct {
	Proceso  []string
	CURP     string
	ErrorMsg string
}

var estados = map[string]string{
	"CHIHUAHUA": "CH",
	"VERACRUZ":  "VE",
}

// =====================
// ANALISIS LEXICO
// =====================

// Validar solo letras y espacios
func soloLetras(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && r != ' ' {
			return false
		}
	}
	return true
}

// Validar longitud mínima
func longitudValida(s string) bool {
	s = strings.ReplaceAll(s, " ", "")
	return len(s) >= 3
}

// =====================
// VALIDAR FECHA
// =====================

func validarFecha(fecha string) (bool, string) {

	layout := "2006-01-02"
	fechaParseada, err := time.Parse(layout, fecha)
	if err != nil {
		return false, "Formato de fecha inválido."
	}

	hoy := time.Now()

	// No permitir fecha futura
	if fechaParseada.After(hoy) {
		return false, "La fecha no puede ser futura."
	}

	// No permitir mayor a 110 años
	limite := hoy.AddDate(-110, 0, 0)
	if fechaParseada.Before(limite) {
		return false, "La edad mayor a 110 años no es válida."
	}

	return true, ""
}

// =====================
// LIMPIAR APELLIDOS
// =====================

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

func generarCURP(nombre, paterno, materno, fecha, sexo, estado string) (string, []string) {

	proceso := []string{}

	nombre = strings.ToUpper(nombre)
	paterno = limpiarApellido(paterno)
	materno = limpiarApellido(materno)

	if len(nombre) == 0 || len(paterno) == 0 || len(materno) == 0 {
		return "", []string{"Formato de CURP no válido"}
	}

	curp := ""

	// Letra inicial paterno
	curp += string(paterno[0])
	proceso = append(proceso, "Letra inicial paterno = "+string(paterno[0]))

	// Primera vocal interna paterno
	for i := 1; i < len(paterno); i++ {
		if strings.ContainsAny(string(paterno[i]), "AEIOU") {
			curp += string(paterno[i])
			proceso = append(proceso, "Primera vocal interna paterno = "+string(paterno[i]))
			break
		}
	}

	// Letra inicial materno
	curp += string(materno[0])
	proceso = append(proceso, "Letra inicial materno = "+string(materno[0]))

	// Primera letra nombre
	curp += string(nombre[0])
	proceso = append(proceso, "Primera letra nombre = "+string(nombre[0]))

	// Fecha
	anio := fecha[2:4]
	mes := fecha[5:7]
	dia := fecha[8:10]

	curp += anio + mes + dia
	proceso = append(proceso, "Año = "+anio)
	proceso = append(proceso, "Mes = "+mes)
	proceso = append(proceso, "Día = "+dia)

	// Sexo
	curp += sexo
	proceso = append(proceso, "Sexo = "+sexo)

	// Estado
	estadoCodigo := estados[strings.ToUpper(estado)]
	curp += estadoCodigo
	proceso = append(proceso, "Estado = "+estadoCodigo)

	// Consonantes internas
	c1 := consonanteInterna(paterno)
	c2 := consonanteInterna(materno)
	c3 := consonanteInterna(nombre)

	curp += c1 + c2 + c3

	proceso = append(proceso, "Consonante interna paterno = "+c1)
	proceso = append(proceso, "Consonante interna materno = "+c2)
	proceso = append(proceso, "Consonante interna nombre = "+c3)

	// Homoclave
	curp += "00"
	proceso = append(proceso, "Homoclave = 00")

	return curp, proceso
}

// =====================
// SERVIDOR
// =====================

func handler(w http.ResponseWriter, r *http.Request) {

	tmpl := template.Must(template.ParseFiles("templates/index.html"))

	if r.Method == http.MethodPost {

		nombre := strings.TrimSpace(r.FormValue("nombre"))
		paterno := strings.TrimSpace(r.FormValue("paterno"))
		materno := strings.TrimSpace(r.FormValue("materno"))
		fecha := r.FormValue("fecha")
		sexo := r.FormValue("sexo")
		estado := r.FormValue("estado")

		res := Resultado{}

		// Validar nombres
		if !soloLetras(nombre) || !soloLetras(paterno) || !soloLetras(materno) {
			res.ErrorMsg = "Formato de CURP no válido"
			tmpl.Execute(w, res)
			return
		}

		if !longitudValida(nombre) || !longitudValida(paterno) || !longitudValida(materno) {
			res.ErrorMsg = "Formato de CURP no válido"
			tmpl.Execute(w, res)
			return
		}

		// Validar fecha
		validaFecha, mensaje := validarFecha(fecha)
		if !validaFecha {
			res.ErrorMsg = mensaje
			tmpl.Execute(w, res)
			return
		}

		// Validar sexo
		if sexo != "H" && sexo != "M" {
			res.ErrorMsg = "Formato de CURP no válido"
			tmpl.Execute(w, res)
			return
		}

		// Validar estado
		if _, ok := estados[strings.ToUpper(estado)]; !ok {
			res.ErrorMsg = "Formato de CURP no válido"
			tmpl.Execute(w, res)
			return
		}

		curp, proceso := generarCURP(nombre, paterno, materno, fecha, sexo, estado)
		res.CURP = curp
		res.Proceso = proceso

		tmpl.Execute(w, res)
		return
	}

	tmpl.Execute(w, nil)
}

func main() {
	http.HandleFunc("/", handler)
	fmt.Println("Servidor en http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}