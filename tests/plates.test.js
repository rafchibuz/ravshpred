import test from 'node:test';
import assert from 'node:assert/strict';
import { availability, conditionOf, conditions, letters, regions, spinPlate, tierOf, tiers } from '../garage/plates.js';
import { applyAction, initialState } from '../garage/economy.js';
import { plateCost, specials } from '../garage/catalog.js';
import { validPlate } from '../src/plate.js';

function sequence(...values) {
  return limit=>{
    const n = values.shift() ?? 0;
    assert.ok(n>=0 && n<limit);
    return n;
  };
}

test('цвет и частота каждой серии соответствуют результату автомата на обеих границах',()=>{
  assert.equal(new Set(tiers.map(t=>t.color)).size,tiers.length);
  const weights = availability([]).weights;
  let start=0;
  tiers.forEach((tier,i)=>{
    assert.equal(weights[i],tier.weight);
    if(i<6) assert.equal(tierOf(tier.sample),tier);
    for(const n of [start,start+weights[i]-1]) {
      let first=true;
      const item=spinPlate([],max=>{
        if(first) {first=false;return n;}
        return n===start ? 0 : max-1;
      });
      assert.ok(validPlate(item.plate));
      assert.equal(tierOf(item.plate),tier);
    }
    start+=weights[i];
  });
  assert.equal(start,10000);
});

test('выданный автоматом номер исключается из контейнеров и не меняет износ при продаже',()=>{
  const initial=initialState();
  const action={type:'roll',player:0,revision:0,wear:0};
  const {state,result}=applyAction(initial,action,sequence(9999,0,9550));
  const {uid,plate,wear}=result.award;
  assert.equal(plate,'Х001АМ193');
  assert.equal(wear,9550);
  assert.equal(state.players[0].balance,initial.players[0].balance-plateCost);
  assert.throws(()=>applyAction(state,action),/обновились/);
  const listed=applyAction(state,{type:'list',player:0,revision:1,uid,price:333}).state;
  let current=applyAction(listed,{type:'buy',player:1,revision:2,uid,price:333}).state;
  assert.equal(current.items.find(i=>i.uid===uid).wear,wear);
  for(const _ of specials) {
    current=applyAction(current,{type:'crate',revision:current.revision,player:1},sequence()).state;
  }
  assert.equal(current.items.filter(i=>i.plate===plate).length,1);
  assert.equal(availability(current.items).remaining.length,0);
  assert.notEqual(spinPlate(current.items,sequence(9999)).plate,plate);
});

test('все пять состояний выпадают независимо от серии, старые номера стабильны',()=>{
  const item={plate:'А707МР77'};
  assert.deepEqual(conditionOf(item),conditionOf({...item,owner:3,price:1000}));
  conditions.forEach(({limit},i)=>{
    for (const wear of [conditions[i-1]?.limit || 0,limit-1]) {
      const {result}=applyAction(initialState(),{type:'roll',player:0,revision:0},sequence(0,0,wear));
      assert.equal(conditionOf(result.award).level,i);
      assert.equal(tierOf(result.award.plate),tiers[0]);
    }
  });
  const {result}=applyAction(initialState(),{type:'crate',player:0,revision:0},sequence(90,123,1,2,3,4,700));
  assert.equal(result.award.wear,700);
});

test('последний свободный мифический номер выдаётся один раз, шансы обновляются',()=>{
  const items=[];
  for(const a of letters) for(let d=1;d<=9;d++) for(const region of regions)
    items.push({plate:a+String(d).repeat(3)+a+a+region});
  const last=items.pop();
  assert.equal(spinPlate(items,sequence(9997)).plate,last.plate);
  items.push(last);
  const {weights}=availability(items);
  assert.equal(weights[5],0);
  assert.equal(weights.reduce((a,b)=>a+b),10000);
  assert.equal(tierOf(spinPlate(items,sequence(9997)).plate),tiers[4]);
  assert.equal(tierOf(spinPlate(items,sequence(9998)).plate),tiers[6]);
});
