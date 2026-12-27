import test from 'node:test';
import assert from 'node:assert/strict';
import { applyAction, initialState, importRating, rouletteMultiplier, snapshot } from '../garage/economy.js';
import { groups, specials, rarity, wheel } from '../garage/catalog.js';
import { validPlate } from '../src/plate.js';

const zero = () => 0;
const run = (state,type,params={},rand=zero,now=10000) =>
  applyAction(state,{ revision:state.revision, player:0, type, ...params },rand,now);
const starter = { model:'priora' };

test('снимок рейтинга начисляется один раз и переживает изменение позиции',()=>{
  const state = initialState();
  const entry = { twitch_id:'123', display_name:'Test', active_streams:3, counted_messages:9000, score:70 };
  importRating(state,[entry,entry]);
  const p = state.players[2];
  assert.equal(p.balance,3700);
  p.balance -= 2000;
  importRating(state,[{...entry,score:10},entry]);
  assert.equal(p.balance,1700);
  assert.throws(()=>run(state,'stream',{player:2}));
  importRating(state,[{...entry,active_streams:4}]);
  assert.equal(p.balance,2700);
  importRating(state,Array.from({length:110},(_,i)=>({...entry,twitch_id:String(i+500)})));
  assert.equal(snapshot(state,0).ranking.length,100);
  assert.equal(snapshot(state,0).rank,113);
});

test('без машины заезд закрыт, после покупки проверяется реакция и фальстарт',()=>{
  const s = initialState();
  assert.throws(()=>run(s,'ready'));
  assert.throws(()=>run(s,'shop',starter));
  const funded = run(s,'stream').state;
  const shop = run(funded,'shop',starter).state;
  assert.equal(shop.players[0].balance,200);
  const ready = run(shop,'ready').state;
  assert.equal(run(ready,'launch').result.text,'Фальстарт');
  const win = run(ready,'launch',{},zero,12110);
  assert.equal(win.result.elapsed,17510);
  assert.equal(win.state.players[0].wins,1);
  assert.throws(()=>run(win.state,'launch'));
  const removed = run(ready,'equip',{uid:shop.players[0].car}).state;
  assert.throws(()=>run(removed,'launch'));
});

test('продажа атомарна, активный предмет защищён, повторная покупка отклоняется',()=>{
  const state = initialState();
  const lot = { uid:1, price:600 };
  assert.throws(()=>run(state,'buy',{...lot,price:1}));
  assert.throws(()=>run(state,'buy',{...lot,player:1}));
  const sold = run(state,'buy',lot).state;
  assert.equal(sold.players[0].balance,1600);
  assert.equal(sold.players[1].balance,26450);
  assert.equal(sold.items[0].owner,0);
  assert.throws(()=>run(sold,'buy',lot));
  assert.throws(()=>run(sold,'roll',{revision:0}));
  const active = run(sold,'equip',lot).state;
  assert.throws(()=>run(active,'list',lot));
  assert.throws(()=>run(sold,'list',{...lot,price:-1}));
  const listed = run(sold,'list',lot).state;
  assert.throws(()=>run(listed,'equip',lot));
  assert.equal(run(listed,'cancel',lot).state.items[0].price,undefined);
  assert.equal(run(listed,'buy',{...lot,player:1}).state.items[0].owner,1);
});

test('предметы стримера выдаются в единственном экземпляре, номер зарезервирован',()=>{
  let s = initialState();
  for (const special of specials) {
    const {state,result} = run(s,'crate',{player:1});
    assert.equal(result.award.id,special.id);
    s = state;
  }
  assert.equal(rarity('Х001АМ193'),'Стример');
  assert.equal(rarity('К707МР77'),'Зеркальный');
  assert.equal(rarity('Х777АВ93'),'Легендарный');
  const {state,result} = run(s,'crate',{player:1});
  assert.ok(validPlate(result.award.plate));
  assert.throws(()=>run(state,'roll'));
  const forced = [0,11,0,4,2,1,1,1,1,1];
  assert.notEqual(run(s,'roll',{},()=>forced.shift()).result.award.plate,'Х001АМ193');
});

test('выплаты рулетки, зеро и все секторы колеса',()=>{
  for (const [bet] of groups) {
    assert.equal(rouletteMultiplier(bet,0),0);
    assert.equal(Array.from({length:37},(_,i)=>rouletteMultiplier(bet,i)).reduce((a,b)=>a+b),36);
  }
  assert.equal(rouletteMultiplier(0,0),36);
  assert.throws(()=>rouletteMultiplier(37,12));
  assert.equal(wheel.reduce((sum,w)=>sum+w.weight,0),100);
  const s = initialState();
  assert.equal(run(s,'wheel',{stake:100},()=>999).state.players[0].balance,4100);
  assert.equal(run(s,'wheel',{stake:100}).state.players[0].balance,2100);
  assert.throws(()=>run(s,'wheel',{stake:-99}));
  assert.throws(()=>run(s,'roulette',{stake:100.1,bet:0}));
});

test('минёр скрывает поле и позволяет получить выигрыш ровно один раз',()=>{
  const {state} = run(initialState(),'mines',{stake:100,count:3});
  assert.equal(snapshot(state,0).me.mine.bombs,undefined);
  assert.throws(()=>run(state,'cash'));
  const safe = run(state,'reveal',{cell:7}).state;
  assert.throws(()=>run(safe,'reveal',{cell:7}));
  const cash = run(safe,'cash').state;
  assert.equal(cash.players[0].balance,2210);
  assert.throws(()=>run(cash,'cash'));
  const loss = run(safe,'reveal',{cell:1}).state;
  assert.equal(loss.players[0].balance,2100);
  assert.throws(()=>run(loss,'cash'));
});
