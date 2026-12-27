import React, { useEffect, useRef, useState } from 'react';
import { createRoot } from 'react-dom/client';
import { Warehouse, Flag, PackageOpen, Store, Trophy, Wallet, Dice5, Radio, Crown, ArrowRight,
  ChevronLeft, ChevronRight, Coins, History, LockKeyhole, Check, Gauge, CarFront, Diamond, Bomb, CircleUserRound, X } from 'lucide-react';
import { cars, specials, plateCost, crateCost, rarity, groups, reds, wheel, minePayout } from './catalog.js';
import './garage.css';

const images = import.meta.glob('./*.webp', { eager:true, import:'default' });
const art = id => images['./' + id + '.webp'];
const money = n => n.toLocaleString('ru-RU') + ' R$';
const seconds = ms => (ms/1000).toFixed(3) + ' с';
const tabs = [
  ['Гараж',Warehouse], ['Драг',Flag], ['Контейнеры',PackageOpen], ['МРЭО',CarFront],
  ['Рынок',Store], ['Игры',Dice5], ['Топ-100',Trophy], ['История',History],
];
function Plate({value}) {
  return <span className="number"><strong>{value[0]} <b>{value.slice(1,4)}</b> {value.slice(4,6)}</strong>
    <span>{value.slice(6)}<small>RUS <i/></small></span></span>;
}

