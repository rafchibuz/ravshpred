import React from 'react';
import { conditionOf, tierOf } from './plates.js';
const images = import.meta.glob('./*.webp', { eager:true, import:'default' });
const art = id => images['./' + id + '.webp'];
const money = n => n.toLocaleString('ru-RU') + ' R$';
const seconds = ms => (ms/1000).toFixed(3) + ' с';
function Plate({value,item}) {
  const wear = item ? conditionOf(item).wear : 0;
  return <span className={wear ? 'number used':'number'} style={{'--wear':wear/10000,'--accent':tierOf(value).color}}><strong>{value[0]} <b>{value.slice(1,4)}</b> {value.slice(4,6)}</strong>
    <span>{value.slice(6)}<small>RUS <i/></small></span></span>;
}
export { money, seconds, art, Plate };
