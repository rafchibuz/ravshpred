const latin = 'ABEKMHOPCTYX';
const cyrillic = 'АВЕКМНОРСТУХ';

export function normalizePlate(value) {
  return value.toUpperCase().replace(/[ -]/g, '').replace(/[ABEKMHOPCTYX]/g, ch => cyrillic[latin.indexOf(ch)]);
}

export function validPlate(raw) {
  const value = normalizePlate(raw);
  return /^[АВЕКМНОРСТУХ]\d{3}[АВЕКМНОРСТУХ]{2}(?:[1-9]?\d{2})$/.test(value)
    && !value.includes('000') && !value.endsWith('00');
}
