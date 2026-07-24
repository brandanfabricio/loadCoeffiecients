#!/usr/bin/env node
"use strict";

const { parseArgs } = require("./params");
const { queryCoefficients } = require("./scraper");

const HELP = `Uso:
  npm start -- -key <sircreb|sirtac> [-date YYYY-MM-DD]

Ejemplos:
  npm start -- -key sircreb
  npm start -- -key sirtac -date 2025-11-20`;

async function main() {
  try {
    const params = parseArgs(process.argv.slice(2));

    if (params.help) {
      console.log(HELP);
      return;
    }

    const results = await queryCoefficients(params);
    console.log(JSON.stringify(results, null, 2));
  } catch (error) {
    console.error(`Error: ${error.message}`);
    console.error(HELP);
    process.exitCode = 1;
  }
}

main();
