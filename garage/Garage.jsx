import React, { useEffect, useRef, useState } from 'react';
import { createRoot } from 'react-dom/client';
import { Warehouse, Flag, PackageOpen, Store, Trophy, Wallet, Dice5, Radio, Crown, ArrowRight,
  ChevronLeft, ChevronRight, Coins, History, LockKeyhole, Check, Wrench, ShoppingBag, Gauge, CarFront, Diamond, Bomb, CircleUserRound, X } from 'lucide-react';
import { PlateSlot, PlateInfo } from './PlateSlot.jsx';
import { conditionOf, tierOf, tiers } from './plates.js';
import { CarPreview } from './CarPreview.jsx';
import { cars, specials, crateCost, groups, reds, wheel, minePayout } from './catalog.js';
import './garage.css';

import { money, seconds, art, Plate } from './vehicle.jsx';
import { specs } from './drive.js';
import { Drag, Showroom, Tune, Goal } from './Racing.jsx';

const tabs = [
  ['Гараж',Warehouse], ['Автосалон',ShoppingBag], ['Драг',Flag], ['Тюнинг',Wrench], ['Контейнеры',PackageOpen], ['МРЭО',CarFront],
  ['Рынок',Store], ['Игры',Dice5], ['Топ-100',Trophy], ['История',History],
];
function Hero({items, go}) {
  const [index, set] = useState(0);
  const model = specials[index];
  const taken = items.some(i => i.id === model.id || (model.plate && i.plate === model.plate));
  return <section className="hero" style={{'--art':'url(' + art(model.plate ? 'm5' : model.id) + ')'}}>
    <div className="hero-copy">
      <small className="label"><Crown size={16}/> Серия стримера · {model.edition}</small>
      {model.plate ? <Plate value={model.plate}/> : <h1>{model.name}</h1>}
      <p>{model.color || 'Личный номер'} <span>•</span> 1 экземпляр</p>
      <button className="primary" onClick={()=>go(taken ? 'Рынок' : 'Контейнеры')}>{taken ? 'Уже выдано · на рынок' : 'К контейнеру'} <ArrowRight/></button>
    </div>
    <div className="slides"><b>{String(index+1).padStart(2,'0')} <span>/ {String(specials.length).padStart(2,'0')}</span></b>
      <button aria-label="Предыдущий" onClick={()=>set((index+specials.length-1)%specials.length)}><ChevronLeft/></button>
      <button aria-label="Следующий" onClick={()=>set((index+1)%specials.length)}><ChevronRight/></button>
    </div>
  </section>;
}
function Streams({me, act}) {
  const s = me.stats;
  return <section className="panel streams">
    <h3><Radio/> Активность на стримах</h3>
    <div className="stats">
      <span><b>{s.active_streams}</b>Эфиры</span><span><b>{s.counted_messages}</b>Сообщения</span><span><b>{s.score}</b>Баллы</span>
    </div>
    <p>900 R$ за эфир и по 10 R$ за сообщение, до 10 сообщений на эфир в среднем. За каждый балл рейтинга ещё 10 R$.</p>
    {!me.twitch ? <button className="soft" onClick={()=>act('stream')}>Зачесть тестовый эфир <strong>+1 000 R$</strong></button>
      : <small>Снимок рейтинга Twitch · {money(me.earned)}</small>}
  </section>;
}
function Garage(ctx) {
  const {me, car, plate, inventory, go, act} = ctx;
  const starter = cars.filter(c=>c.price).reduce((a,b)=>a.price<b.price?a:b);
  const model = cars.find(c => c.id === car?.id) || starter;
  const enough = me.balance >= starter.price;
  const owned = inventory.some(i=>!i.plate);
  return <>
    {!ctx.keyName && <Hero {...ctx}/>}
    <div className="heading"><h2>Мой гараж</h2><button onClick={()=>go('Автосалон')}>Автосалон <ArrowRight/></button></div>
    <Goal {...ctx}/>
    <div className="duo">
      <section className="panel starter">
        {car && (specs(car).level || Object.keys(car.style || {}).length) ? <div className="car-image"><CarPreview car={car}/></div> :
          <div className="car-image" style={{backgroundImage:'url('+art(model.id)+')'}}/>}
        <div className="info">
          <small className="label"><Gauge size={16}/>{car ? 'На старте' : 'Автосалон'}</small>
          <h2>{model.name}</h2>
          {car ? <>
            {plate ? <Plate value={plate.plate} item={plate}/> : <p>402 м · {seconds(specs(car).time)}</p>}
            <button className="primary" onClick={()=>go('Драг')}>На драг <Flag/></button>
          </> : <>
            <div className="price"><b>{money(Math.min(me.balance,starter.price))}</b> / {money(starter.price)}</div>
            <progress value={me.balance} max={starter.price}/>
            <button className="primary" disabled={!enough} onClick={()=>act('shop',{model:starter.id})}>
              {enough ? 'Купить за ' + money(starter.price) : <><LockKeyhole/> Ещё {money(starter.price-me.balance)}</>}
            </button>
          </>}
        </div>
      </section>
      <Streams {...ctx}/>
    </div>
    {owned && !car && <p>Для участия в драге выберите машину из инвентаря.</p>}
    <div className="heading"><h2>Инвентарь</h2>{!ctx.keyName && <button onClick={()=>go('Рынок')}>На рынок <ArrowRight/></button>}</div>
    <Collection {...ctx} entries={inventory}/>
    {!inventory.length && <div className="panel empty">Здесь появятся купленные машины и полученные номера.</div>}
  </>;
}

