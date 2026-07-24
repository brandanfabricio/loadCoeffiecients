"use strict";

const { chromium } = require("playwright");

const URL = "https://sircreb.comarb.gob.ar/sircreb/contribuyente/";
const CUIT = "30-52555824-6";

async function queryCoefficients({ year, month, coefficientId }) {
  const browser = await chromium.launch({ headless: true, timeout: 70000 });

  try {
    const page = await browser.newPage({
      locale: "es-AR",
      userAgent:
        "Mozilla/5.0 (Windows NT 10.0; Win64; x64) " +
        "AppleWebKit/537.36 (KHTML, like Gecko) " +
        "Chrome/120.0.0.0 Safari/537.36",
    });
    page.setDefaultTimeout(60000);

    console.error("Abriendo la página de consulta...");
    await page.goto(URL, { waitUntil: "domcontentloaded", timeout: 60000 });

    await page.locator("#cuit").fill(CUIT);
    await page.locator("#anio").selectOption(String(year));
    await page.locator("#mes").selectOption(String(month));
    await page.locator(`[id="${coefficientId}"]`).check();

    console.error("Consultando coeficientes...");
    await page.locator(".boton.btn.btn-primary").dblclick();
    await page.locator(".table tbody tr").first().waitFor({
      state: "visible",
      timeout: 60000,
    });

    const results = await page.locator(".table tbody tr").evaluateAll((rows) =>
      rows
        .map((row) => {
          const cells = row.querySelectorAll("td");
          if (cells.length < 2) return null;

          return {
            jurisdiccion: cells[0].textContent.trim(),
            coeficiente: cells[1].textContent.trim(),
          };
        })
        .filter(Boolean)
    );

    console.error(`Se extrajeron ${results.length} jurisdicciones`);
    return results;
  } finally {
    await browser.close();
  }
}

module.exports = { queryCoefficients };
