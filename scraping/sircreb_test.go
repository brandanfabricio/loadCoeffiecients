package scraping

import (
	"net/http/httptest"
	"testing"
	"time"
)

func TestParseParametrosConsultaUsaFechaActual(t *testing.T) {
	ahora := time.Date(2026, time.July, 1, 15, 30, 0, 0, time.FixedZone("ART", -3*60*60))
	request := httptest.NewRequest("GET", "/api/test?coeficientes=1", nil)

	parametros, err := parseParametrosConsulta(request, ahora)
	if err != nil {
		t.Fatalf("parseParametrosConsulta() error = %v", err)
	}
	if parametros.Fecha != ahora {
		t.Fatalf("Fecha = %v; se esperaba %v", parametros.Fecha, ahora)
	}
	if parametros.Coeficientes != CoeficientesSIRCREB {
		t.Fatalf("Coeficientes = %q; se esperaba %q", parametros.Coeficientes, CoeficientesSIRCREB)
	}
}

func TestParseParametrosConsultaUsaFechaRecibida(t *testing.T) {
	request := httptest.NewRequest("GET", "/api/test?fecha=2025-11-20&coeficientes=3", nil)

	parametros, err := parseParametrosConsulta(request, time.Now())
	if err != nil {
		t.Fatalf("parseParametrosConsulta() error = %v", err)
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
		url    string
	}{
		{nombre: "coeficientes ausente", url: "/api/test"},
		{nombre: "coeficientes inválido", url: "/api/test?coeficientes=2"},
		{nombre: "fecha inválida", url: "/api/test?coeficientes=1&fecha=01-07-2026"},
	}

	for _, test := range tests {
		t.Run(test.nombre, func(t *testing.T) {
			request := httptest.NewRequest("GET", test.url, nil)
			if _, err := parseParametrosConsulta(request, time.Now()); err == nil {
				t.Fatal("parseParametrosConsulta() no devolvió error")
			}
		})
	}
}