function Collection({entries,market, ...ctx}) {
  const [type,filter] = useState('all');
  const [order,sort] = useState('default');
  if (!entries.length) return null;
  const plates = entries.filter(i=>i.plate);
  const visible = type==='plates' ? plates : type==='cars' ? entries.filter(i=>!i.plate) : entries.slice();
  const grade = item=>tiers.indexOf(tierOf(item.plate));
  if (order==='price') visible.sort((a,b)=>a.price-b.price);
  if (order==='rare') visible.sort((a,b)=>grade(b)-grade(a) || conditionOf(a).wear-conditionOf(b).wear);
  if (order==='wear') visible.sort((a,b)=>conditionOf(a).wear-conditionOf(b).wear);
  return <>
    <div className="shop-tools">
      <div className="toggle">
        {[['all','Все',entries.length],['cars','Машины',entries.length-plates.length],['plates','Номера',plates.length]].map(([key,title,count])=>
          <button key={key} className={type===key?'soft':''} aria-pressed={type===key}
            onClick={()=>{filter(key);sort(key==='plates'?'rare':'default');}}>{title} · {count}</button>)}
      </div>
      {(market || type==='plates') && <select aria-label="Порядок предметов" value={order} onChange={e=>sort(e.target.value)}>
        <option value="default">{market?'Без сортировки':'Сначала новые'}</option>
        {type==='plates' && <><option value="rare">Сначала редкие</option><option value="wear">Меньше износ</option></>}
        {market && <option value="price">Сначала дешевле</option>}
      </select>}
    </div>
    <div className="cards">{visible.map(i=><Item {...ctx} item={i} market={market} key={i.uid}/>)}</div>
    {!visible.length && <div className="panel empty">{type==='plates'?'Номеров пока нет':'Машин пока нет'}</div>}
  </>;
}

function Picture({item}) {
  if(item.plate) return <div className="plate-art" style={{'--accent':tierOf(item.plate).color}}>
    <Plate value={item.plate} item={item.uid ? item : undefined}/>
  </div>;
  return specs(item).level || Object.keys(item.style || {}).length ? <CarPreview car={item}/> : <img alt={item.name} src={art(item.id)}/>;
}
function Item({item, me, player, names, act, market}) {
  const [price,set] = useState('500');
  const owner = item.owner === player;
  const active = me.car === item.uid || me.plate === item.uid;
  const data = { uid: item.uid };
  return <article className="panel item">
    <Picture item={item}/>
    <div className="pad">
      <small className="label">{item.edition ? '★ Стример · ' + item.edition : item.plate ? 'МРЭО' : 'Серийный'} · #{item.uid}</small>
      <h3>{item.plate || item.name}</h3>
      {item.plate && <PlateInfo item={item}/>}
      {!item.plate && <p>402 м · {seconds(specs(item).time)} · Тюнинг {specs(item).level}/9 · Зона {specs(item).window} мс</p>}
      {market && <p>Продавец · {names[item.owner]}</p>}
      {item.price ? owner ?
        <button onClick={()=>act('cancel',data)}>Снять с продажи · {money(item.price)}</button> :
        <button className="primary" disabled={me.balance < item.price} onClick={()=>act('buy',{...data,price:item.price})}>Купить · {money(item.price)}</button> :
        <><button className={active ? 'soft' : ''} onClick={()=>act('equip',data)}>{active ? <><Check/> Выбрано · снять</> : 'Выбрать для драга'}</button>
        {!active && <form onSubmit={e=>{ e.preventDefault(); act('list',{...data,price:Number(price)}); }}>
          <input required aria-label="Цена в монетах" type="number" min="1" max="10000000" value={price} onChange={e=>set(e.target.value)}/>
          <button>Продать за R$</button>
        </form>}</>}
    </div>
  </article>;
}

