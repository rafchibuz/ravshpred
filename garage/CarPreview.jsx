import React, { useLayoutEffect, useRef } from 'react';
import { drawCar } from './track.js';
import racersUrl from './racers.webp';
import vazUrl from './vaz.webp';

export const atlases = [racersUrl,vazUrl].map(url=>{
  const image = new Image();
  image.src = url;
  return image;
});

export function CarPreview({car,stock=false}) {
  const canvas = useRef(null);
  useLayoutEffect(()=>{
    const c = canvas.current.getContext('2d');
    function paint() {
      c.clearRect(0,0,1000,520);
      drawCar(c,atlases,{model:car.id,uid:car.uid,mods:stock ? {} : car.mods,style:stock ? {} : car.style},865,426,730,{distance:0},null);
    }
    paint();
    for(const a of atlases) a.addEventListener('load',paint);
    return ()=>{ for(const a of atlases) a.removeEventListener('load',paint); };
  },[car,stock]);
  return <canvas className="car-preview" ref={canvas} width="1000" height="520" role="img"
    aria-label={car.name+(stock?' · заводской вид':' · текущий вид')}/>;
}
