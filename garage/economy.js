import { parts } from './drive.js';
import { validStyle, quote } from './style.js';
import { advanceRaces, myRoom, raceAction } from './duels.js';
import { randomInt } from 'node:crypto';
import { cars, specials, plateCost, crateCost, wheel, reds, groups, minePayout } from './catalog.js';
import { letters, regions, spinPlate, tierOf, conditionOf } from './plates.js';
import { validPlate } from '../src/plate.js';

function check(ok, message = 'Проверьте параметры действия') {
  if (!ok) throw new Error(message);
}
function integer(value, min, max) {
  check(Number.isSafeInteger(value) && value >= min && value <= max);
  return value;
}
function post(player, amount, text) {
  check(player.balance + amount >= 0, 'Недостаточно монет');
  player.balance += amount;
  player.log.unshift({ amount, text, time: Date.now(), balance: player.balance });
  player.log.length = Math.min(100, player.log.length);
}

// Use cumulative totals. A recalculation cannot take money away or pay twice.
export function syncRating(player, entry) {
  const streams = integer(entry.active_streams, 0, 1000000);
  const messages = integer(entry.counted_messages, 0, 1000000000);
  const score = Math.round(entry.score);
  integer(score, 0, 100);
  const earned = streams * 900 + Math.min(messages, streams * 10) * 10 + (streams ? score * 10 : 0);
  if (earned > player.earned) {
    post(player, earned - player.earned, 'Активность на эфирах');
    player.earned = earned;
  }
  player.stats = { active_streams: streams, counted_messages: messages, score };
}

function viewer(name, entry) {
  const player = { name, balance: 0, earned: 0, log: [], wins: 0, races: 0, best: null };
  syncRating(player, entry);
  return player;
}
export function initialState() {
  const players = [
    viewer('Rookie', { active_streams: 2, counted_messages: 20, score: 20 }),
    viewer('Turbo', { active_streams: 25, counted_messages: 370, score: 85 }),
  ];
  const state = { revision: 0, players, items: [], next: 1 };
  const offer = issue(state, 1, { plate: 'А707МР77' });
  offer.price = 600;
  return state;
}
export function importRating(state, entries) {
  check(Array.isArray(entries) && entries.length, 'В снимке нет участников');
  for (const entry of entries) {
    check(/^\d+$/.test(entry.twitch_id) && typeof entry.display_name === 'string');
    const id = String(entry.twitch_id);
    const known = state.players.find(p => p.twitch === id);
    if (known) syncRating(known, entry);
    else state.players.push({ ...viewer(entry.display_name, entry), twitch: id });
  }
}
function issue(state, owner, data) {
  const item = { uid: state.next++, owner, ...data };
  state.items.push(item);
  return item;
}

