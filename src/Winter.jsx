import React, { useState } from 'react';
import { createPortal } from 'react-dom';
import { Snowflake } from 'lucide-react';
import './winter.css';

export function Winter() {
  const [enabled, setEnabled] = useState(() => {
    const saved = localStorage.getItem('ravshan-snow');
    return saved === null ? !matchMedia('(prefers-reduced-motion: reduce)').matches : saved === '1';
  });
  return <>
    <button className="winter-toggle" aria-label="Снег" aria-pressed={enabled}
      title={enabled ? 'Выключить снег' : 'Включить снег'}
      onClick={() => { localStorage.setItem('ravshan-snow', enabled ? '0' : '1'); setEnabled(!enabled); }}>
      <Snowflake size={18} />
    </button>
    {enabled && createPortal(<div className="snowfall" aria-hidden="true"><i /><i /></div>, document.body)}
  </>;
}

export function WinterScene() {
  return <svg viewBox="0 0 1200 280" className="winter-scene" preserveAspectRatio="xMidYMax slice" aria-hidden="true">
    <defs>
      <g id="fir">
        <path d="M0 0L-21 52 -12 48 -34 91 -21 85 -46 130 46 130 21 85 34 91 12 48 21 52Z" fill="currentColor"/>
        <path d="M0 0L-21 52 -4 37 2 43 7 32 21 52ZM-12 48L-34 91 -12 75 -5 81 4 66 -7 69Z" fill="#bccfff" opacity=".32"/>
      </g>
      <path id="glint" fill="#fff5c9" d="M0 -10Q1 -1 8 0Q1 1 0 10Q-1 1 -8 0Q-1 -1 0 -10"/>
    </defs>
    <circle cx="966" cy="73" r="44" fill="#fff1cb" />
    {[[93,54],[198,126],[820,69],[1130,42],[1040,108],[335,77],[880,138]].map(([x,y]) => <use key={x} href="#glint" x={x} y={y}/>)}
    <path d="M0 90 Q250 255 660 223 T1200 116V280H0Z" fill="#504d91" />
    {['#373670','#22244f','#141932'].map((color,j) => <g key={color} color={color}>
      {Array.from({ length: 29 }, (_,i) => {
        const x = i * 44 - j * 9;
        const scale = (0.5 + Math.abs(x-600)/490) * (0.54 + (i*37+j*19)%45/100);
        return <use key={i} href="#fir" transform={`translate(${x} ${255+j*34-scale*130-Math.abs(x-600)*.13}) scale(${scale})`}/>;
      })}
    </g>)}
    <path d="M0 232 Q240 213 588 263 Q970 204 1200 236 V280H0Z" fill="#99a9e3"/>
    <path d="M0 247 Q210 211 700 272 Q1045 235 1200 253V280H0Z" fill="#dbe4ff"/>
  </svg>;
}