function Hero({items, go}) {
  const [index, set] = useState(0);
  const model = specials[index];
  const taken = items.some(i => i.id === model.id);
  return <section className="hero" style={{'--art':'url(' + art(model.plate ? 'm5' : model.id) + ')'}}>
    <div className="hero-copy">
      <small className="label"><Crown size={16}/> Серия стримера · {model.edition}</small>
      {model.plate ? <Plate value={model.plate}/> : <h1>{model.name}</h1>}
      <p>{model.color || 'Личный номер'} <span>•</span> 1 экземпляр</p>
      <button className="primary" onClick={()=>go(taken ? 'Рынок' : 'Контейнеры')}>{taken ? 'Уже выдано · на рынок' : 'К контейнеру'} <ArrowRight/></button>
    </div>
    <div className="slides"><b>0{index+1} <span>/ 0{specials.length}</span></b>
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
  const starter = cars[0];
  const model = cars.find(c => c.id === car?.id) || starter;
  const enough = me.balance >= starter.price;
  const owned = inventory.some(i=>!i.plate);
  return <>
    <Hero {...ctx}/>
    <div className="heading"><h2>Мой гараж</h2><span>{inventory.length} предм.</span></div>
    <div className="duo">
      <section className="panel starter">
        <div className="car-image" style={{backgroundImage:'url('+art(model.id)+')'}}/>
        <div className="info">
          <small className="label"><Gauge size={16}/>{car ? 'На старте' : 'Автосалон'}</small>
          <h2>{model.name}</h2>
          {car ? <>
            {plate ? <Plate value={plate.plate}/> : <p>402 м за {model.time} с + реакция</p>}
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
    <div className="heading"><h2>Инвентарь</h2><button onClick={()=>go('Рынок')}>На рынок <ArrowRight/></button></div>
    <div className="cards">{inventory.map(i=><Item {...ctx} item={i} key={i.uid}/>)}</div>
    {!inventory.length && <div className="panel empty">Здесь появятся купленные машины и полученные номера.</div>}
  </>;
}

function Picture({item}) {
  return item.plate ? <div className="plate-art"><Plate value={item.plate}/></div> : <img alt={item.name} src={art(item.id)}/>;
}
function Item({item, me, player, names, act, market}) {
  const [price,set] = useState('500');
  const owner = item.owner === player;
  const active = me.car === item.uid || me.plate === item.uid;
  const data = { uid: item.uid };
  return <article className="panel item">
    <Picture item={item}/>
    <div className="pad">
      <small className="label">{item.edition ? '★ Стример · ' + item.edition : item.plate ? rarity(item.plate) : 'Серийный'} · #{item.uid}</small>
      <h3>{item.plate || item.name}</h3>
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

function Drops({items,me,act,tab,result,go}) {
  const crate = tab === 'Контейнеры';
  const cost = crate ? crateCost : plateCost;
  const available = specials.filter(s=>!items.some(i=>i.id === s.id));
  const award = result?.award;
  return <>
    <section className="panel opening">
      <div key={award?.uid} className={award ? 'reveal' : ''}>
        {award ? <Picture item={award}/> : crate ? <img alt="" src={art('box')}/> : <div className="plate-art"><Plate value="А777АА77"/></div>}
      </div>
      <div className="pad">
        <small className="label">{award ? 'В инвентаре' : crate ? 'Коллекция · RavshanN' : 'Случайный номер'}</small>
        <h2>{award ? result.text : crate ? 'Контейнер стримера' : 'Выдача номеров'}</h2>
        <p>{crate ? (available.length ? '1% на один из оставшихся предметов стримера с равными шансами. 20% на генерацию номера с зеркальными цифрами, 79% на обычную генерацию.' : 'Серия стримера собрана. 20% на генерацию зеркальных цифр, 80% на обычную генерацию.') :
          'Каждый номер с регионом существует в одном экземпляре. Могут выпасть зеркалки, тройные цифры и красивые серии. Личные номера выдаются только в контейнерах.'}</p>
        <button className="primary" disabled={me.balance<cost} onClick={()=>act(crate?'crate':'roll')}>{crate?'Открыть':'Получить номер'} · {money(cost)}</button>
        {me.balance < cost && <p>Не хватает {money(cost-me.balance)}</p>}
        {award && <button onClick={()=>go('Гараж')}>В гараж <ArrowRight/></button>}
      </div>
    </section>
    {crate && <><div className="heading"><h2>Серия стримера</h2><span>Осталось {available.length} из {specials.length}</span></div>
      <div className="cards">{specials.map(item=><article key={item.id} className="panel item"><Picture item={item}/><div className="pad">
        <small className="label">{available.includes(item) ? 'Доступно · 1 из 1' : 'Выдано'}</small><h3>{item.plate || item.name}</h3>
      </div></article>)}</div></>}
  </>;
}
function Race({result,finished}) {
  const {elapsed,rival,reaction,text} = result;
  return <div className="finish">
    <b role="status">{finished ? text : 'Заезд…'} · реакция {reaction} мс</b>
    {[elapsed,rival].map((time,index)=><div key={index}>
      {index?'Соперник':'Вы'} {finished && ' · '+seconds(time)}
      <div className="lane">
        <svg style={{animationDuration:time/4+'ms'}} viewBox="0 0 84 32" width="70" aria-hidden="true">
          <path fill={index?'#ff646d':'#ab8aff'} d="M2 23V10L13 9 23 3H47L61 12 78 15 83 21V25H2Z"/>
          <path fill="#13152a" d="M17 11L25 5H33V12ZM36 5H46L56 12H36Z"/>
          <path fill="#ffe" d="M72 16L79 17 81 20H75Z"/>
          {[18,65].map(x=><circle key={x} cx={x} cy="24" r="6" fill="#12131f" stroke="#cbcbd3" strokeWidth="2"/>)}
        </svg>
      </div>
    </div>)}
  </div>;
}
function Drag({car,plate,me,act,go,result}) {
  const [now,set] = useState(Date.now);
  const green = me.race?.green;
  const [lastFinish,finish] = useState(null);
  const racing = result?.elapsed && result !== lastFinish;
  useEffect(()=>{
    if (!result?.elapsed) return;
    const duration = Math.max(result.elapsed,result.rival)/4;
    const timer=setTimeout(()=>finish(result),matchMedia('(prefers-reduced-motion: reduce)').matches ? 0 : duration);
    return ()=>clearTimeout(timer);
  },[result]);
  useEffect(()=>{
    if (!green) return;
    set(Date.now());
    const timer=setInterval(()=>{set(Date.now()); if(Date.now()>green+5000) clearInterval(timer);},20);
    return ()=>clearInterval(timer);
  },[green]);
  if (!car) return <section className="panel empty"><LockKeyhole/><h2>Нужна своя машина</h2><p>Заработайте монеты на эфирах, купите машину или выберите её в инвентаре.</p><button onClick={()=>go('Гараж')}>В гараж</button></section>;
  const live = green && now <= green+5000;
  const ready = live && now >= green;
  return <section className="panel drag">
    <img alt={car.name} src={art(car.id)}/>
    <div className="pad">
      <small className="label">402 метра · соперник того же класса</small>
      <h2>{car.name}</h2>{plate && <Plate value={plate.plate}/>}
      <p>Нажмите «Газ» сразу после зелёного сигнала. Время реакции прибавляется ко времени машины.</p>
      <div className={'lights '+(ready?'green':live?'red':'')}><i/><i/><i/></div>
      <button className="primary" disabled={!!racing} onClick={()=>act(live?'launch':'ready')}>{live ? (ready ? 'Газ!' : 'Газ · ждите зелёного') : 'Встать на старт'}</button>
      {green && !live && <p>Окно старта закрыто</p>}
      {result && !result.elapsed && <p role="status">{result.text}</p>}
      {!racing && <p>Победы {me.wins} / {me.races} · Рекорд {me.best ? seconds(me.best) : '—'}</p>}
    </div>
    {result?.elapsed && <Race result={result} finished={!racing}/>}
  </section>;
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
function Games({me,act,result,clear,revision}) {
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
      <button className={game===key?'primary':''} key={key} onClick={()=>{clear();set(key);}}>{title}</button>)}</div>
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

function App() {
  const [state,set] = useState(null);
  const [tab,setTab] = useState('Гараж');
  const [error,fail] = useState('');
  const [busy,lock] = useState(false);
  const pending = useRef(false);
  const clear = ()=>{fail('');set(s=>({...s,result:null}));};
  function go(next) { clear(); setTab(next); window.scrollTo(0,0); }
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
      } else set(data);
    } catch { fail('Нет связи с локальным сервером. Обновите страницу.'); }
    finally { lock(false); pending.current=false; }
  }
  useEffect(()=>{load();},[]);
  const note = error || (!['Драг','Игры','Контейнеры','МРЭО'].includes(tab) && state?.result?.text);
  useEffect(()=>{
    if(!note || error) return;
    const timer = setTimeout(()=>document.getElementById('notice')?.classList.add('hide'),3200);
    return ()=>clearTimeout(timer);
  },[state,error]);
  if (!state) return <main>{error || 'Загрузка гаража…'}</main>;
  const {me,player,items,ranking,rank,names} = state;
  const inventory = items.filter(i=>i.owner===player).reverse();
  const car = inventory.find(i=>i.uid===me.car);
  const plate = inventory.find(i=>i.uid===me.plate);
  const act = (type,args={})=>load(player,{type,...args});
  const ctx = {...state,car,plate,inventory,go,tab,act,clear};
  const offers = items.filter(i=>i.price);
  return <>
    <header><div className="bar">
      <a href="/" className="brand" title="На главную"><Flag/> RAVSHANN</a>
      <span className="badge">Локальный тест</span>
      <button className="balance" onClick={()=>go('История')}><Coins/>{money(me.balance)}</button>
      <label className="account"><CircleUserRound/><select disabled={busy} aria-label="Профиль" value={player} onChange={e=>load(+e.target.value)}>
        {names.map((name,i)=><option key={i} value={i}>{name}</option>)}</select></label>
    </div></header>
    <main>
      <nav>{tabs.map(([title,Icon])=><button key={title} aria-current={tab===title?'page':undefined} onClick={()=>go(title)}><Icon/>{title}</button>)}</nav>
      <div key={player+'-'+tab} inert={busy && tab!=='Драг'} className="content">
        {tab!=='Гараж' && <div className="heading"><h2>{tab}</h2><span>#{rank} по балансу</span></div>}
        {tab==='Гараж' && <Garage {...ctx}/>}
        {tab==='Драг' && <Drag {...ctx}/>}
        {['МРЭО','Контейнеры'].includes(tab) && <Drops {...ctx}/>}
        {tab==='Рынок' && <>
          <p>Продажа доступна в инвентаре. Для проверки сделки выберите другой профиль вверху страницы.</p>
          <div className="cards">{offers.map(i=><Item {...ctx} key={i.uid} market item={i}/>)}</div>
          {!offers.length && <div className="panel empty">Открытых лотов нет</div>}
        </>}
        {tab==='Игры' && <Games {...ctx}/>}
        {tab==='Топ-100' && <section className="panel rows">{ranking.map((p,i)=><div className={p.id===player?'mine':''} key={p.id}><span>#{i+1}</span><b>{p.name}</b><strong>{money(p.balance)}</strong></div>)}</section>}
        {tab==='История' && <section className="panel rows">{me.log.map((l,i)=><div key={i}><span>{new Date(l.time).toLocaleString('ru-RU')}</span><b>{l.text}</b>
          <strong className={l.amount<0?'negative':''}>{l.amount>0?'+':''}{money(l.amount)}<small>Остаток {money(l.balance)}</small></strong></div>)}</section>}
      </div>
      <footer><Wallet/> Только виртуальные монеты · Без покупки и вывода · Локальные данные</footer>
    </main>
    {note && <aside id="notice" role="status" key={state.revision+'-'+note}>{note}<button aria-label="Закрыть" onClick={clear}><X/></button></aside>}
  </>;
}
createRoot(document.getElementById('garage')).render(<App/>);