function rollPlate(state, mirror, rand) {
  const used = new Set([...state.items, ...specials].map(i => i.plate));
  const pick = a => a[rand(a.length)];
  const letter = () => pick(letters);
  for (let i = 0; i < 100; i++) {
    const digits = String(rand(999) + 1).padStart(3, '0');
    const plate = letter() + (mirror ? digits.slice(0,2) + digits[0] : digits)
      + letter() + letter() + pick(regions);
    if (validPlate(plate) && !used.has(plate)) return { plate };
  }
  throw new Error('Не удалось подобрать свободный номер');
}
export function rouletteMultiplier(bet, result) {
  if (Number.isInteger(bet)) return integer(bet, 0, 36) === result ? 36 : 0;
  const group = groups.find(([id]) => id === bet);
  check(group);
  if (result === 0) return 0;
  const hits = [reds.includes(result) ? 'red' : 'black', result % 2 ? 'odd' : 'even',
    result <= 18 ? 'low' : 'high', 'd' + Math.ceil(result / 12), 'c' + ((result-1) % 3 + 1)];
  return hits.includes(bet) ? group[2] : 0;
}
function play(p, a, rand) {
  if (a.type === 'reveal' || a.type === 'cash') {
    const game = p.mine;
    check(game, 'Партия завершена');
    const { stake, bombs, opened } = game;
    if (a.type === 'reveal') {
      integer(a.cell, 0, 24);
      check(!opened.includes(a.cell));
      if (bombs.includes(a.cell)) {
        delete p.mine;
        post(p, 0, 'Минёр · мина');
        return { text: 'Мина! Ставка потеряна', bombs, opened };
      }
      opened.push(a.cell);
      if (opened.length + bombs.length < 25) return { text: 'Клетка безопасна' };
    }
    check(opened.length);
    const prize = minePayout(stake, bombs.length, opened.length);
    delete p.mine;
    post(p, prize, 'Минёр · выплата');
    return { text: 'Получено ' + prize + ' R$', bombs, opened };
  }
  const stake = integer(a.stake, 10, 1000);
  check(stake <= p.balance, 'Недостаточно монет');
  if (a.type === 'mines') {
    check(!p.mine, 'Сначала завершите партию');
    const count = integer(a.count, 1, 24);
    const cells = Array.from({length:25}, (_,i) => i);
    const bombs = Array.from({length:count}, () => cells.splice(rand(cells.length),1)[0]);
    post(p, -stake, 'Минёр · ставка');
    p.mine = { stake, bombs, opened: [] };
    return { text: 'Выберите клетку' };
  }
  let x, text;
  if (a.type === 'wheel') {
    const roll = rand(1000);
    let sum = 0;
    x = wheel.find(s => roll < (sum += Math.round(s.weight * 10))).x;
    text = 'Колесо · ×' + x;
  } else {
    const result = rand(37);
    x = rouletteMultiplier(a.bet, result);
    text = 'Рулетка · ' + result + ' · ×' + x;
  }
  post(p, stake * (x-1), text + ' · ставка ' + stake);
  return { text: text + ' · выплата ' + stake*x + ' R$', x };
}
function execute(state, a, rand, now) {
  const who = integer(a.player, 0, state.players.length - 1);
  const p = state.players[who];
  const my = uid => state.items.find(i => i.uid === uid && i.owner === who);
  const item = my(a.uid);
  const inUse = i => i.uid === p.car || i.uid === p.plate;
  if (['shop','equip','tune','customize'].includes(a.type))
    check(!myRoom(state,who), 'Завершите заезд или отмените вызов');
  switch (a.type) {
    case 'customize': {
      check(item && !item.plate && !item.price, 'Выберите свою машину вне продажи');
      check(validStyle(a.style), 'Проверьте параметры внешнего вида');
      const {price,unlock,changed} = quote(item,a.style);
      check(changed, 'Оформление уже установлено');
      check(a.price===price, 'Стоимость изменилась');
      if (price) post(p,-price,item.name+' · внешний вид');
      item.unlocked = [...(item.unlocked || []),...unlock];
      item.style = {...a.style};
      return {text:item.name+' · внешний вид сохранён'};
    }
    case 'tune': {
      check(item && !item.plate && !item.price, 'Выберите свою машину вне продажи');
      const part = parts.find(x => x.key === a.part);
      check(part);
      item.mods ??= {};
      const level = item.mods[part.key] || 0;
      check(level < part.costs.length, 'Уже максимальный уровень');
      post(p, -part.costs[level], item.name + ' · ' + part.name + ' ' + (level+1));
      item.mods[part.key] = level + 1;
      return {text:part.name + ' · уровень ' + (level+1)};
    }
    case 'stream': {
      check(!p.twitch, 'Симуляция доступна только в демопрофиле');
      const s = p.stats;
      const before = p.balance;
      syncRating(p, { ...s, active_streams: s.active_streams+1, counted_messages: s.counted_messages+10 });
      return { text: 'Тестовый эфир · +' + (p.balance - before) + ' R$' };
    }
    case 'shop': {
      const car = cars.find(c => c.price && c.id === a.model);
      check(car);
      post(p, -car.price, 'Автосалон · ' + car.name);
      p.car = issue(state, who, { id: car.id, name: car.name }).uid;
      delete p.race;
      return { text: car.name + ' в гараже. Драг открыт!' };
    }
    case 'roll':
    case 'crate': {
      const crate = a.type === 'crate';
      const cost = crate ? crateCost : plateCost;
      check(p.balance >= cost, 'Недостаточно монет');
      const available = specials.filter(s => !state.items.some(i => i.id === s.id || (s.plate && i.plate === s.plate)));
      const roll = crate ? rand(100) : 99;
      const data = !crate ? spinPlate(state.items, rand) : (roll === 0 && available.length)
        ? available[rand(available.length)] : rollPlate(state, roll >= 1 && roll <= 20, rand);
      const award = issue(state, who, data.plate ? {...data, wear:rand(10000)} : data);
      const text = (award.plate || award.name) + ' · ' + (award.plate ? tierOf(award.plate).title + ' · ' + conditionOf(award).title : 'Стример');
      post(p, -cost, (crate ? 'Контейнер · ' : 'МРЭО · ') + text);
      return { text, award };
    }
    case 'equip':
      check(item && !item.price, 'Снимите предмет с продажи');
      if (item.plate) p.plate = inUse(item) ? null : item.uid;
      else {
        p.car = inUse(item) ? null : item.uid;
        delete p.race;
      }
      return { text: inUse(item) ? 'Выбрано для заезда' : 'Снято' };
    case 'list':
      check(item && !item.price && !inUse(item), 'Сначала снимите предмет');
      item.price = integer(a.price, 1, 10000000);
      return { text: 'Предмет выставлен' };
    case 'cancel':
      check(item?.price);
      delete item.price;
      return { text: 'Лот снят' };
    case 'buy': {
      const lot = state.items.find(i => i.uid === a.uid);
      check(lot?.price && lot.price === a.price && lot.owner !== who, 'Лот недоступен');
      const name = lot.plate || lot.name;
      post(p, -lot.price, 'Куплено · ' + name);
      post(state.players[lot.owner], lot.price, 'Продано · ' + name);
      lot.owner = who;
      delete lot.price;
      return { text: name + ' в гараже' };
    }
    case 'practice': case 'challenge': case 'join': case 'withdraw': case 'confirm': case 'drive':
      return raceAction(state,a,rand,now,post);
    case 'wheel': case 'roulette': case 'mines': case 'reveal': case 'cash':
      return play(p, a, rand);
    default: throw new Error('Неизвестное действие');
  }
}

