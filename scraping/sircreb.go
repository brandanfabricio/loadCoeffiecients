package scraping

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"loadCoefficients/browser"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/proto"
)

type ResultadoJurisdiccion struct {
	Jurisdiccion string `json:"jurisdiccion"`
	Coeficiente  string `json:"coeficiente"`
}

type TipoCoeficientes string

const (
	CoeficientesSIRCREB TipoCoeficientes = "1"
	CoeficientesSIRTAC  TipoCoeficientes = "3"
)

type parametrosConsulta struct {
	Fecha        time.Time
	Coeficientes TipoCoeficientes
}

func WebScrapingTest(w http.ResponseWriter, r *http.Request) {
	parametros, err := parseParametrosConsulta(r, time.Now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 60*time.Second)
	defer cancel()

	fmt.Println("Abriendo la página de consulta...")
	rodBrowser, page, err := browser.OpenPage(
		ctx,
		"https://sircreb.comarb.gob.ar/sircreb/contribuyente/",
	)
	if err != nil {
		respondError(w, "Error al abrir la página", err, http.StatusInternalServerError)
		return
	}
	defer func() {
		fmt.Println("Cerrando el navegador...")
		_ = rodBrowser.Close()
		fmt.Println("Navegador cerrado")
	}()

	if err := page.WaitLoad(); err != nil {
		respondError(w, "Error esperando la carga de la página", err, http.StatusGatewayTimeout)
		return
	}
	fmt.Println("Página cargada correctamente")

	fmt.Println("Ingresando CUIT: 30-52555824-6")
	cuit, err := page.Element("#cuit")
	if err != nil {
		respondError(w, "No se encontró el campo CUIT", err, http.StatusInternalServerError)
		return
	}
	if err := cuit.Input("30-52555824-6"); err != nil {
		respondError(w, "No se pudo ingresar el CUIT", err, http.StatusInternalServerError)
		return
	}

	anioValor := fmt.Sprintf("%d", parametros.Fecha.Year())
	fmt.Printf("Seleccionando año: %s\n", anioValor)
	anio, err := page.Element("#anio")
	if err != nil {
		respondError(w, "No se encontró el selector de año", err, http.StatusInternalServerError)
		return
	}
	if err := anio.Select([]string{fmt.Sprintf(`[value="%s"]`, anioValor)}, true, rod.SelectorTypeCSSSector); err != nil {
		respondError(w, fmt.Sprintf("No se pudo seleccionar el año %s", anioValor), err, http.StatusInternalServerError)
		return
	}

	mesValor := fmt.Sprintf("%d", int(parametros.Fecha.Month()))
	fmt.Printf("Seleccionando mes: %s\n", mesValor)
	mes, err := page.Element("#mes")
	if err != nil {
		respondError(w, "No se encontró el selector de mes", err, http.StatusInternalServerError)
		return
	}
	if err := mes.Select([]string{fmt.Sprintf(`[value="%s"]`, mesValor)}, true, rod.SelectorTypeCSSSector); err != nil {
		respondError(w, fmt.Sprintf("No se pudo seleccionar el mes %s", mesValor), err, http.StatusInternalServerError)
		return
	}

	fmt.Printf("Seleccionando coeficientes con id %s\n", parametros.Coeficientes)
	check, err := page.Element(fmt.Sprintf(`[id="%s"]`, parametros.Coeficientes))
	if err != nil {
		respondError(w, fmt.Sprintf("No se encontró el check con id %s", parametros.Coeficientes), err, http.StatusInternalServerError)
		return
	}
	checked, err := check.Property("checked")
	if err != nil {
		respondError(w, "No se pudo consultar el estado del check", err, http.StatusInternalServerError)
		return
	}
	if !checked.Bool() {
		if err := check.Click(proto.InputMouseButtonLeft, 1); err != nil {
			respondError(w, "No se pudo seleccionar el check", err, http.StatusInternalServerError)
			return
		}
	}

	fmt.Println("Buscando el botón Consultar...")
	consultar, err := page.Element(".boton.btn.btn-primary")
	if err != nil {
		respondError(w, "No se encontró el botón Consultar", err, http.StatusInternalServerError)
		return
	}
	if err := consultar.ScrollIntoView(); err != nil {
		respondError(w, "No se pudo desplazar hasta el botón Consultar", err, http.StatusInternalServerError)
		return
	}
	if err := consultar.WaitStable(500 * time.Millisecond); err != nil {
		respondError(w, "El botón Consultar no quedó estable", err, http.StatusInternalServerError)
		return
	}

	fmt.Println("Moviendo el mouse sobre el botón Consultar...")
	if err := consultar.Hover(); err != nil {
		respondError(w, "No se pudo mover el mouse sobre el botón Consultar", err, http.StatusInternalServerError)
		return
	}
	time.Sleep(300 * time.Millisecond)

	fmt.Println("Realizando doble clic en el botón Consultar...")
	if err := consultar.Click(proto.InputMouseButtonLeft, 2); err != nil {
		respondError(w, "No se pudo hacer doble clic en el botón Consultar", err, http.StatusInternalServerError)
		return
	}

	fmt.Println("Esperando la tabla de resultados...")
	table, err := page.Element(".table")
	if err != nil {
		respondError(w, "No se encontró la tabla de resultados", err, http.StatusGatewayTimeout)
		return
	}
	if err := table.WaitVisible(); err != nil {
		respondError(w, "La tabla de resultados no se hizo visible", err, http.StatusGatewayTimeout)
		return
	}
	if err := table.WaitStable(time.Second); err != nil {
		respondError(w, "La tabla de resultados no terminó de cargar", err, http.StatusGatewayTimeout)
		return
	}

	resultados, err := extractResults(table)
	if err != nil {
		respondError(w, "No se pudo extraer la tabla", err, http.StatusInternalServerError)
		return
	}
	fmt.Printf("Se extrajeron %d jurisdicciones\n", len(resultados))

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resultados); err != nil {
		fmt.Println("Error al generar la respuesta JSON:", err)
	}
}

