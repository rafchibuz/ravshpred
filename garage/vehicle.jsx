import React from 'react';
const images = import.meta.glob('./*.webp', { eager:true, import:'default' });
const art = id => images['./' + id + '.webp'];
const money = n => n.toLocaleString('ru-RU') + ' R$';
const seconds = ms => (ms/1000).toFixed(3) + ' с';
function Plate({value}) {
  return <span className="number"><strong>{value[0]} <b>{value.slice(1,4)}</b> {value.slice(4,6)}</strong>
    <span>{value.slice(6)}<small>RUS <i/></small></span></span>;
}
export { money, seconds, art, Plate };
