import test from 'node:test';
import assert from 'node:assert/strict';
import { applyAction, initialState, snapshot } from '../garage/economy.js';
import { cars } from '../garage/catalog.js';
import { specs } from '../garage/drive.js';
import { appearance, quote, styles } from '../garage/style.js';
import { panels } from '../garage/body.js';
import { profiles } from '../garage/track.js';

const full={paint:'#06cee7',rims:5,tint:3,spoiler:3,kit:3,neon:'#ff309b'};
const run=(s,player,type,data={})=>applyAction(s,{player,type,revision:s.revision,...data},()=>0,10000).state;
const shop=(s,player)=>run(s,player,'shop',{model:'vaz06'});
const active=(s,player)=>s.items.find(i=>i.uid===s.players[player].car);
function save(s,player,style,options={}) {
  const car=active(s,player);
  return run(s,player,'customize',{uid:car.uid,style,price:quote(car,style).price,...options});
}

test('для каждого кузова заданы стёкла, защита фар и точка крепления спойлера',()=>{
  for (const {id} of cars) {
    const [l,t,r,b]=profiles[id];
    const [mid,x,y,windows,trim]=panels[id];
    assert.ok(x>=l && x<r && y>=t && y<b && mid>0 && mid<255,id);
    assert.ok(windows.startsWith('M') && trim.startsWith('M'),id);
  }
});

test('покупка по категориям привязана к экземпляру, смена и сброс бесплатны',()=>{
  let s=shop(initialState(),1);
  const old=active(s,1);
  const balance=s.players[1].balance;
  const price=Object.values(styles).reduce((sum,o)=>sum+o.price,0);
  s=save(s,1,full);
  assert.equal(s.players[1].balance,balance-price);
  assert.deepEqual(specs(active(s,1)),specs(old));
  assert.deepEqual(appearance(active(s,1)),full);
  assert.throws(()=>save(s,1,full));
  s=save(s,1,{});
  assert.deepEqual(appearance(active(s,1)),appearance(old));
  s=save(s,1,{...full,paint:'#1256be'});
  assert.equal(s.players[1].balance,balance-price);
  const second=shop(s,1);
  assert.equal(quote(active(second,1),full).price,price);
  assert.equal(active(second,1).style,undefined);
});

test('сервер отвергает подмену цены, чужой автомобиль, лот, неверный цвет и нехватку средств',()=>{
  const s=shop(shop(run(initialState(),0,'stream'),0),1);
  assert.throws(()=>save(s,0,full),/Недостаточно/);
  assert.throws(()=>save(s,1,full,{price:0}),/Стоимость/);
  for(const style of [null,[],{rims:6},{kit:1.5},{paint:'#fff'},{neon:'orange'},{mods:3},{tint:-1},{spoiler:'3'}])
    assert.throws(()=>run(s,1,'customize',{uid:active(s,1).uid,style,price:0}),/параметры внешнего/);
  assert.throws(()=>save(s,1,full,{uid:1}));
  assert.throws(()=>save(s,1,full,{uid:active(s,0).uid}));
  const second=shop(s,1);
  const uid=active(s,1).uid;
  const listed=run(second,1,'list',{uid,price:200});
  assert.throws(()=>save(listed,1,full,{uid}),/вне продажи/);
  assert.equal(active(s,1).style,undefined);
});

test('вид и разблокировки переходят покупателю, выбор дисков и света важнее уровня деталей',()=>{
  let s=shop(initialState(),1);
  const uid=active(s,1).uid;
  for(const part of ['tires','gearbox']) s=run(s,1,'tune',{uid,part});
  assert.equal(appearance(active(s,1)).rims,1);
  assert.ok(appearance(active(s,1)).neon);
  s=save(s,1,{...full,rims:0,neon:0});
  s=run(s,1,'tune',{uid,part:'tires'});
  assert.equal(appearance(active(s,1)).rims,0);
  assert.equal(appearance(active(s,1)).neon,null);
  s=save(s,1,full);
  s=run(s,1,'equip',{uid});
  s=run(s,1,'list',{uid,price:100});
  s=run(s,0,'buy',{uid,price:100});
  s=run(s,0,'equip',{uid});
  assert.deepEqual(appearance(active(s,0)),full);
  assert.equal(quote(active(s,0),{...full,rims:3}).price,0);
});

test('в обеих копиях дуэли видны две разные сборки одной модели, замена до финиша запрещена',()=>{
  let s=initialState();
  for(let i=0;i<3;i++) s=run(s,0,'stream');
  const other={paint:'#ed7113',tint:1,spoiler:2,kit:2,rims:3,neon:'#2567fa'};
  s=save(shop(s,0),0,full);
  s=save(shop(s,1),1,other);
  const bot=run(s,1,'practice').rooms[0].drivers[1];
  assert.deepEqual(bot.style,{});
  s=run(s,0,'challenge',{stake:100});
  const room=s.rooms[0].id;
  assert.throws(()=>save(s,0,{}),/заезд/);
  s=run(s,1,'join',{room,stake:100});
  for(const p of [0,1]) s=run(s,p,'confirm',{room});
  for(const p of [0,1]) {
    const duel=snapshot(JSON.parse(JSON.stringify(s)),p).room;
    assert.deepEqual(duel.drivers.map(d=>d.style),[full,other]);
    assert.throws(()=>save(s,p,{}),/заезд/);
  }
});
