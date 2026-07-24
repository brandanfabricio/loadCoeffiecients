"use strict";

const COEFFICIENT_IDS = {
  sircreb: "1",
  sirtac: "3",
};

function parseArgs(args, now = new Date()) {
  let key = "";
  let date = "";

  for (let index = 0; index < args.length; index += 1) {
    const argument = args[index];

    if (argument === "-key" || argument === "--key") {
      key = args[++index] || "";
    } else if (argument === "-date" || argument === "--date") {
      date = args[++index] || "";
    } else if (argument === "-h" || argument === "--help") {
      return { help: true };
    } else {
      throw new Error(`argumento no reconocido: ${argument}`);
    }
  }

  key = key.trim().toLowerCase();
  if (!COEFFICIENT_IDS[key]) {
    throw new Error("el parámetro -key debe ser sircreb o sirtac");
  }

  const selectedDate = date ? parseDate(date) : now;

  return {
    year: selectedDate.getFullYear(),
    month: selectedDate.getMonth() + 1,
    coefficientId: COEFFICIENT_IDS[key],
  };
}

function parseDate(value) {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) {
    throw new Error("el parámetro -date debe tener el formato YYYY-MM-DD");
  }

  const [year, month, day] = value.split("-").map(Number);
  const date = new Date(year, month - 1, day);

  if (
    date.getFullYear() !== year ||
    date.getMonth() !== month - 1 ||
    date.getDate() !== day
  ) {
    throw new Error("la fecha indicada no existe");
  }

  return date;
}

module.exports = { parseArgs };
