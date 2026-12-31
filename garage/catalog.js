export const cars = [
  { id: 'priora', name: 'LADA Priora', color: 'Белый жемчуг', time: 17.4, price: 3000, vaz: true },
  { id: 'vaz01', name: 'ВАЗ-2101', color: 'Слоновая кость', time: 21.1, price: 2400, vaz: true },
  { id: 'vaz06', name: 'ВАЗ-2106', color: 'Вишня', time: 19.9, price: 2600, vaz: true },
  { id: 'vaz07', name: 'ВАЗ-2107', color: 'Тёмный изумруд', time: 19.4, price: 2750, vaz: true },
  { id: 'vaz08', name: 'ВАЗ-2108', color: 'Алый', time: 18.8, price: 2800, vaz: true },
  { id: 'vaz14', name: 'ВАЗ-2114', color: 'Серебро', time: 18.2, price: 2900, vaz: true },
  { id: 'vaz12', name: 'ВАЗ-2112', color: 'Сапфир', time: 17.6, price: 2950, vaz: true },
  { id: 'niva', name: 'LADA Niva 4×4', color: 'Хаки', time: 21.8, price: 4100, vaz: true },
  { id: 'granta', name: 'LADA Granta Sport', color: 'Оранжевый', time: 16.9, price: 4800, vaz: true },
  { id: 'vesta', name: 'LADA Vesta Sport', color: 'Белый жемчуг', time: 16.1, price: 7400, vaz: true },
  { id: 'civic', name: 'Honda Civic EK', color: 'Красный', time: 16.6, price: 5500 },
  { id: 'e36', name: 'BMW M3 E36', color: 'Серебро', time: 15.8, price: 9500 },
  { id: 'evo', name: 'Mitsubishi Lancer Evo VII', color: 'Жёлтый', time: 14.9, price: 15000 },
  { id: 'supra', name: 'Toyota Supra A80', color: 'Апельсин', time: 14.1, price: 22000 },
  { id: 'c63', name: 'Mercedes-AMG C 63 S', color: 'Изумруд', time: 13.4, price: 33000 },
  { id: 'rs6', name: 'Audi RS 6 Avant', color: 'Белый жемчуг', time: 12.6, price: 48000 },
  { id: 'gtr', name: 'Nissan GT-R R35', color: 'Графит', time: 11.9, price: 68000 },
  { id: 'porsche', name: 'Porsche 911 Turbo S', color: 'Жёлтый', time: 11.1, price: 96000 },
  { id: 'sf90', name: 'Ferrari SF90 Stradale', color: 'Красный', time: 10.4, price: 145000 },
  { id: 'm5', name: 'BMW M5 F10', color: 'Синий металлик', time: 12.1, edition: 'RavshanN' },
  { id: 'x5', name: 'BMW X5 M', color: 'Графит', time: 12.5, edition: 'RavshanN' },
];
export const specials = [
  ...cars.filter(c => c.edition),
  { id: 'plate193', plate: 'Х001АМ193', edition: 'RavshanN' },
];
export const plateCost = 250;
export const crateCost = 750;
export const wheel = [
  { x: 0, weight: 46.5 }, { x: 1, weight: 30 }, { x: 2, weight: 15 },
  { x: 3, weight: 6 }, { x: 5, weight: 2 }, { x: 20, weight: 0.5 },
];
export const reds = [1,3,5,7,9,12,14,16,18,19,21,23,25,27,30,32,34,36];
export const groups = [
  ['red','Красное',2], ['black','Чёрное',2], ['even','Чёт',2], ['odd','Нечёт',2],
  ['low','1–18',2], ['high','19–36',2],
  ['d1','1–12',3], ['d2','13–24',3], ['d3','25–36',3],
  ['c1','1-я колонка',3], ['c2','2-я колонка',3], ['c3','3-я колонка',3],
];
export function minePayout(stake, count, opened) {
  let total = stake * 0.97;
  for (let i = 0; i < opened; i++) total *= (25 - i) / (25 - count - i);
  return Math.floor(total);
}
