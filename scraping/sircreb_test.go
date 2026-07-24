package scraping

import (
	"testing"
	"time"
)

func TestParseParametrosConsultaUsaFechaActual(t *testing.T) {
	ahora := time.Date(2026, time.July, 13, 15, 30, 0, 0, time.FixedZone("ART", -3*60*60))
	parametros, err := ParseParametrosConsulta("sircreb", "", ahora)
	if err != nil {
		t.Fatalf("ParseParametrosConsulta() error = %v", err)
	}
	if parametros.Fecha != ahora {
		t.Fatalf("Fecha = %v; se esperaba %v", parametros.Fecha, ahora)
	}
	if parametros.Coeficientes != CoeficientesSIRCREB {
		t.Fatalf("Coeficientes = %q; se esperaba %q", parametros.Coeficientes, CoeficientesSIRCREB)
	}
}

func TestParseParametrosConsultaUsaFechaRecibida(t *testing.T) {
	parametros, err := ParseParametrosConsulta("sirtac", "2025-11-20", time.Now())
	if err != nil {
		t.Fatalf("ParseParametrosConsulta() error = %v", err)
	}
	if parametros.Fecha.Year() != 2025 || parametros.Fecha.Month() != time.November || parametros.Fecha.Day() != 20 {
		t.Fatalf("Fecha = %v; se esperaba 2025-11-20", parametros.Fecha)
	}
	if parametros.Coeficientes != CoeficientesSIRTAC {
		t.Fatalf("Coeficientes = %q; se esperaba %q", parametros.Coeficientes, CoeficientesSIRTAC)
	}
}

func TestParseParametrosConsultaValidaParametros(t *testing.T) {
	tests := []struct {
		nombre string
		key    string
		date   string
	}{
		{nombre: "key ausente"},
		{nombre: "key inválida", key: "otro"},
		{nombre: "fecha inválida", key: "sircreb", date: "13-07-2026"},
		{nombre: "fecha inexistente", key: "sirtac", date: "2026-02-30"},
	}

	for _, test := range tests {
		t.Run(test.nombre, func(t *testing.T) {
			if _, err := ParseParametrosConsulta(test.key, test.date, time.Now()); err == nil {
				t.Fatal("ParseParametrosConsulta() no devolvió error")
			}
		})
	}
}
