import React, { useEffect, useState } from 'react';
import { ArrowUp, Check, Flag, Gauge, LockKeyhole, Target, Wrench, Zap, Palette } from 'lucide-react';
import { cars } from './catalog.js';
import { parts, specs, telemetry, gears, limiterLimit, launchLimit } from './drive.js';
import { money, seconds, art, Plate } from './vehicle.jsx';
import { CarPreview } from './CarPreview.jsx';
import { Styling } from './Styling.jsx';
import { RaceTrack } from './RaceTrack.jsx';
import './racing.css';

const stock = cars.filter(c => c.price).sort((a,b)=>a.price-b.price);
const timeOf = d => d.finish ? seconds(d.finish) : d.fault;

export function Showroom({me, act, inventory, goal, pickGoal, room, go}) {
  const [sort,setSort] = useState('price');
  const [vaz,onlyVaz] = useState(false);
  const models = stock.filter(c=>(!vaz || c.vaz) && (sort!=='can' || c.price<=me.balance));
  if (sort==='fast') models.sort((a,b)=>a.time-b.time);
  return <>
    <div className="shop-tools">
      <button className="soft" aria-pressed={vaz} onClick={()=>onlyVaz(!vaz)}>{vaz && <Check/>} АвтоВАЗ · {stock.filter(c=>c.vaz).length}</button>
      <p>Показано {models.length} из {stock.length} · 402 м без тюнинга</p>
      <select aria-label="Сортировка" value={sort} onChange={e=>setSort(e.target.value)}>
        <option value="price">Сначала дешевле</option>
        <option value="fast">Сначала быстрее</option>
        <option value="can">По карману</option>
      </select>
    </div>
    {!models.length && <div className="panel empty">Первая машина стоит {money(stock[0].price)}<button onClick={()=>go('Гараж')}>К эфирам</button></div>}
    <div className="cards showroom">{models.map(c=>{
      const owned = inventory.some(i=>i.id===c.id);
      const short = c.price - me.balance;
      return <article className={'panel item'+(c===goal?' selected-car':'')} key={c.id}>
        <img src={art(c.id)} alt={c.name}/>
        <div className="pad">
          <small className="label"><Gauge size={16}/> {c.time.toFixed(1)} с · {c.color}</small>
          <h3>{c.name}</h3>
          <div className="shop-line"><strong>{money(c.price)}</strong>
            <button onClick={()=>pickGoal(c===goal ? null : c)} aria-pressed={c===goal}>
              {c===goal ? <Check/> : <Target/>}{c===goal ? 'Моя цель' : 'Копить'}
            </button>
          </div>
          <progress value={me.balance} max={c.price}/>
          <button disabled={short>0 || !!room} className="primary" onClick={()=>act('shop',{model:c.id})}>
            {room ? 'Идёт заезд' : short>0 ? 'Ещё '+money(short) : owned ? 'Купить ещё одну' : 'Купить за '+money(c.price)}
          </button>
        </div>
      </article>;
    })}</div>
  </>;
}

export function Goal({goal,me,go}) {
  if (!goal) return null;
  const need = goal.price-me.balance;
  return <section className="panel saving">
    <Target/><div><b>{goal.name}</b> · {money(goal.price)}
      <progress value={me.balance} max={goal.price}/>
    </div>
    <button className="soft" onClick={()=>go('Автосалон')}>{need>0?'Осталось '+money(need):'В автосалон'}</button>
  </section>;
}

export function Tune(ctx) {
  const {car,go} = ctx;
  const [visual,change] = useState(true);
  const [draft,setDraft] = useState(car?.style || {});
  if (!car) return <Locked go={go}/>;
  return <>
    <div className="workshop-tabs">
      <button aria-pressed={visual} onClick={()=>change(true)}><Palette/> Внешний вид</button>
      <button aria-pressed={!visual} onClick={()=>change(false)}><Wrench/> Характеристики</button>
    </div>
    {visual ? <Styling {...ctx} draft={draft} setDraft={setDraft}/> : <Performance {...ctx}/>}
  </>;
}

