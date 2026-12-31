// Coordinates use the same 1350-wide atlases as track.js. Each entry supplies
// a paint midtone, a spoiler mount, glass outlines and lamp / trim exclusions.
export const panels = {
  vaz01:[180,30,103,'M125 95L145 56H200V95ZM213 55H257Q272 55 289 96H213Z','M9 112H18V141H9Z'],
  vaz06:[99,474,103,'M573 95L596 54H654V95ZM666 54H712Q726 54 750 96H666Z','M453 114H486V129H453Z'],
  vaz07:[34,924,103,'M1023 94L1046 55H1105V94ZM1117 54H1159Q1176 54 1199 95H1117Z','M902 113H920V135H902Z'],
  vaz08:[112,103,251,'M59 291L106 260H163L151 300H68ZM181 261L240 263L289 303L177 299Z','M15 322H29V342H15ZM411 318H430V340H420Z'],
  vaz14:[143,561,253,'M505 291L552 263H569L549 300H514ZM562 297L580 262H632L635 302H562ZM645 261L691 264L737 302H649Z','M459 321H475V342H459ZM853 323H872L883 339H856Z'],
  vaz12:[51,1026,251,'M945 292L1014 261L995 294ZM1010 294L1032 260H1080L1083 296ZM1097 260L1132 262L1184 298L1102 296Z','M902 313H927V331H902ZM1307 325H1331L1339 341H1317Z'],
  niva:[64,84,456,'M66 501L83 467H155V510H71ZM170 467H222L257 510H171Z','M12 538H23V562H12Z'],
  granta:[157,466,517,'M516 515L555 487L538 522ZM558 521L573 483H625L629 524ZM643 483Q683 479 725 525L649 524Z','M437 530H472L455 556H435ZM827 540L863 546L874 565L848 559Z'],
  vesta:[178,922,520,'M970 516L1009 494L992 521ZM1011 519L1021 492L1078 488L1083 522ZM1095 489Q1140 487 1180 528L1100 523Z','M893 533H931L915 556H892ZM1285 542L1328 547L1336 568L1305 562Z'],
  priora:[185,44,74,'M92 73L131 41L109 74ZM119 75L141 40L186 38L190 77ZM198 39Q238 37 281 80L203 78Z','M17 81H32L41 109H17ZM389 96L409 101L415 118H395Z'],
  civic:[162,532,35,'M514 67Q536 34 582 36L586 75L522 72ZM595 36Q655 33 705 81L604 77Z','M458 71H475V103H458ZM817 97L842 99L852 115H819Z'],
  e36:[140,920,72,'M986 66Q1015 39 1053 40L1058 76L991 75ZM1062 40Q1124 36 1167 81L1068 77Z','M897 85H919V103H897ZM1301 115L1307 103H1328V116Z'],
  evo:[208,42,266,'M107 269Q113 230 183 230L188 272ZM193 230Q252 229 296 276L201 273Z','M19 282H35V304H19ZM381 298H404L417 314H391Z'],
  supra:[175,481,270,'M571 264L603 249L600 273L576 270ZM606 248Q654 231 698 274L606 272Z','M834 288H855L868 306H845Z'],
  c63:[58,934,268,'M997 257Q1033 241 1066 239L1073 265L1012 262ZM1076 238Q1135 229 1182 268L1081 265Z','M906 278H945L931 290H906ZM1294 290L1327 293L1335 310L1310 303Z'],
  rs6:[181,92,414,'M60 446L107 420L135 417L122 447ZM132 447L144 416L193 414L199 448ZM203 414Q246 413 286 451L213 448Z','M13 456H48L35 474H12ZM384 469L418 475L421 486H401Z'],
  gtr:[53,478,441,'M567 439L578 426L606 422L610 444ZM612 420L668 415L715 445L619 444Z','M456 446H485L477 470H451ZM816 460L850 466L870 480L838 477Z'],
  porsche:[203,935,455,'M1010 443L1062 429L1068 449L1014 447ZM1070 426Q1128 408 1172 452L1081 450Z','M912 461H962L951 472H912ZM1278 456L1299 460L1311 480L1294 474Z'],
  sf90:[161,36,641,'M154 623L176 620L183 635ZM184 620Q240 605 302 653L207 650Z','M11 647H39V661H11ZM384 669L412 674L420 685L398 681Z'],
  m5:[118,477,637,'M541 625L575 612L577 639H547ZM580 612L631 606L638 641L585 639ZM641 607Q685 605 733 644L653 641Z','M451 646H479L468 664H451ZM835 664L856 660L877 675H850Z'],
  x5:[30,972,585,'M964 611L992 588L1017 587L999 624H975ZM1008 624L1025 586L1082 586L1090 626ZM1096 587Q1146 583 1192 630L1109 627Z','M901 632H945L930 647H901ZM1291 649L1324 646L1338 668L1305 658Z'],
};

