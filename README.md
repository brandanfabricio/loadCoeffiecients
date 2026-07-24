# Réplica en Node.js y Playwright

Esta carpeta replica la CLI original escrita en Go sin modificarla.

## Qué hace

1. Recibe `-key sircreb` o `-key sirtac`.
2. Usa la fecha actual, o la indicada con `-date YYYY-MM-DD`.
3. Abre la consulta de SIRCREB en Chromium sin interfaz gráfica.
4. Completa el mismo CUIT que usa el proyecto original.
5. Selecciona año, mes y tipo de coeficiente.
6. Imprime la tabla obtenida como JSON.

## Instalación

```bash
cd node-playwright
npm install
npm run install-browser
```

## Uso

```bash
npm start -- -key sircreb
npm start -- -key sirtac -date 2025-11-20
```

Los mensajes de progreso se escriben en `stderr`; el JSON se escribe en
`stdout`, igual que en la aplicación original.

## Pruebas

```bash
npm test
```