export function tick(source, now = Date.now()) {
  return advanceRaces(source, now, post);
}

export function applyAction(source, action, rand = randomInt, now = Date.now()) {
  // Parallel controls are checked against room identity and each driver's own input sequence.
  if (!['drive','confirm','withdraw','join'].includes(action.type))
    check(source.revision === action.revision, 'Данные обновились. Проверьте баланс и повторите действие');
  const state = structuredClone(source);
  const result = execute(state, action, rand, now);
  state.revision++;
  return { state: tick(state,now), result };
}

export function snapshot(state, player) {
  const me = structuredClone(state.players[integer(player, 0, state.players.length - 1)]);
  if (me.mine) {
    me.mine.count = me.mine.bombs.length;
    delete me.mine.bombs;
  }
  const names = state.players.map(p => p.name);
  const ranking = state.players.map((p,id) => ({ id, name:p.name, balance:p.balance }))
    .sort((a,b) => b.balance - a.balance || a.id-b.id);
  const room = myRoom(state,player);
  const challenges = (state.rooms || []).filter(r => r.drivers.length === 1)
    .map(r => ({id:r.id, host:r.drivers[0], stake:r.stake}));
  return { revision: state.revision, player, names, me, items: state.items, room, challenges,
    ranking: ranking.slice(0,100), rank: ranking.findIndex(p => p.id === player) + 1 };
}
