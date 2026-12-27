import test from 'node:test';
import assert from 'node:assert/strict';
import { cars } from '../garage/catalog.js';
import { camera, profiles } from '../garage/track.js';
import { telemetry, specs, botInputs } from '../garage/drive.js';

test('у каждой машины есть отдельный кузов и две оси внутри спрайта',()=>{
  assert.equal(new Set(cars.map(c=>profiles[c.id])).size,cars.length);
  for(const car of cars) {
    const [left,top,right,bottom,x1,y1,x2,y2,r] = profiles[car.id];
    assert.ok(left>=0 && right<=1350 && top>=0 && bottom<=752,car.name);
    assert.ok(left<x1-r && x1<x2 && x2+r<right,car.name);
    for(const y of [y1,y2]) assert.ok(top<y-r && y+r<bottom,car.name);
  }
});

test('камера удерживает обе машины в кадре при отрыве и сходе на старте',()=>{
  for(const [w,h] of [[320,260],[470,142],[610,315],[1176,416]]) {
    for(const a of [0,1,25,200,400,402]) for(const b of [0,10,75,200,402]) {
      const view = camera(w,h,[a,b]);
      for(const d of [a,b]) assert.ok(view.x(d)>=view.size && view.x(d)<=w);
      assert.equal(Math.sign(view.x(a)-view.x(b)),Math.sign(a-b));
      assert.ok(view.x(0)<=view.x(a) && view.x(402)>=view.x(b));
    }
  }
});

test('линии старта и финиша совпадают с бамперами в момент пересечения',()=>{
  const racers = cars.slice(0,2).map(car=>({
    ...specs(car), inputs:botInputs(specs(car).time,()=>0),
  }));
  let prev = -Infinity;
  for(let time=0;time<=18000;time+=25){
    const distances = racers.map(d=>telemetry(d,time).distance);
    const view = camera(1100,376,distances);
    assert.ok(view.scroll >= prev);
    prev = view.scroll;
    for(const d of distances) {
      assert.equal(view.x(0)===view.x(d),d===0);
      assert.equal(view.x(402)===view.x(d),d===402);
    }
  }
});
