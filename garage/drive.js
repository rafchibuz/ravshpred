import { cars } from './catalog.js';

export const parts = [
  { key: 'engine', name: 'Двигатель', style:['Полоса на дверях','Гоночные полосы','Полосы и стартовый номер'], effect: '−3% базового времени', costs: [800, 1800, 3600] },
  { key: 'tires', name: 'Слики', style:['Серебристые диски','Бронзовые диски','Золотые диски'], effect: '−0,12 с на разгоне', costs: [400, 900, 1600] },
  { key: 'gearbox', name: 'Коробка передач', style:['Бирюзовая подсветка','Фиолетовая подсветка','Янтарная подсветка'], effect: '+60 мс к зелёной зоне', costs: [500, 1100, 2200] },
];

export function specs(item) {
  const car = cars.find(c => c.id === item.id);
  const {engine = 0, tires = 0, gearbox = 0} = item.mods || {};
  const time = Math.round(car.time * 1000 * (1 - .03 * engine)) - 120 * tires;
  return {time, window: 260 + 60 * gearbox, level: engine + tires + gearbox};
}

// Each input is a server timestamp relative to the green light, starting with launch.
// A short shift leaves more acceleration for the next gear. A late shift hits the limiter.
const fractions = [.14, .17, .20, .23];
export const gears = fractions.length + 1;
export const launchLimit = 5000;
export const limiterLimit = 2500;

export function telemetry(driver, elapsed) {
  const { time, window, inputs } = driver;
  const launch = inputs[0];
  const idle = { gear: 0, distance: 0, rpm: 0, shifts: [] };
  if (launch === undefined || elapsed < launch)
    return elapsed >= launchLimit ? {...idle, fault: 'Пропуск старта'} : idle;
  if (launch < 0) return {...idle, fault: 'Фальстарт'};

  let start = launch;
  let target = 0;
  let progress = 0;
  const shifts = [];
  for (let gear = 1; gear <= gears; gear++) {
    const final = gear === gears;
    target = final ? time : target + Math.round(time * fractions[gear-1]);

    const ideal = target - progress;
    const end = start + ideal;
    const shift = inputs[gear];
    if (final || shift === undefined || shift > elapsed) {
      const current = Math.max(0, Math.min(ideal, elapsed - start));
      const distance = 402 * Math.pow((progress + current) / time, 1.57);
      const status = { gear, shifts, distance, end, start, rpm: current / ideal };
      if (final && elapsed >= end) return {...status, finish: end};
      if (!final && elapsed >= end + limiterLimit) return {...status, fault: 'Отсечка'};
      return status;
    }
    const early = Math.max(0, end - window - shift);
    const late = Math.max(0, shift - end);
    const loss = Math.round(early * .55) + late;
    shifts.push({loss, label: early ? 'Рано' : late ? 'Поздно' : 'Идеально'});
    progress += Math.min(ideal, shift - start);
    // Keep the remaining part of a short gear in the next interval.
    start = shift + (early ? loss : 0);
  }
}

export function botInputs(time, rand) {
  const inputs = [250 + rand(250)];
  let end = inputs[0];
  for (const fraction of fractions) {
    end += Math.round(time * fraction) + rand(120);
    inputs.push(end);
  }
  return inputs;
}