function Performance({car,me,act,go,room}) {
  const [factory,showFactory] = useState(false);
  const {time,window} = specs(car);
  return <>
    <section className="panel workshop">
      <CarPreview car={car} stock={factory}/>
      <div className="pad">
        <small className="label">{factory?'Заводской вид':'Мастерская'} · #{car.uid}</small>
        <h2>{car.name}</h2>
        <div className="stats">
          <span><b>{seconds(time)}</b>402 метра</span>
          <span><b>{window} мс</b>Зелёная зона</span>
        </div>
        <p>Улучшения устанавливаются на эту машину и остаются на ней при продаже.</p>
        <button className="primary" onClick={()=>go('Драг')}><Flag/> На драг</button>
        {(specs(car).level>0 || Object.keys(car.style || {}).length>0) && <button className="compare" aria-pressed={factory} onClick={()=>showFactory(!factory)}>{factory?'Мой тюнинг':'Заводской вид'}</button>}
      </div>
    </section>
    <div className="cards tuning">
      {parts.map(({key,name,effect,costs,style})=>{
        const level = car.mods?.[key] || 0;
        const cost = costs[level];
        return <article className="panel pad" key={key}>
          <small className="label">Уровень {level} / {costs.length}</small>
          <h3>{name}</h3>
          <div className="levels">{costs.map((price,i)=><i key={price} className={i<level?'installed':''}/>)}</div>
          <p>{effect} за уровень</p>
          <small className="visual-mod">{(key==='tires' && car.style?.rims!=null) || (key==='gearbox' && car.style?.neon!=null) ?
            'Сохранится выбранный внешний вид' : (cost?'Далее · ':'')+style[Math.min(level,style.length-1)]}</small>
          <button className="soft" disabled={!!room || !cost || me.balance<cost}
            onClick={()=>{showFactory(false);act('tune',{uid:car.uid,part:key});}}>
            {room?'Идёт заезд':!cost?'Максимум':<><Wrench/> Улучшить · {money(cost)}</>}
          </button>
        </article>;
      })}
    </div>
  </>;
}

function Locked({go}) {
  return <section className="panel empty"><LockKeyhole/><h2>Нужна своя машина</h2>
    <p>Купите машину или выберите её в инвентаре.</p>
    <div className="controls"><button className="primary" onClick={()=>go('Автосалон')}>Автосалон</button>
      <button onClick={()=>go('Гараж')}>В гараж</button></div>
  </section>;
}

function Result({data}) {
  return <section className="panel pad race-result">
    <small className="label">Последний заезд · {data.car}</small>
    <h2>{data.title} {data.stake ? '· '+(data.payout>data.stake?'+':'')+money(data.payout-data.stake) : '· тренировка'}</h2>
    <div className="stats">
      <span><b>{timeOf(data.own)}</b>Вы</span>
      <span><b>{timeOf(data.rival)}</b>{data.opponent}</span>
      <span><b>{data.reaction == null ? '—' : data.reaction+' мс'}</b>Реакция</span>
    </div>
    <div className="splits">{data.own.shifts.map((s,i)=><span key={i}>
      {i+1} → {i+2} · {s.loss ? s.label+' +'+s.loss+' мс' : 'Идеально'}
    </span>)}</div>
  </section>;
}

function useClock(fast) {
  const [now,set] = useState(Date.now);
  useEffect(()=>{
    const timer=setInterval(()=>set(Date.now()),fast?25:250);
    return ()=>clearInterval(timer);
  },[fast]);
  return now;
}