// Cache a small set of painted bodies, never read back the running race canvas.
const bodies = new Map();
export function paintedBody(atlas,model,profile,paint,tint) {
  const key = [model,paint,tint].join('/');
  if (bodies.has(key)) return bodies.get(key);
  const [mid,,,glass,trim] = panels[model];
  const [left,top,right,bottom,ax,ay,bx,by,r] = profile;
  const scale = atlas.naturalWidth/1350;
  const body = document.createElement('canvas');
  body.width = Math.round((right-left)*scale);
  body.height = Math.round((bottom-top)*scale);
  const c = body.getContext('2d',{willReadFrequently:true});
  c.setTransform(body.width/(right-left),0,0,body.height/(bottom-top),-left*body.width/(right-left),-top*body.height/(bottom-top));
  function original() {
    c.drawImage(atlas,left*scale,top*scale,(right-left)*scale,(bottom-top)*scale,left,top,right-left,bottom-top);
  }
  original();
  const windows = new Path2D(glass);
  if (paint) {
    // Normalize each factory paint's reflectance, keeping shadows and specular highlights.
    const base = [1,3,5].map(i=>parseInt(paint.slice(i,i+2),16));
    const pixels = c.getImageData(0,0,body.width,body.height);
    const data = pixels.data;
    const lut = Array.from({length:256},(_,v)=>{
      const tone = Math.min(1,Math.pow(v/mid,.78))*.88;
      const white = Math.max(0,(v-mid)/(255-mid));
      return base.map(ch=>ch*tone+(255-ch*tone)*white);
    });
    for(let i=0;i<data.length;i+=4) {
      if (!data[i+3]) continue;
      const tone = lut[Math.max(data[i],data[i+1],data[i+2])];
      data[i]=tone[0]; data[i+1]=tone[1]; data[i+2]=tone[2];
    }
    c.putImageData(pixels,0,0);
    const protectedAreas = new Path2D(trim);
    for(const [x,y] of [[ax,ay],[bx,by]]) {
      const radius = model==='niva'?46:bottom-y;
      protectedAreas.moveTo(x+radius,y);
      protectedAreas.arc(x,y,radius,0,Math.PI*2);
    }
    c.save();
    c.clip(protectedAreas);
    original();
    c.restore();
    c.save();
    c.clip(windows);
    original();
    c.restore();
  }
  if (tint) {
    c.globalCompositeOperation='source-atop';
    const shade = c.createLinearGradient(ax,top,bx-30,top-85);
    for (const [pos,color] of [[0,'#101425'],[.32,'#060915'],[.33,'#202a40'],[.68,'#070813'],[1,'#151c2d']])
      shade.addColorStop(pos,color);
    c.globalAlpha = [0,.35,.65,.95][tint];
    c.fillStyle = shade;
    c.fill(windows);
  }
  if (bodies.size>=32) bodies.delete(bodies.keys().next().value);
  bodies.set(key,body);
  return body;
}
function polygon(c,fill,points) {
  c.beginPath();
  c.moveTo(points[0],points[1]);
  for(let i=2;i<points.length;i+=2) c.lineTo(points[i],points[i+1]);
  c.closePath();
  c.fillStyle=fill;
  c.fill();
}

