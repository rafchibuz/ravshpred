import React, { useLayoutEffect, useRef } from 'react';
import { cars } from './catalog.js';
import { telemetry } from './drive.js';
import { createScene } from './track.js';
import racersUrl from './racers.webp';
import skylineUrl from './skyline.webp';

const sky = new Image();
sky.src = skylineUrl;
const atlas = new Image();
atlas.src = racersUrl;

function lane(driver) {
  return {...driver,model:cars.find(c=>c.name===driver.car)?.id};
}
const metres = s => s.fault || (s.finish ? (s.finish/1000).toFixed(3)+' с' : Math.floor(s.distance)+' м');

export function RaceTrack({room,player,result}) {
  const canvas = useRef(null);
  const own = useRef(null);
  const rival = useRef(null);
  const gap = useRef(null);
  const current = useRef(null);
  const mine = room.drivers.find(d=>d.player===player);
  const other = room.drivers.find(d=>d!==mine);

  // The animation reads the same timestamped controls as the server. Network
  // updates replace only the inputs, keeping the camera and rendering loop alive.
  useLayoutEffect(()=>{
    current.current = {drivers:[lane(mine),lane(other)], green:room.green, result};
  },[room,mine,other,result]);
  useLayoutEffect(()=>{
    const paint = createScene(canvas.current,sky,atlas);
    let frame;
    function draw() {
      if (!canvas.current) return;
      const {drivers,green,result} = current.current;
      const elapsed = green ? Date.now()-green : -1;
      const states = result ? [result.own,result.rival] : drivers.map(d=>green ? telemetry(d,elapsed) : {distance:0});
      // Hold the frame when the first bumper crossed the stripe.
      const photo = result?.own.finish && result.rival.finish;
      paint(drivers,photo ? drivers.map(d=>telemetry(d,Math.min(result.own.finish,result.rival.finish))) : states);
      const delta = states[0].distance-states[1].distance;
      const label = result ? result.title : elapsed<0 ? 'На старте' :
        Math.abs(delta)<.05 ? 'Вровень' : (delta>0?'+':'−')+Math.abs(delta).toFixed(1)+' м';
      for(const [ref,text] of [[own,metres(states[0])],[rival,metres(states[1])],[gap,label]]) {
        if(ref.current && ref.current.textContent!==text) ref.current.textContent=text;
      }
    }
    function animate() {
      draw();
      if (current.current.green && !current.current.result) frame=requestAnimationFrame(animate);
    }
    animate();
    const observer = new ResizeObserver(draw);
    observer.observe(canvas.current);
    sky.addEventListener('load',draw);
    atlas.addEventListener('load',draw);
    return ()=>{
      cancelAnimationFrame(frame);
      observer.disconnect();
      sky.removeEventListener('load',draw);
      atlas.removeEventListener('load',draw);
    };
  },[result,room.green,player,mine.car,other.car]);

  return <div className="race-track">
    <div className="timing">
      <div><b>Вы <span ref={own}/></b><small>{mine.car}</small></div>
      <strong>{result && <small>Фотофиниш</small>}<span ref={gap}/></strong>
      <div><b>{other.name} <span ref={rival}/></b><small>{other.car}</small></div>
    </div>
    <canvas ref={canvas} role="img" aria-label={'Драг на 402 метра. Внизу '+mine.car+', вверху '+other.car}/>
  </div>;
}