func parseParametrosConsulta(r *http.Request, ahora time.Time) (parametrosConsulta, error) {
	coeficientes := TipoCoeficientes(r.URL.Query().Get("coeficientes"))
	if coeficientes == "" {
		return parametrosConsulta{}, fmt.Errorf("el parámetro coeficientes es obligatorio (1 = SIRCREB, 3 = SIRTAC)")
	}
	if coeficientes != CoeficientesSIRCREB && coeficientes != CoeficientesSIRTAC {
		return parametrosConsulta{}, fmt.Errorf("el parámetro coeficientes debe ser 1 (SIRCREB) o 3 (SIRTAC)")
	}

	fecha := ahora
	if fechaValor := r.URL.Query().Get("fecha"); fechaValor != "" {
		var err error
		fecha, err = time.Parse("2006-01-02", fechaValor)
		if err != nil {
			return parametrosConsulta{}, fmt.Errorf("el parámetro fecha debe tener el formato AAAA-MM-DD")
		}
	}

	return parametrosConsulta{
		Fecha:        fecha,
		Coeficientes: coeficientes,
	}, nil
}

func extractResults(table *rod.Element) ([]ResultadoJurisdiccion, error) {
	rows, err := table.Elements("tbody tr")
	if err != nil {
		return nil, err
	}

	resultados := make([]ResultadoJurisdiccion, 0, len(rows))
	for _, row := range rows {
		cells, err := row.Elements("td")
		if err != nil {
			return nil, err
		}
		if len(cells) < 2 {
			continue
		}

		jurisdiccion, err := cells[0].Text()
		if err != nil {
			return nil, err
		}
		coeficiente, err := cells[1].Text()
		if err != nil {
			return nil, err
		}

		resultados = append(resultados, ResultadoJurisdiccion{
			Jurisdiccion: strings.TrimSpace(jurisdiccion),
			Coeficiente:  strings.TrimSpace(coeficiente),
		})
	}

	return resultados, nil
}

func respondError(w http.ResponseWriter, message string, err error, status int) {
	fmt.Printf("%s: %v\n", message, err)
	http.Error(w, fmt.Sprintf("%s: %v", message, err), status)
}
