package scraping

import (
	"context"
	"fmt"
	"io"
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

type ParametrosConsulta struct {
	Fecha        time.Time
	Coeficientes TipoCoeficientes
}

// ParseParametrosConsulta valida los argumentos de terminal y traduce la key
// pública al identificador que utiliza el formulario web.
func ParseParametrosConsulta(key, date string, ahora time.Time) (ParametrosConsulta, error) {
	var coeficientes TipoCoeficientes
	switch strings.ToLower(strings.TrimSpace(key)) {
	case "sircreb":
		coeficientes = CoeficientesSIRCREB
	case "sirtac":
		coeficientes = CoeficientesSIRTAC
	case "":
		return ParametrosConsulta{}, fmt.Errorf("el parámetro -key es obligatorio (sircreb o sirtac)")
	default:
		return ParametrosConsulta{}, fmt.Errorf("el parámetro -key debe ser sircreb o sirtac")
	}

	fecha := ahora
	if date != "" {
		var err error
		fecha, err = time.Parse("2006-01-02", date)
		if err != nil {
			return ParametrosConsulta{}, fmt.Errorf("el parámetro -date debe tener el formato YYYY-MM-DD")
		}
	}

	return ParametrosConsulta{Fecha: fecha, Coeficientes: coeficientes}, nil
}

// Consultar ejecuta una consulta y devuelve sus resultados sin depender de HTTP.
func Consultar(ctx context.Context, parametros ParametrosConsulta, log io.Writer) ([]ResultadoJurisdiccion, error) {
	fmt.Fprintln(log, "Abriendo la página de consulta...")
	rodBrowser, page, err := browser.OpenPage(
		ctx,
		"https://sircreb.comarb.gob.ar/sircreb/contribuyente/",
	)
	if err != nil {
		return nil, fmt.Errorf("error al abrir la página: %w", err)
	}
	defer func() {
		fmt.Fprintln(log, "Cerrando el navegador...")
		_ = rodBrowser.Close()
		fmt.Fprintln(log, "Navegador cerrado")
	}()

	if err := page.WaitLoad(); err != nil {
		return nil, fmt.Errorf("error esperando la carga de la página: %w", err)
	}
	fmt.Fprintln(log, "Página cargada correctamente")

	fmt.Fprintln(log, "Ingresando CUIT: 30-52555824-6")
	cuit, err := page.Element("#cuit")
	if err != nil {
		return nil, fmt.Errorf("no se encontró el campo CUIT: %w", err)
	}
	if err := cuit.Input("30-52555824-6"); err != nil {
		return nil, fmt.Errorf("no se pudo ingresar el CUIT: %w", err)
	}

	anioValor := fmt.Sprintf("%d", parametros.Fecha.Year())
	fmt.Fprintf(log, "Seleccionando año: %s\n", anioValor)
	anio, err := page.Element("#anio")
	if err != nil {
		return nil, fmt.Errorf("no se encontró el selector de año: %w", err)
	}
	if err := anio.Select([]string{fmt.Sprintf(`[value="%s"]`, anioValor)}, true, rod.SelectorTypeCSSSector); err != nil {
		return nil, fmt.Errorf("no se pudo seleccionar el año %s: %w", anioValor, err)
	}

	mesValor := fmt.Sprintf("%d", int(parametros.Fecha.Month()))
	fmt.Fprintf(log, "Seleccionando mes: %s\n", mesValor)
	mes, err := page.Element("#mes")
	if err != nil {
		return nil, fmt.Errorf("no se encontró el selector de mes: %w", err)
	}
	if err := mes.Select([]string{fmt.Sprintf(`[value="%s"]`, mesValor)}, true, rod.SelectorTypeCSSSector); err != nil {
		return nil, fmt.Errorf("no se pudo seleccionar el mes %s: %w", mesValor, err)
	}

	fmt.Fprintf(log, "Seleccionando coeficientes con id %s\n", parametros.Coeficientes)
	check, err := page.Element(fmt.Sprintf(`[id="%s"]`, parametros.Coeficientes))
	if err != nil {
		return nil, fmt.Errorf("no se encontró el check con id %s: %w", parametros.Coeficientes, err)
	}
	checked, err := check.Property("checked")
	if err != nil {
		return nil, fmt.Errorf("no se pudo consultar el estado del check: %w", err)
	}
	if !checked.Bool() {
		if err := check.Click(proto.InputMouseButtonLeft, 1); err != nil {
			return nil, fmt.Errorf("no se pudo seleccionar el check: %w", err)
		}
	}

	fmt.Fprintln(log, "Buscando el botón Consultar...")
	consultar, err := page.Element(".boton.btn.btn-primary")
	if err != nil {
		return nil, fmt.Errorf("no se encontró el botón Consultar: %w", err)
	}
	if err := consultar.ScrollIntoView(); err != nil {
		return nil, fmt.Errorf("no se pudo desplazar hasta el botón Consultar: %w", err)
	}
	if err := consultar.WaitStable(500 * time.Millisecond); err != nil {
		return nil, fmt.Errorf("el botón Consultar no quedó estable: %w", err)
	}

	fmt.Fprintln(log, "Moviendo el mouse sobre el botón Consultar...")
	if err := consultar.Hover(); err != nil {
		return nil, fmt.Errorf("no se pudo mover el mouse sobre el botón Consultar: %w", err)
	}
	time.Sleep(300 * time.Millisecond)

	fmt.Fprintln(log, "Realizando doble clic en el botón Consultar...")
	if err := consultar.Click(proto.InputMouseButtonLeft, 2); err != nil {
		return nil, fmt.Errorf("no se pudo hacer doble clic en el botón Consultar: %w", err)
	}

	fmt.Fprintln(log, "Esperando la tabla de resultados...")
	table, err := page.Element(".table")
	if err != nil {
		return nil, fmt.Errorf("no se encontró la tabla de resultados: %w", err)
	}
	if err := table.WaitVisible(); err != nil {
		return nil, fmt.Errorf("la tabla de resultados no se hizo visible: %w", err)
	}
	if err := table.WaitStable(time.Second); err != nil {
		return nil, fmt.Errorf("la tabla de resultados no terminó de cargar: %w", err)
	}

	resultados, err := extractResults(table)
	if err != nil {
		return nil, fmt.Errorf("no se pudo extraer la tabla: %w", err)
	}
	fmt.Fprintf(log, "Se extrajeron %d jurisdicciones\n", len(resultados))
	return resultados, nil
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
