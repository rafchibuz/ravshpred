import { botInputs, specs, telemetry, gears } from './drive.js';

export function myRoom(state, player) {
  return state.rooms?.find(room => room.drivers.some(d => d.player === player));
}

function requireRule(ok, message) {
  if (!ok) throw new Error(message);
}

function driver(state, player) {
  const p = state.players[player];
  const car = state.items.find(i => i.uid === p.car && i.owner === player && !i.price && !i.plate);
  requireRule(car, 'Выберите свою машину в гараже');
  return {
    player, name: p.name, car: car.name, uid: car.uid, model:car.id, mods:{...car.mods}, style:{...car.style}, ...specs(car),
    plate: state.items.find(i => i.uid === p.plate)?.plate, inputs: [], ready: false,
  };
}

function cancel(state, room, post, reason) {
  for (const d of room.drivers) {
    if (room.stake) post(state.players[d.player], room.stake, reason + ' · возврат');
  }
  state.rooms.splice(state.rooms.indexOf(room), 1);
}

export function raceAction(state, a, rand, now, post) {
  const player = a.player;
  const p = state.players[player];
  const current = myRoom(state, player);
  const {type} = a;
  state.rooms ??= [];
  if (type === 'practice' || type === 'challenge' || type === 'join') {
    requireRule(!current, 'Вы уже участвуете в заезде');
    const d = driver(state, player);
    const stake = type === 'practice' ? 0 : a.stake;
    if (type !== 'practice') {
      requireRule(Number.isInteger(stake) && stake >= 10 && stake <= 10000, 'Ставка от 10 до 10 000 R$');
      post(p, -stake, 'Драг · взнос');
    }
    if (type === 'join') {
      const room = state.rooms.find(r => r.id === a.room);
      requireRule(room && room.drivers.length === 1 && room.stake === stake && now < room.expires, 'Вызов недоступен');
      room.drivers.push(d);
      room.expires = now + 60000;
      return {text:'Подтвердите готовность'};
    }
    const room = {id: state.revision + 1, stake, expires: now + 180000, drivers: [d]};
    state.rooms.push(room);
    if (type === 'practice') {
      room.drivers.push({...d, player: null, name: 'Бот', mods:{}, style:{}, plate: null, inputs: botInputs(d.time,rand)});
      room.green = now + 3000 + rand(1000);
    }
    return {text:stake ? 'Вызов открыт' : 'Тренировка'};
  }

  requireRule(current && a.room === current.id, 'Заезд уже завершён');
  const d = current.drivers.find(r => r.player === player);
  if (type === 'withdraw' || type === 'confirm') {
    requireRule(!current.green && now < current.expires, 'Ожидание уже завершено');
    if (type === 'withdraw') {
      cancel(state, current, post, 'Отмена');
      return {text:'Ставка возвращена'};
    }
    requireRule(current.drivers.length === 2 && !d.ready, 'Дождитесь соперника');
    d.ready = true;
    if (current.drivers.every(r => r.ready)) current.green = now + 3000 + rand(1500);
    return {text:'Готово'};
  }
  requireRule(type === 'drive' && current.green && a.step === d.inputs.length, 'Команда устарела');
  const elapsed = now - current.green;
  const status = telemetry(d,elapsed);
  requireRule(!status.fault && status.gear < gears, 'Заезд завершён');
  requireRule(!status.gear || elapsed >= status.start + 250, 'Передача ещё включается');
  d.inputs.push(elapsed);
  return {text:'Передача принята'};
}

function settle(state, room, results, post) {
  const times = results.map(r => r.finish ?? Infinity);
  const winner = times[0] === times[1] ? -1 : times[0] < times[1] ? 0 : 1;
  for (const [i,d] of room.drivers.entries()) {
    if (d.player === null) continue;
    const player = state.players[d.player];
    const other = room.drivers[1-i];
    const payout = winner === -1 ? room.stake : winner === i ? room.stake * 2 : 0;
    const title = winner === -1 ? 'Ничья' : winner === i ? 'Победа' : 'Поражение';
    if (room.stake) post(player,payout,'Драг · ' + title + ' · ' + other.name);
    player.races++;
    if (winner === i) player.wins++;
    if (results[i].finish) player.best = Math.min(player.best ?? Infinity,results[i].finish);
    player.lastRace = {
      title, opponent:other.name, car:d.car, stake:room.stake, payout,
      reaction:d.inputs[0], own:results[i], rival:results[1-i],
    };
  }
  state.rooms.splice(state.rooms.indexOf(room),1);
}

// Resolve from persisted inputs even when both browsers close. Never pay on the client.
export function advanceRaces(source, now, post) {
  let state;
  for (const room of source.rooms || []) {
    const results = room.green && room.drivers.map(d => telemetry(d,now-room.green));
    if (results ? !results.every(r => r.finish || r.fault) : now < room.expires) continue;
    state ??= structuredClone(source);
    const copy = state.rooms.find(r => r.id === room.id);
    if (results) settle(state,copy,results,post);
    else cancel(state,copy,post,'Время ожидания истекло');
    state.revision++;
  }
  return state || source;
}
