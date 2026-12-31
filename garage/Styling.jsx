import React, { useState } from 'react';
import { Check, CircleOff, Pipette, RotateCcw, Flag, Columns2 } from 'lucide-react';
import { CarPreview } from './CarPreview.jsx';
import { styles, quote, appearance } from './style.js';
import { money } from './vehicle.jsx';
import './styling.css';

const paints = [
  ['Арктика','#f3f5ff'],['Графит','#484f63'],['Обсидиан','#171921'],['Рубин','#ed2042'],
  ['Мандарин','#ff711d'],['Лимон','#ffcf20'],['Лайм','#aeec17'],['Мята','#00c695'],
  ['Лагуна','#06cee7'],['Кобальт','#275bff'],['Ультрафиолет','#984aff'],['Фуксия','#ff3791'],
];
const lights = [
  ['Белый','#eeeeff'],['Красный','#ff1d3f'],['Янтарный','#ffac38'],['Лайм','#a1ff01'],
  ['Зелёный','#06ff82'],['Бирюзовый','#43f4ed'],['Синий','#266aff'],['Фиолетовый','#b17aff'],['Розовый','#ff309b'],
];

function Swatches({field,value,select}) {
  const neon=field==='neon';
  const list=neon?lights:paints;
  const custom=value && !list.some(([,hex])=>hex===value);
  return <div className="swatches">
    <button className="original" aria-pressed={value===undefined} onClick={()=>select(undefined)}>{neon?'Авто':'Завод'}</button>
    {neon && <button aria-pressed={value===0} title="Выключить подсветку" aria-label="Выключить подсветку" onClick={()=>select(0)}><CircleOff/></button>}
    {list.map(([name,hex])=><button key={hex} style={{'--swatch':hex}} className="swatch" aria-pressed={value===hex}
      title={name} aria-label={name} onClick={()=>select(hex)}>{value===hex && <Check/>}</button>)}
    <label className="swatch mixed" title="Свой цвет" style={custom?{background:value}:undefined}>
      <Pipette/><input type="color" aria-label={neon?'Свой цвет подсветки':'Свой цвет кузова'} value={value || '#984aff'} onChange={e=>select(e.target.value)}/>
    </label>
  </div>;
}

export function Styling({car,draft,setDraft,room,me,act,go}) {
  const [before,compare]=useState(false);
  const {price,changed,unlock} = quote(car,draft);
  const preview = {...car,style:draft};
  function field(key) {
    const {name,choices,price:cost} = styles[key];
    const value = draft[key];
    const owned = car.unlocked?.includes(key);
    function select(v) {
      const next = {...draft};
      if(v===undefined || (v===0 && key!=='rims' && key!=='neon')) delete next[key];
      else next[key]=v;
      setDraft(next);
      compare(false);
    }
    return <section className="custom-field" role="group" aria-label={name}>
      <div><h3>{name}</h3>
        <span className={owned?'opened':unlock.includes(key)?'payable':''}>
          {owned?'Открыто':(unlock.includes(key)?'+ ':'')+money(cost)}
        </span>
      </div>
      {choices ? <div className="choices">
        {key==='rims' && <button aria-pressed={value===undefined} onClick={()=>select(undefined)}>Авто</button>}
        {choices.map((title,i)=><button key={title} aria-pressed={(key==='rims'?value:value??0)===i} onClick={()=>select(i)}>
          {key==='rims' && i>0 && <i className={'rim-dot rim-'+i}/>}{title}
        </button>)}
      </div> : <Swatches field={key} value={value} select={select}/>}
    </section>;
  }
  return <div className="styling">
    <section className="panel paint-shop">
      <div className="studio" style={{'--light':appearance(before?car:preview).neon || '#a773fa'}}>
        <div className="studio-top">
          <div><small className="label">{before || !changed?'Установлено':'Примерка'} · #{car.uid}</small><h2>{car.name}</h2></div>
          <button disabled={!changed} aria-pressed={before} onClick={()=>compare(!before)}><Columns2/>{before?'После':'До'}</button>
        </div>
        <CarPreview car={before?car:preview}/>
      </div>
      <div className="finishes">{field('paint')}{field('neon')}</div>
    </section>
    <section className="panel fittings">
      {field('rims')}{field('tint')}{field('spoiler')}{field('kit')}
      <p>Категория покупается один раз для этой машины. Дальше смена бесплатна. «Авто» подбирает диски и свет по уровню тюнинга.</p>
      <div className="install">
        <button title="Отменить примерку" aria-label="Отменить примерку" disabled={!changed} onClick={()=>{compare(false);setDraft(car.style || {});}}><RotateCcw/></button>
        {changed ? <button className="primary" disabled={!!room || me.balance<price}
          onClick={()=>{compare(false);act('customize',{uid:car.uid,style:draft,price});}}>
          {room?'Идёт заезд':me.balance<price?'Не хватает '+money(price-me.balance):price?'Установить · '+money(price):'Установить бесплатно'}
        </button> : <button className="primary" onClick={()=>go('Драг')}><Flag/> На драг</button>}
      </div>
      {Object.keys(draft).length>0 && <button className="clear-style" onClick={()=>{compare(false);setDraft({});}}>Сбросить к базовому тюнингу</button>}
    </section>
  </div>;
}