function Lobby({room,player,act,keyName}) {
  const now = useClock(false);
  const mine = room.drivers.find(d=>d.player===player);
  const other = room.drivers.find(d=>d.player!==player);
  return <section className="panel pad lobby">
    <small className="label">Дуэль #{room.id} · осталось {Math.max(0,Math.ceil((room.expires-now)/1000))} с</small>
    <h2>{other ? 'Банк '+money(2*room.stake) : 'Ищем соперника'}</h2>
    {other && <RaceTrack room={room} player={player}/>}
    {room.drivers.map(d=><div className="entrant" key={d.player}>
      <strong>{d.name}</strong><span>{d.car} · {seconds(d.time)} · {d.window} мс</span>
      <b>{d.ready ? 'Готов' : 'Ожидает'}</b>
    </div>)}
    <p>{other?'Когда оба подтвердят готовность, начнётся обратный отсчёт.':'Взнос '+money(room.stake)+' зарезервирован. '+(keyName?'Примите вызов на соседнем экране.':'Откройте второе окно с другим профилем и примите вызов во вкладке «Драг».')}</p>
    <div className="controls">
      {other && <button className="primary" disabled={mine.ready} onClick={()=>act('confirm',{room:room.id})}>{mine.ready ? 'Ждём соперника' : 'Я готов'}</button>}
      <button onClick={()=>act('withdraw',{room:room.id})}>Отменить и вернуть взнос</button>
    </div>
  </section>;
}

function Drive({room,player,act,keyName}) {
  const elapsed = useClock(true) - room.green;
  const d = room.drivers.find(r=>r.player===player);
  const s = telemetry(d,elapsed);
  const stopped = timeOf(s);
  const canShift = s.gear && s.gear<gears && !stopped;
  const remaining = s.end-elapsed;
  const sweet = canShift && remaining>=0 && remaining<=d.window;
  const launch = !s.gear && elapsed>=0;
  const blocked = !!stopped || s.gear===gears || (!!s.gear && elapsed<s.start+250);
  const press = ()=>{ if (!blocked) act('drive',{room:room.id,step:d.inputs.length}); };
  useEffect(()=>{
    const key=e=>{
      if (e.code!==(keyName ? 'Key'+keyName : 'Space') || e.target.matches('input,select,textarea')) return;
      e.preventDefault();
      if (!e.repeat) press();
    };
    window.addEventListener('keydown',key);
    return ()=>window.removeEventListener('keydown',key);
  });
  const last = s.shifts.at(-1);
  const prompt = stopped ? 'Ждём соперника' : !s.gear ? launch ? 'Газ!' : 'Ждите зелёного' :
    !canShift ? 'До финиша' : sweet ? 'Переключай!' : remaining<0 ? 'Отсечка!' : 'Разгон';
  return <section className="panel driving">
    <RaceTrack room={room} player={player}/>
    <div className="dash">
      <div className="race-signals"><small className="label">{room.stake?'Банк '+money(room.stake*2):'Тренировка'} · 402 м</small>
      <div className={'lights '+(elapsed<0?'red':'green')}><i/><i/><i/></div>
      <span>{Math.max(0,Math.min(elapsed,s.finish ?? Infinity)/1000).toFixed(2)} с</span></div>
      <div className="gauge-readout">
        <div><small>Передача</small><strong>{s.gear||'N'} <em>/ {gears}</em></strong></div>
        <h2 className={sweet || launch ? 'sweet':''}>{prompt}</h2>
        <div><small>об/мин</small><strong>{Math.round(1000+s.rpm*6500)}</strong></div>
      </div>
      <div className="tach">
        <div style={{width:s.rpm*100+'%'}}/>
        {!!canShift && <i style={{width:d.window/(s.end-s.start)*100+'%'}}/>}
      </div>
      <p>{stopped || (launch ? 'На старт осталось '+((launchLimit-elapsed)/1000).toFixed(1)+' с' :
        canShift && remaining<0 ? 'До схода '+((limiterLimit+remaining)/1000).toFixed(1)+' с' :
        last ? last.label+(last.loss?' · +'+last.loss+' мс':'') : s.gear ? 'Реакция '+d.inputs[0]+' мс' : 'Ранний старт означает сход')}</p>
      <button className={sweet || launch ? 'shift-now' : 'primary'} disabled={blocked} onClick={press}>
        {s.gear?<ArrowUp/>:<Zap/>}{!s.gear?'Газ':canShift?'На '+(s.gear+1)+'-ю':'Финиш'} <kbd>{keyName || 'Пробел'}</kbd>
      </button>
    </div>
  </section>;
}