function Crates({items,me,act,result,go}) {
  const cost = crateCost;
  const available = specials.filter(s=>!items.some(i=>i.id === s.id || (s.plate && i.plate===s.plate)));
  const award = result?.award;
  return <>
    <section className="panel opening">
      <div key={award?.uid} className={award ? 'reveal' : ''}>
        {award ? <Picture item={award}/> : <img alt="" src={art('box')}/>}
      </div>
      <div className="pad">
        <small className="label">{award ? 'В инвентаре' : 'Коллекция · RavshanN'}</small>
        <h2>{award ? result.text : 'Контейнер стримера'}</h2>
        {award?.plate && <PlateInfo item={award}/>}
        <p>{available.length ? '1% на один из оставшихся предметов стримера с равными шансами. 20% на генерацию номера с зеркальными цифрами, 79% на обычную генерацию.' : 'Серия стримера собрана. 20% на генерацию зеркальных цифр, 80% на обычную генерацию.'}</p>
        <button className="primary" disabled={me.balance<cost} onClick={()=>act('crate')}>Открыть · {money(cost)}</button>
        {me.balance < cost && <p>Не хватает {money(cost-me.balance)}</p>}
        {award && <button onClick={()=>go('Гараж')}>В гараж <ArrowRight/></button>}
      </div>
    </section>
    <div className="heading"><h2>Серия стримера</h2><span>Осталось {available.length} из {specials.length}</span></div>
      <div className="cards">{specials.map(item=><article key={item.id} className="panel item"><Picture item={item}/><div className="pad">
        <small className="label">{available.includes(item) ? 'Доступно · 1 из 1' : 'Выдано'}</small><h3>{item.plate || item.name}</h3>
      </div></article>)}</div>
  </>;
}
function Wheel({x}) {
  const colors = ['#4b485f','#9558ff','#2696ba','#ee6491','#f68540','#ffea70'];
  let percent = 0;
  let angle = 0;
  const sectors = wheel.map((s,i)=>{
    const start = percent;
    percent += s.weight;
    if (s.x === x) angle = (start + s.weight/2)*3.6;
    return colors[i]+' '+start+'% '+percent+'%';
  });
  return <>
    <div className="wheel">
      <div className={x===undefined ? '' : 'spin'} style={{background:'conic-gradient('+sectors.join(',')+')', transform:'rotate('+(-angle)+'deg)'}}/>
      <strong>×{x ?? '?'}</strong>
    </div>
    <div className="groups">{wheel.map((s,i)=><span key={s.x}><b style={{borderBottom:'3px solid '+colors[i]}}>×{s.x}</b> {s.weight}%</span>)}</div>
  </>;
}
function Games({me,act,result,clear,revision,go}) {
  const [game,set] = useState(me.mine?'mines':'roulette');
  const [stake,wager] = useState('100');
  const [bet,pick] = useState('red');
  const [count,mines] = useState(3);
  const mine = me.mine;
  const valid = Number.isInteger(+stake) && +stake>=10 && +stake<=Math.min(me.balance,1000);
  const opened = mine?.opened || result?.opened || [];
  const mult = groups.find(g=>g[0]===bet)?.[2] || 36;
  return <section className="panel games">
    <div className="toggle">{[['roulette','Рулетка'],['wheel','Колесо'],['mines','Минёр']].map(([key,title])=>
      <button className={game===key?'primary':''} key={key} onClick={()=>{clear();set(key);}}>{title}</button>)}<button onClick={()=>go('МРЭО')}>Автомат номеров</button></div>
    {game==='roulette' && <>
      <div className="board">{Array.from({ length:37 },(_,n)=>
        <button key={n} onClick={()=>pick(n)} aria-pressed={bet===n} className={n===0?'zero':reds.includes(n)?'red':''}>{n}</button>)}</div>
      <div className="groups">{groups.map(([id,label])=><button key={id} onClick={()=>pick(id)} aria-pressed={bet===id}>{label}</button>)}</div>
      <p>Ставка на {groups.find(g=>g[0]===bet)?.[1] ?? bet} · выплата ×{mult} · шанс {36/mult} из 37</p>
    </>}
    {game==='wheel' && <>
      <Wheel key={revision} x={result?.x}/>
      <p>Случайный множитель · ×1 возвращает ставку, ×0 означает проигрыш.</p>
    </>}
    {game==='mines' && <>
      <div className="mines">{Array.from({length:25},(_,n)=>
        <button key={n} aria-label={'Клетка '+(n+1)} disabled={!mine || opened.includes(n)} onClick={()=>act('reveal',{cell:n})}>
          {opened.includes(n)?<Diamond color="#51edcd"/>:result?.bombs?.includes(n)?<Bomb color="#ff698f"/>:'·'}</button>)}</div>
      {mine ? <><p>Мин {mine.count} · ставка {money(mine.stake)} · следующая безопасная клетка даст {money(minePayout(mine.stake,mine.count,opened.length+1))}</p>
        <button className="primary" disabled={!opened.length} onClick={()=>act('cash')}>Забрать {money(opened.length ? minePayout(mine.stake,mine.count,opened.length) : 0)}</button></> :
        <label>Мин на поле <select value={count} onChange={e=>mines(+e.target.value)}>{Array.from({length:24},(_,n)=><option key={n}>{n+1}</option>)}</select></label>}
    </>}
    {!(game==='mines' && mine) && <form onSubmit={e=>{e.preventDefault(); if(valid)act(game,{stake:+stake,bet,count});}}>
      <label>Ставка <input aria-label="Ставка" type="number" min="10" max="1000" value={stake} onChange={e=>wager(e.target.value)}/></label>
      <button className="primary" disabled={!valid}>{game==='mines' ? 'Начать' : 'Крутить'}</button>
    </form>}
    <p role="status">{result?.text || 'Ставка от 10 до 1 000 R$. Только игровые монеты.'}</p>
  </section>;
}

