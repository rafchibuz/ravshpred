import React, { useEffect, useState } from 'react';
import { ArrowRight, Crown, RotateCw, TicketCheck } from 'lucide-react';
import { plateCost } from './catalog.js';
import { Plate, money } from './vehicle.jsx';
import { availability, conditionOf, conditions, letters, regions, tierOf, tiers } from './plates.js';
import './slot.css';

export function PlateInfo({item}) {
  const grade = tierOf(item.plate);
  const condition = conditionOf(item);
  return <div className="plate-info" style={{'--grade':grade.color}}>
    <b>{grade.title}</b><span>{condition.title}</span><small>Износ {(condition.wear/100).toFixed(2)}%</small>
  </div>;
}

function Reels({value,spin}) {
  const symbols = [...value.slice(0,6),value.slice(6)];
  return <div className="reels" aria-hidden="true">
    {symbols.map((symbol,i)=>{
      const set = i===6 ? regions : i>0 && i<4 ? '0123456789' : letters;
      const count = 15 + i*3;
      const offset = Math.max(0,set.indexOf(symbol));
      const cells = Array.from({length:count+2},(_,j)=>set[(offset+j-count+set.length*6)%set.length]);
      cells[count] = symbol;
      return <div key={i} className={'reel'+(i===6?' region':'')}>
        <div className={spin?'rolling':''} style={{'--stop':(-count*100)+'%', '--time':(1+i*.24)+'s'}}>
          {cells.map((ch,k)=><strong key={k}>{ch}</strong>)}
        </div>
      </div>;
    })}
  </div>;
}

export function PlateSlot({me,items,inventory,act,go,result,room}) {
  const recent = inventory.filter(i=>i.plate);
  const award = result?.award?.plate ? result.award : null;
  const [done,setDone] = useState(null);
  const spinning = !!award && done!==award.uid;
  const [last,remember] = useState(null);
  useEffect(()=>{
    if (!award) return;
    const duration = matchMedia('(prefers-reduced-motion: reduce)').matches ? 0 : 2510;
    const timer=setTimeout(()=>{remember(award.uid);setDone(award.uid);},duration);
    return ()=>clearTimeout(timer);
  },[award]);
  const selected = award || recent.find(item=>item.uid===last) || recent[0];
  const {weights,remaining}=availability(items);
  const disabled = spinning || me.balance<plateCost;
  const spin = ()=>{ if (!disabled) act('roll'); };
  const accent = selected && !spinning ? tierOf(selected.plate).color : '#b783ff';
  return <>
    <div className="slot-layout">
      <section className="panel slot-main" style={{'--accent':accent}}>
        <div className="slot-title">
          <small className="label"><TicketCheck size={17}/> Серия 01 · Госномера</small>
          <h2>Однорукий бандит</h2>
          <p>Один прокрут — один уникальный номер в гараже.</p>
        </div>
        <div className={'slot-machine'+(spinning?' active':'')}>
          <div className="rail"/>
          <Reels key={selected?.uid || 'demo'} value={selected?.plate || 'А777АА77'} spin={spinning}/>
          <div className="rail"/>
          <button type="button" className="lever" disabled={disabled} onClick={spin}
            aria-label={'Потянуть рычаг за '+money(plateCost)}><i/></button>
        </div>
        <div className="slot-controls">
          <button disabled={disabled} className="primary" onClick={spin}><RotateCw/>{spinning?'Вращение…':'Крутить · '+money(plateCost)}</button>
          {me.balance<plateCost && !spinning && <span>Не хватает {money(plateCost-me.balance)}</span>}
        </div>
        <div className="slot-prize" role="status">
          {spinning ? <span>Барабаны останавливаются…</span> : selected ? <>
            <div className="slot-won" key={selected.uid}>
              <small>{selected.uid===last?'Получен номер':'Из вашей коллекции'} · #{selected.uid}</small>
              <Plate value={selected.plate} item={selected}/>
              <PlateInfo item={selected}/>
            </div>
            <div className="controls">
              {!selected.price && <button className="soft" disabled={!!room || me.plate===selected.uid} onClick={()=>act('equip',{uid:selected.uid})}>
                {me.plate===selected.uid?'Установлен':'Установить'}
              </button>}
              <button onClick={()=>go('Гараж')}>В гараж <ArrowRight/></button>
            </div>
          </> : <span>Потяните красный рычаг или нажмите «Крутить»</span>}
        </div>
      </section>
      <section className="panel pad odds">
        <h3><Crown/> Редкость номеров</h3>
        <p>Шанс на следующем прокруте</p>
        {tiers.map((t,i)=><div className="odds-row" key={t.title} style={{'--grade':t.color}}>
          <div><b>{t.title}</b><small>{i===6?(remaining.length?'Доступно · '+remaining.length:'Все выданы'):t.sample}</small></div>
          <strong>{(weights[i]/100).toLocaleString('ru-RU')}%</strong>
        </div>)}
        <p>Стримерские номера существуют в одном экземпляре. Общий запас для автомата и контейнеров.</p>
        <details><summary>Как определяется состояние</summary>
          <p>Износ выпадает отдельно от редкости и остаётся при продаже.</p>
          {conditions.map((c,i)=><div key={c.title}>{c.title} · {(c.limit-(conditions[i-1]?.limit || 0))/100}%</div>)}
        </details>
      </section>
    </div>
    {!spinning && recent.length>0 && <>
      <div className="heading"><h2>Мои номера</h2><button onClick={()=>go('Гараж')}>Все {recent.length}<ArrowRight/></button></div>
      <div className="cards">{recent.slice(0,3).map(i=><article key={i.uid} className="panel pad owned-plate" style={{'--accent':tierOf(i.plate).color}}>
        <Plate value={i.plate} item={i}/><PlateInfo item={i}/>
      </article>)}</div>
    </>}
  </>;
}
