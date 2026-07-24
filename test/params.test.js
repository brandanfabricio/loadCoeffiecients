"use strict";

const assert = require("assert");
const { parseArgs } = require("../src/params");

const now = new Date(2026, 6, 13);

assert.deepStrictEqual(parseArgs(["-key", "sircreb"], now), {
  year: 2026,
  month: 7,
  coefficientId: "1",
});

assert.deepStrictEqual(
  parseArgs(["-key", "sirtac", "-date", "2025-11-20"], now),
  { year: 2025, month: 11, coefficientId: "3" }
);

assert.throws(() => parseArgs([], now), /sircreb o sirtac/);
assert.throws(() => parseArgs(["-key", "otro"], now), /sircreb o sirtac/);
assert.throws(
  () => parseArgs(["-key", "sircreb", "-date", "13-07-2026"], now),
  /YYYY-MM-DD/
);
assert.throws(
  () => parseArgs(["-key", "sirtac", "-date", "2026-02-30"], now),
  /no existe/
);

console.log("Pruebas de parámetros: OK");