export function wing(c,model,type,color) {
  const [,x,y] = panels[model];
  c.save();
  c.translate(x,y);
  const hatch = ['vaz08','vaz12','vaz14','niva','rs6','x5','civic'].includes(model);
  const height = hatch ? [0,5,8,12][type] : [0,6,17,29][type];
  if(hatch) c.transform(1,0,1.3,1,0,1);
  const metal = c.createLinearGradient(0,-height,0,3);
  metal.addColorStop(0,'#777d8e');
  metal.addColorStop(.35,'#171922');
  metal.addColorStop(1,'#090a13');
  if(type===1) {
    polygon(c,metal,[-24,-8, -8,-6, 32,0, 0,3, -17,0]);
    polygon(c,color,[-24,-8, -8,-7, 24,-1, -17,-5]);
  } else {
    polygon(c,metal,[-8,-height,1,-height, 13,1, 21,3, -4,4, 1,0]);
    polygon(c,'#9799a2',[-8,-height,-6,-height,3,1,1,1]);
    c.translate(-6,-height);
    if(hatch) c.transform(1,0,-1.3,1,0,0);
    polygon(c,'#0c0c14',[-32,-6,33,-2,31,2,-23,3]);
    polygon(c,'#84899e',[-32,-6,33,-3,31,-1,-25,-4]);
    if (type===3) {
      polygon(c,'#15141c',[-33,-12,8,-8,14,4,-25,6]);
      polygon(c,color,[-33,-12,8,-8,9,-5,-31,-9]);
      polygon(c,'#464857',[-25,6,14,4,12,2,-26,4]);
    } else polygon(c,color,[-31,-5,25,-2,28,0,-28,-2]);
  }
  c.restore();
}

export function bodyKit(c,profile,kit,sill,color) {
  const [left,,right,,ax,ay,bx,by,r] = profile;
  const edge = kit===2 ? '#9ea6bb' : color;
  const gap = r+14;
  c.save();
  const low = Math.min(ay+12,sill+17);
  const skirt = c.createLinearGradient(0,low-15,0,low);
  skirt.addColorStop(0,kit===1 ? color : '#11131d');
  skirt.addColorStop(.34,kit===1 ? color : '#434555');
  skirt.addColorStop(.6,'#16161e');
  skirt.addColorStop(1,'#070713');
  // Rear diffuser, side skirt, front splitter. Keep the nose at the timing line.
  for(const [a,b] of [[left+9,ax-gap],[ax+gap,bx-gap],[bx+gap,right-3]]) {
    polygon(c,skirt,[a,low-17,b-4,low-16,b,low-3,b+2,low,a+3,low,a-3,low-4]);
    polygon(c,edge,[a,low-4,b,low-4,b+2,low-1,a+3,low-1]);
  }
  for(let i=0;i<3;i++) {
    const x=left+14+i*8;
    polygon(c,'#060915',[x,low-10,x+4,low-10,x+9,low+3,x+4,low+3]);
  }
  if(kit>1) {
    polygon(c,'#090910',[right-38,low-22,right-6,low-28,right-14,low-19,right-32,low-15]);
    polygon(c,edge,[right-38,low-22,right-6,low-28,right-10,low-25,right-35,low-20]);
    polygon(c,'#131521',[ax+gap,low-2,ax+gap+1,low-24,ax+gap+35,low-5]);
    polygon(c,edge,[ax+gap,low-21,ax+gap,low-24,ax+gap+35,low-5]);
  }
  if(kit===3) for(const [x,y] of [[ax,ay],[bx,by]]) {
    const arch=c.createLinearGradient(x,y-gap-6,x,y+5);
    arch.addColorStop(0,'#848998');
    arch.addColorStop(.18,'#2c2d3e');
    arch.addColorStop(1,'#101019');
    c.strokeStyle=arch;
    c.lineWidth=8;
    c.beginPath();
    c.arc(x,y,gap+2,Math.PI-.09,2*Math.PI+.09);
    c.stroke();
    c.fillStyle='#cccddd';
    for(let i=0;i<7;i++) {
      const t=Math.PI*(1+i/6);
      c.beginPath();
      c.arc(x+(gap+2)*Math.cos(t),y+(gap+2)*Math.sin(t),1.2,0,Math.PI*2);
      c.fill();
    }
  }
  c.restore();
}