export function Drag(ctx) {
  const {car,plate,me,act,go,room,challenges,keyName} = ctx;
  const [stake,setStake] = useState('100');
  const [recording,saveRace] = useState(null);
  const [replay,startReplay] = useState(null);
  useEffect(()=>{
    if (room?.green) {
      saveRace(room);
      startReplay(null);
    }
  },[room]);
  useEffect(()=>{
    if (!replay) return;
    const timer=setTimeout(()=>startReplay(null),replay.duration+700);
    return ()=>clearTimeout(timer);
  },[replay]);
  if (room) return room.green ? <Drive {...ctx}/> : <Lobby {...ctx}/>;
  if (!car) return <Locked go={go}/>;
  const finished = recording && me.lastRace;
  const preview = {drivers:[{player:ctx.player,car:car.name,model:car.id,uid:car.uid,mods:car.mods,style:car.style},{player:null,car:car.name,name:'Бот'}]};
  const watch = ()=>{
    const duration = Math.max(...[finished.own,finished.rival].map(s=>s.finish || (s.end ? s.end+limiterLimit : s.fault==='Пропуск старта' ? launchLimit : 0)));
    startReplay({...recording,green:Date.now()+1000,duration:duration+1000});
  };
  const valid = Number.isInteger(+stake) && +stake>=10 && +stake<=Math.min(me.balance,10000);
  const {time,window} = specs(car);
  return <>
    <section className="panel staging">
      <RaceTrack room={replay || recording || preview} player={ctx.player} result={replay ? null : finished}/>
      <div className="pad">
        <div className="controls">
          <button className="primary" onClick={()=>act('practice')}><Flag/> Тренировка</button>
          <button onClick={()=>go('Тюнинг')}><Wrench/> Тюнинг</button>
          {finished && <button className="soft" onClick={()=>replay ? startReplay(null) : watch()}>
            {replay ? 'Завершить повтор' : 'Повтор заезда'}
          </button>}
          <small className="label">402 м · {seconds(time)} · зона {window} мс</small>
          {plate && <Plate value={plate.plate} item={plate}/>}
        </div>
        <p>На зелёный жми газ. Переключайся в зелёной зоне кнопкой или клавишей {keyName || 'пробел'}. На пятой машина финиширует сама.</p>
        <small>Победы {me.wins} / {me.races} · Рекорд {me.best ? seconds(me.best) : '—'}</small>
      </div>
    </section>
    {me.lastRace && <Result data={me.lastRace}/>}
    <section className="panel pad lobby">
      <div className="shop-tools"><h3>Дуэль со зрителем</h3>
        {!keyName && <a className="duo-link" href="?duo">Вдвоём на одной клавиатуре ↗</a>}</div>
      <p>Взнос с каждого от 10 до 10 000 R$. Победитель забирает весь банк. При ничьей или двух сходах взносы возвращаются.</p>
      <form onSubmit={e=>{e.preventDefault(); if(valid)act('challenge',{stake:+stake});}}>
        <input aria-label="Взнос" type="number" min="10" max="10000" value={stake} onChange={e=>setStake(e.target.value)}/>
        <button className="primary" disabled={!valid}>Создать вызов</button>
      </form>
      {+stake>me.balance && <p>Недостаточно монет</p>}
      <div className="heading"><h3>Открытые вызовы</h3><span>{challenges.length}</span></div>
      {!challenges.length && <p>Пока нет открытых вызовов. Создайте первый или потренируйтесь с ботом.</p>}
      {challenges.map(r=><div key={r.id} className="entrant">
        <b>{r.host.name}</b><span>{r.host.car} · {seconds(r.host.time)} · {r.host.window} мс</span>
        <button disabled={me.balance<r.stake} onClick={()=>act('join',{room:r.id,stake:r.stake})}>Принять · {money(r.stake)}</button>
      </div>)}
    </section>
  </>;
}
