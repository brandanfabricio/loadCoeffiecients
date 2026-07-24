package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"loadCoefficients/scraping"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr, time.Now()); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout, stderr io.Writer, ahora time.Time) error {
	flags := flag.NewFlagSet("loadCoefficients", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Uso: loadCoefficients -key <sircreb|sirtac> [-date YYYY-MM-DD]")
		flags.PrintDefaults()
	}

	key := flags.String("key", "", "tipo de coeficiente: sircreb o sirtac (obligatorio)")
	date := flags.String("date", "", "fecha de consulta en formato YYYY-MM-DD (opcional)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("se recibieron argumentos no reconocidos: %v", flags.Args())
	}

	parametros, err := scraping.ParseParametrosConsulta(*key, *date, ahora)
	if err != nil {
		flags.Usage()
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	resultados, err := scraping.Consultar(ctx, parametros, stderr)
	if err != nil {
		return err
	}
	if err := json.NewEncoder(stdout).Encode(resultados); err != nil {
		return fmt.Errorf("no se pudo generar el resultado JSON: %w", err)
	}
	return nil
}
