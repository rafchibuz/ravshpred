import test from 'node:test';
import assert from 'node:assert/strict';
import { applyAction, initialState, tick, snapshot } from '../garage/economy.js';
import { specs, telemetry, parts } from '../garage/drive.js';
import { cars } from '../garage/catalog.js';

const zero = () => 0;
const run = (state, player, type, params = {}, now = 10000) =>
  applyAction(state, {revision:state.revision, player, type, ...params}, zero, now).state;

function funded() {
  let s = initialState();
  s = run(s,0,'stream');
  for (const p of [0,1]) s = run(s,p,'shop',{model:'priora'});
  return s;
}

function matched() {
  const challenge = run(funded(),0,'challenge',{stake:100});
  return run(challenge,1,'join',{room:challenge.rooms[0].id, stake:100});
}

function race() {
  const state = matched();
  const id = state.rooms[0].id;
  const revision = state.revision;
  const first = run(state,0,'confirm',{room:id});
  return run(first,1,'confirm',{room:id,revision});
}

function drive(state,player,step,elapsed) {
  const {green,id} = state.rooms[0];
  return run(state,player,'drive',{room:id,step,revision:0},green+elapsed);
}

function finish(state, reactions) {
  for (let step=0; step<5; step++) {
    for (const player of [0,1]) {
      const room = state.rooms[0];
      const driver = room.drivers[player];
      const end = telemetry(driver,driver.inputs.at(-1)).end;
      state = drive(state,player,step,step ? end-50 : reactions[player]);
    }
  }
  return tick(state, state.rooms[0].green+30000);
}

test('доступ к заездам требует свою машину, эксклюзив нельзя купить в салоне',()=>{
  const s = initialState();
  for (const type of ['practice','challenge']) assert.throws(()=>run(s,0,type,{stake:100}));
  assert.throws(()=>run(s,0,'shop',{model:'priora'}));
  assert.throws(()=>run(s,1,'shop',{model:'m5'}));
  assert.equal(cars.filter(c=>c.price).length,10);
  const open = run(funded(),0,'challenge',{stake:100});
  const noCar = run(open,1,'equip',{uid:open.players[1].car});
  assert.throws(()=>run(noCar,1,'join',{room:open.rooms[0].id,stake:100}));
});

test('ставки резервируются, одновременные команды не конфликтуют, банк выплачивается один раз',()=>{
  const s = race();
  assert.equal(s.players[0].balance,100);
  assert.equal(s.players[1].balance,22750);
  const done = finish(s,[150,320]);
  assert.equal(done.rooms.length,0);
  assert.equal(done.players[0].lastRace.own.finish,17550);
  assert.equal(done.players[0].lastRace.rival.finish,17720);
  assert.equal(done.players[0].balance,300);
  assert.equal(done.players[1].balance,22750);
  assert.equal(done.players[0].wins,1);
  assert.equal(done.players[1].races,1);
  const saved = JSON.parse(JSON.stringify(done));
  assert.deepEqual(tick(saved,1000000),done);
  assert.throws(()=>run(saved,0,'drive',{room:s.rooms[0].id,step:4}));
});

test('отмена, истечение срока, ничья и два схода возвращают обе ставки',()=>{
  const s = matched();
  const room = s.rooms[0];
  for (const done of [
    run(s,1,'withdraw',{room:room.id}),
    tick(s,room.expires),
    finish(race(),[300,300]),
    tick(race(),99999),
    drive(drive(race(),0,0,-500),1,0,-200),
  ]) {
    assert.equal(done.players[0].balance,200);
    assert.equal(done.players[1].balance,22850);
    assert.equal(done.rooms.length,0);
  }
  const open = run(funded(),0,'challenge',{stake:10});
  assert.equal(tick(open,open.rooms[0].expires).players[0].balance,200);
});

test('нельзя изменить взнос, собственную машину или повторить команду гонщика',()=>{
  const s = funded();
  for (const stake of [-10,0,9,10.5,201,10001]) assert.throws(()=>run(s,0,'challenge',{stake}));
  const open = run(s,0,'challenge',{stake:100});
  const room = open.rooms[0].id;
  assert.throws(()=>run(open,0,'join',{room,stake:100}));
  assert.throws(()=>run(open,1,'join',{room,stake:10}));
  const live = race();
  const uid = live.players[1].car;
  for (const type of ['equip','tune','shop','list','withdraw','practice'])
    assert.throws(()=>run(live,1,type,{uid,model:'priora',room,part:'tires',price:100}));
  const started = drive(live,0,0,250);
  assert.throws(()=>drive(started,0,0,300));
  assert.throws(()=>drive(started,0,1,260));
  assert.throws(()=>drive(started,0,1,9000));
});

test('неровное переключение стоит времени, после отсечки соперник должен доехать',()=>{
  const d = {inputs:[100],...specs({id:'priora'})};
  const {end} = telemetry(d,100);
  for (const offset of [-500,-100,300]) {
    const status = telemetry({...d,inputs:[100,end+offset]},end+offset);
    assert.equal(status.shifts[0].loss>0,offset!==-100);
  }
  let s = drive(race(),0,0,100);
  s = drive(s,1,0,200);
  for(let i=1;i<=4;i++) {
    const other = s.rooms[0].drivers[1];
    s = drive(s,1,i,telemetry(other,other.inputs.at(-1)).end);
  }
  const done = tick(JSON.parse(JSON.stringify(s)),99999);
  assert.equal(done.players[0].lastRace.own.fault,'Отсечка');
  assert.equal(done.players[1].balance,22950);
  assert.equal(done.players[1].wins,1);
});

test('в тренировке нет ставок, после фальстарта побеждает бот',()=>{
  const s = run(funded(),0,'practice');
  const done = tick(drive(s,0,0,-400),99999);
  assert.equal(done.players[0].lastRace.own.fault,'Фальстарт');
  assert.equal(done.players[0].balance,200);
  assert.equal(done.players[0].lastRace.title,'Поражение');
});

test('улучшения влияют на параметры конкретной машины и сохраняются при продаже',()=>{
  let s = funded();
  const uid = s.players[1].car;
  const item = () => s.items.find(i=>i.uid===uid);
  assert.throws(()=>run(s,0,'tune',{uid,part:'engine'}));
  assert.throws(()=>run(s,1,'tune',{uid:1,part:'tires'}));
  for (const part of parts) {
    for (let i=0;i<3;i++) s=run(s,1,'tune',{uid,part:part.key});
    assert.throws(()=>run(s,1,'tune',{uid,part:part.key}));
  }
  const stats = specs(item());
  assert.deepEqual(stats,{level:9,time:15474,window:440});
  s=run(s,1,'equip',{uid});
  s=run(s,1,'list',{uid,price:150});
  assert.throws(()=>run(s,1,'tune',{uid,part:'tires'}));
  s=run(s,0,'buy',{uid,price:150});
  s=run(s,0,'equip',{uid});
  const view = snapshot(run(s,0,'practice'),0);
  assert.equal(view.room.drivers[0].time,stats.time);
  assert.equal(view.room.drivers[0].window,stats.window);
});