function App({seat}) {
  const duo = seat !== undefined;
  const sessionKey = duo ? 'garage-seat-'+seat : 'garage-player';
  const notice = useRef(null);
  const surface = useRef(null);
  const keyName = duo ? (seat===0?'A':'L') : null;
  const [state,set] = useState(null);
  const [tab,setTab] = useState(duo?'Драг':'Гараж');
  const [error,fail] = useState('');
  const [busy,lock] = useState(false);
  const pending = useRef(false);
  const [goals,setGoals] = useState(()=>JSON.parse(localStorage.getItem('garage-goals') || '{}'));
  const clear = ()=>{fail('');set(s=>({...s,result:null}));};
  function go(next) { clear(); setTab(next); (surface.current.closest('.seat') || window).scrollTo(0,0); }
  async function load(player=0, action) {
    if(pending.current) return;
    pending.current=true;
    lock(true);
    fail('');
    try {
      const url = '/garage-api?player='+player;
      const response = await fetch(url, action && {method:'POST', headers:{'Content-Type':'application/json'},
        body: JSON.stringify({...action, player, revision:state.revision})});
      const data = await response.json();
      if(data.error) {
        fail(data.error);
        const fresh = await (await fetch(url)).json();
        if (!fresh.error) set(fresh);
      } else {
        set(data);
        sessionStorage.setItem(sessionKey,String(player));
        if (!action && data.room) setTab('Драг');
      }
    } catch { fail('Нет связи с локальным сервером. Обновите страницу.'); }
    finally { lock(false); pending.current=false; }
  }
  useEffect(()=>{load(Number(sessionStorage.getItem(sessionKey) ?? seat ?? 0));},[]);
  const raceId = state?.room?.id;
  const green = state?.room?.green;
  useEffect(()=>{
    if (tab==='Драг' && surface.current) (surface.current.closest('.seat') || window).scrollTo(0,0);
  },[raceId,green,tab]);
  const id = state?.player;
  const revision = state?.revision;
  useEffect(()=>{
    if (id == null || (!duo && tab !== 'Драг' && !raceId)) return;
    let active = true;
    let loading = false;
    async function refresh() {
      if (pending.current || loading) return;
      loading = true;
      try {
        const response = await fetch('/garage-api?player='+id+'&since='+revision);
        if (!response.ok || response.status===204) return;
        const data = await response.json();
        if (active && !pending.current) {
          set(s=>s.player===id && s.revision<data.revision ? data : s);
          if (data.room?.green) setTab('Драг');
        }
      } catch {
        if (active) fail('Нет связи с сервером заезда');
      } finally { loading = false; }
    }
    const timer=setInterval(refresh,state.room ? 160 : 800);
    refresh();
    return ()=>{active=false;clearInterval(timer);};
  },[tab,id,revision]);
  const note = error || (!['Драг','Игры','Контейнеры','МРЭО'].includes(tab) && state?.result?.text);
  useEffect(()=>{
    if(!note || error) return;
    const timer = setTimeout(()=>notice.current?.classList.add('hide'),3200);
    return ()=>clearTimeout(timer);
  },[state,error]);
  if (!state) return <main>{error || 'Загрузка гаража…'}</main>;
  const {me,player,items,ranking,rank,names} = state;
  const inventory = items.filter(i=>i.owner===player).reverse();
  const car = inventory.find(i=>i.uid===me.car);
  const plate = inventory.find(i=>i.uid===me.plate);
  const act = (type,args={})=>load(player,{type,...args});
  const goal = cars.find(c=>c.id===goals[player] && c.price && !inventory.some(i=>i.id===c.id));
  const pickGoal = model=>{
    const updated = {...JSON.parse(localStorage.getItem('garage-goals')||'{}'),[player]:model?.id};
    localStorage.setItem('garage-goals',JSON.stringify(updated));
    setGoals(updated);
  };
  const ctx = {...state,car,plate,inventory,go,tab,act,clear,goal,pickGoal,keyName};
  const offers = items.filter(i=>i.price);
  return <>
    <header><div className="bar">
      <a href="/" className="brand" title="На главную"><Flag/> RAVSHANN</a>
      <span className="badge">{duo?'Игрок '+(seat+1)+' · '+keyName:'Локальный тест'}</span>
      <button className="balance" onClick={()=>go('История')}><Coins/>{money(me.balance)}</button>
      <label className="account"><CircleUserRound/><select disabled={busy} aria-label="Профиль" value={player} onChange={e=>load(+e.target.value)}>
        {names.map((name,i)=><option key={i} value={i}>{name}</option>)}</select></label>
    </div></header>
    <main ref={surface}>
      <nav inert={busy && tab!=='Драг'}>{tabs.filter(([title])=>!duo || ['Гараж','Драг','Тюнинг','Автосалон'].includes(title)).map(([title,Icon])=><button key={title} aria-current={tab===title?'page':undefined} onClick={()=>go(title)}><Icon/>{title}</button>)}</nav>
      {state.room && tab!=='Драг' && <button className="primary" onClick={()=>go('Драг')}>Вернуться в заезд</button>}
      <div key={player+'-'+tab} inert={busy && tab!=='Драг'} className="content">
        {tab!=='Гараж' && <div className="heading"><h2>{tab}</h2><span>#{rank} по балансу</span></div>}
        {tab==='Гараж' && <Garage {...ctx}/>}
        {tab==='Автосалон' && <Showroom {...ctx}/>}
        {tab==='Тюнинг' && <Tune key={car?.uid+JSON.stringify(car?.style || {})} {...ctx}/>}
        {tab==='Драг' && <Drag {...ctx}/>}
        {tab==='МРЭО' && <PlateSlot {...ctx}/>}
        {tab==='Контейнеры' && <Crates {...ctx}/>}
        {tab==='Рынок' && <>
          <p>Продажа доступна в инвентаре. Для проверки сделки выберите другой профиль вверху страницы.</p>
          <Collection {...ctx} entries={offers} market/>
          {!offers.length && <div className="panel empty">Открытых лотов нет</div>}
        </>}
        {tab==='Игры' && <Games {...ctx}/>}
        {tab==='Топ-100' && <section className="panel rows">{ranking.map((p,i)=><div className={p.id===player?'mine':''} key={p.id}><span>#{i+1}</span><b>{p.name}</b><strong>{money(p.balance)}</strong></div>)}</section>}
        {tab==='История' && <section className="panel rows">{me.log.map((l,i)=><div key={i}><span>{new Date(l.time).toLocaleString('ru-RU')}</span><b>{l.text}</b>
          <strong className={l.amount<0?'negative':''}>{l.amount>0?'+':''}{money(l.amount)}<small>Остаток {money(l.balance)}</small></strong></div>)}</section>}
      </div>
      <footer><Wallet/> Только виртуальные монеты · Без покупки и вывода · Локальные данные</footer>
    </main>
    {note && <aside ref={notice} role="status" key={state.revision+'-'+note}>{note}<button aria-label="Закрыть" onClick={clear}><X/></button></aside>}
  </>;
}
const duo = new URLSearchParams(location.search).has('duo');
createRoot(document.getElementById('garage')).render(duo ? <div className="split">
  <div className="pair-title"><b>Драг вдвоём · A и L</b><a href="./">Один экран</a></div>
  {[0,1].map(i=><section className="seat" key={i}><App seat={i}/></section>)}
</div> : <App/>);
