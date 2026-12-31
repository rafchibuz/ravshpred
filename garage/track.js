import { appearance } from './style.js';
import { paintedBody, bodyKit, wing } from './body.js';

// Sprite atlas coordinates in a 1350-wide design space. Both rims rotate around
// their own hubs; the body and lights stay anchored to the contact patches.
const vaz = {
  vaz01:[7,39,427,208, 109,173,361,173,22, 126,123],
  vaz06:[452,39,887,208, 558,173,819,173,22, 126,123],
  vaz07:[899,39,1346,208, 1008,173,1271,173,23, 126,123],
  vaz08:[9,245,436,414, 89,378,356,378,23, 332,332],
  vaz14:[449,246,888,414, 535,378,800,378,23, 330,330],
  vaz12:[898,244,1345,414, 987,377,1259,377,24, 321,331],
  niva:[6,448,421,649, 97,606,344,605,27, 549,548],
  granta:[432,465,881,646, 530,609,794,608,26, 541,554],
  vesta:[892,472,1341,645, 977,607,1251,607,27, 544,555],
};
export const profiles = {
  ...vaz,
  priora:  [11,30,421,175, 98,144,344,143,23, 97,110],
  civic:   [451,25,860,174, 513,140,780,140,25, 86,108],
  e36:     [891,30,1337,175, 987,139,1260,139,26, 95,110],
  evo:     [12,223,427,367, 97,333,346,333,24, 291,305],
  supra:   [453,233,875,366, 541,330,789,329,26, 284,297],
  c63:     [899,223,1340,367, 994,334,1265,334,26, 285,299],
  rs6:     [6,405,429,546, 101,510,352,510,27, 465,480],
  gtr:     [450,406,883,546, 533,507,799,507,27, 457,478],
  porsche: [907,409,1340,545, 1005,506,1249,506,28, 468,466],
  sf90:    [8,604,430,738, 79,701,340,700,28, 660,680],
  m5:      [446,596,879,739, 539,704,809,704,26, 652,668],
  x5:      [896,572,1341,742, 990,705,1267,705,27, 638,655],
};

export function camera(width, height, distances, aspect=0) {
  const size = Math.min(height * Math.min(.615,.24/Math.max(.01,aspect)), width * .36);
  const mid = (distances[0] + distances[1]) / 2;
  const ppm = size / 4.65;
  // Track both bumpers at road scale in close races. Compress big gaps so that
  // even a stationary car remains on screen. Signs outside the pack stay 1:1.
  const half = Math.abs(distances[1] - distances[0]) / 2;
  // Let the pack pull away from the grid and run into the finish.
  const pan = (width-size)*.19*(Math.exp((mid-402)/38)-Math.exp(-mid/25));
  const center = (width+size)/2 + pan;
  const cap = Math.min(center-size,width-center)*.88;
  const gap = cap * Math.tanh(half * ppm / cap);
  const x = m => {
    const delta = Math.abs(m - mid);
    const offset = delta >= half ? gap + (delta - half) * ppm : gap * delta / half;
    return center + Math.sign(m - mid) * offset;
  };
  return {x, ppm, size, scroll:mid*ppm-pan};
}

function rect(c, color, x, y, w, h) {
  c.fillStyle = color;
  c.fillRect(x,y,w,h);
}

function gradient(c,y,h,colors) {
  const fill = c.createLinearGradient(0,y,0,y+h);
  colors.forEach((color,i)=>fill.addColorStop(i/(colors.length-1),color));
  return fill;
}

function glow(c,x,y,rx,ry,color) {
  c.save();
  c.translate(x,y);
  c.scale(rx,ry);
  const fill = c.createRadialGradient(0,0,0,0,0,1);
  fill.addColorStop(0,color);
  fill.addColorStop(1,'transparent');
  rect(c,fill,-1,-1,2,2);
  c.restore();
}

// Generate a seamless asphalt tile once. Individual frames only move its origin.
function asphalt(c) {
  const tile = document.createElement('canvas');
  tile.width = 768;
  tile.height = 192;
  const ctx = tile.getContext('2d');
  let seed = 9283;
  const random = () => (seed = (seed*16807)%2147483647)/2147483647;
  for (let i=0; i<16000; i++) {
    rect(ctx,random()>.5?'#b4c6ff20':'#02051340',random()*768,random()*192,1+random()*5,1);
  }
  for (let i=0; i<160; i++) {
    rect(ctx,'#c0c6ff18',random()*768,random()*192,8+random()*150,.6);
  }
  return c.createPattern(tile,'repeat');
}

function skyline(c,w,h,scroll,image) {
  const horizon = h*.444;
  rect(c, '#10234a',0,0,w,horizon+1);
  if (image.naturalWidth) {
    const width = Math.max(w*1.14,horizon*3);
    const offset = Math.min(width-w, (width-w)*.15 + scroll*.0045);
    c.drawImage(image,-offset,0,width,horizon);
  }
  rect(c,gradient(c,0,horizon,['#01041b59','transparent','#13083a44']),0,0,w,horizon);
  // Light poles, two horizontal guardrails and alternating reflector plates.
  const period = Math.max(h*.97,w*.31);
  for (let x=period*.15-(scroll*.76)%period; x<w+period; x+=period) {
    const top = horizon-h*.3;
    rect(c,'#131629',x,top,3,h*.31);
    rect(c,'#9296b3',x,top,1,h*.31);
    rect(c,'#17192a',x,top,h*.09,3);
    glow(c,x+h*.07,top+3,h*.18,h*.16,'#a6cfff99');
    glow(c,x+h*.07,top+3,h*.07,h*.025,'#d4f7ff');
    rect(c,'#efffff',x+h*.04,top+2,h*.06,2);
  }
  for (let x=-(scroll*.9)%42;x<w;x+=42) rect(c,'#141429',x,horizon-12,3,14);
  for (const y of [horizon-12,horizon-6]) {
    rect(c,'#090d1d',0,y,w,3);
    rect(c,'#9698bd',0,y,w,.9);
  }
  rect(c,gradient(c,horizon,h*.053,['#939bbb','#454867','#242742','#111426']),0,horizon,w,h*.053);
  for (let x=-scroll%96;x<w;x+=96) {
    rect(c,'#171933',x,horizon,2,h*.05);
    rect(c,'#cfb6ff',x+6,horizon+3,23,2);
    glow(c,x+17,horizon+4,30,7,'#994bff');
  }
}

function road(c,w,h,view,texture) {
  const {size,scroll,ppm,x} = view;
  const top = h*.493;
  const middle = h*.725;
  rect(c,gradient(c,top,h-top,['#181d31','#454966','#282a44','#414663','#141626']),0,top,w,h-top);
  c.save();
  c.translate(-scroll%768,top);
  rect(c,texture,0,0,w+768,h-top);
  c.restore();
  for (const y of [.57,.65,.81,.9]) {
    rect(c,'#080e2336',0,h*y,w,h*.027);
    rect(c,'#080e2336',0,h*y+2,w,1);
  }
  for (const y of [top+3,h*.968]) rect(c,'#b0b4dc',0,y,w,2);
  const dash = size*.88;
  for (let i=-scroll%dash; i<w; i+=dash) {
    rect(c,'#ecf0ffb3',i,middle,dash*.49,Math.max(2,h*.011));
    rect(c,'#ffe389',i+dash*.71,middle,6,3);
  }
  for (let i=-scroll%52; i<w; i+=52) {
    rect(c,'#c9cbe0',i,h*.98,26,h*.02);
    rect(c,'#c23562',i+26,h*.98,26,h*.02);
  }
  // Painted grid and photo-finish stripe share the cars' world coordinates.
  const grid = x(0), finish = x(402);
  if (grid>-20 && grid<w+size*1.2) {
    rect(c,'#f8f6ffcb',grid,top,4,h*.48);
    for(const lane of [.53,.75]) {
      rect(c,'#f8f6ff77',grid-size*1.06,h*lane,2,h*.18);
      rect(c,'#f8f6ff77',grid-size*1.06,h*lane,size*.3,2);
    }
  }
  if (finish<w+10 && finish>-50) {
    const cell = h*.48/20;
    for(let i=0;i<20;i++) for(let j=0;j<4;j++) {
      rect(c,(i+j)%2?'#e1e4f3':'#141322',finish+j*cell,top+i*cell,cell+.45,cell+.45);
    }
  }
  for (const m of [0,50,100,150,200,250,300,350,402]) {
    const pos = x(m);
    if(pos < -70 || pos > w+70) continue;
    const label = m===0?'СТАРТ':m===402?'ФИНИШ':m+' м';
    c.font='800 '+Math.max(11,Math.floor(h*.034))+'px "Segoe UI",sans-serif';
    c.textAlign='center';
    const width = c.measureText(label).width+18;
    const high = Math.max(19,h*.065);
    rect(c,'#191a32',pos-2,top-high-9,4,high+8);
    rect(c, m===402?'#ed4171':'#6641c4',pos-width/2,top-high-11,width,high);
    c.fillStyle='#fff';
    c.fillText(label,pos,top-11-high*.3);
  }
  for (let offset=-scroll%(ppm*11);offset<w;offset+=ppm*11) {
    glow(c,offset,h*.943,size*.68,h*.065,'#9678fc66');
  }
}
export function drawCar(c,atlases,driver,nose,y,width,status,color) {
  const {model,mods={}} = driver;
  const atlas = atlases[vaz[model]?1:0];
  const profile = profiles[model] || profiles.priora;
  const {paint,tint,kit,neon,rims,spoiler} = appearance(driver);
  const accent = neon || '#bfcce5';
  const [left,top,right,bottom,ax,ay,bx,by,r,tail,head] = profile;
  const scale = width/(right-left);
  const ratio = atlas.naturalWidth/1350;
  c.save();
  c.translate(nose,y);
  c.scale(scale,scale);
  c.translate(-right,-bottom);
  const mid = (left+right)*.5;
  glow(c,mid,bottom,285,32,'#050410');
  if(color && !neon) glow(c,mid,bottom+4,225,19,color+'60');
  glow(c,mid,bottom-5,245,16,'#070813');
  if (neon) {
    glow(c,mid,bottom+1,258,38,accent);
    glow(c,mid,bottom+3,205,20,accent);
  }
  glow(c,right+85,bottom-2,168,18,'#cae9ff99');
  glow(c,left-20,bottom-5,82,12,'#fc2b5777');
  const beam = c.createLinearGradient(right-28,0,right+212,0);
  beam.addColorStop(0,'#e1f4ff96');
  beam.addColorStop(1,'#c7ebff00');
  c.fillStyle=beam;
  c.beginPath();
  c.moveTo(right-22,head-6);
  c.lineTo(right+212,head-22);
  c.lineTo(right+212,bottom);
  c.lineTo(right-22,head+6);
  c.fill();
  if (atlas.naturalWidth) {
    const draw = (x,y,w,h) => c.drawImage(atlas,x*ratio,y*ratio,w*ratio,h*ratio,x,y,w,h);
    if(paint || tint) c.drawImage(paintedBody(atlas,model,profile,paint,tint),left,top,right-left,bottom-top);
    else draw(left,top,right-left,bottom-top);
    // Rotate the actual alloys. Tyres stay in contact with the road.
    const angle = status.distance * (right-left) / (4.65 * (r+8));
    for (const [x,y] of [[ax,ay],[bx,by]]) {
      c.save();
      c.beginPath();
      c.arc(x,y,r,0,Math.PI*2);
      c.clip();
      c.translate(x,y);
      c.rotate(angle%(Math.PI*2));
      c.translate(-x,-y);
      if(rims) rim(c,x,y,r,rims);
      else draw(x-r-1,y-r-1,2*r+2,2*r+2);
      c.restore();
    }
  }
  const sill = Math.round((ay+by)/2)-(model==='niva'?14:5);
  if(mods.engine) livery(c,ax,bx,sill,mods.engine,accent,driver.uid);
  if(spoiler) wing(c,model,spoiler,paint || accent);
  if(kit) bodyKit(c,profile,kit,sill,paint || accent);
  if(neon) {
    const led = kit ? Math.min(ay+12,sill+17) : sill+6;
    rect(c,'#141726',ax+42,led-3,bx-ax-84,5);
    rect(c,accent,ax+42,led,bx-ax-84,3);
    glow(c,mid,led+4,(bx-ax)*.6,12,neon+'a0');
  }
  glow(c,right-21,head,35,16,'#b3dcff');
  glow(c,right-21,head,15,7,'#fff');
  glow(c,left+13,tail,34,19,'#ff1545');
  glow(c,left+13,tail,13,5,'#ffae84');
  if (status.gear && !status.fault && !status.finish) {
    const length = Math.min(115,Math.sqrt(status.distance)*6);
    rect(c,'#f3527477',left+12-length,tail,length,1.7);
    if(status.distance<5) {
      for(let i=0;i<8;i++){
        const spread = status.distance*34+i*9;
        glow(c,ax-spread,bottom-8-i*2,spread*.42+8,15+i*2,'#dde3ff44');
      }
    }
  }
  c.restore();
}

export function createScene(canvas,sky,atlases) {
  const c = canvas.getContext('2d',{alpha:false});
  const texture = asphalt(c);
  return function paint(drivers,statuses) {
    const w=canvas.clientWidth, h=canvas.clientHeight;
    if (!w || !h) return;
    const density = Math.min(window.devicePixelRatio || 1,2);
    const width=Math.round(w*density),height=Math.round(h*density);
    if (canvas.width!==width || canvas.height!==height) {
      canvas.width=width;
      canvas.height=height;
      c.setTransform(width/w,0,0,height/h,0,0);
    }
    // A tall car in the near lane must clear the tyres of the far lane.
    const [left,top,right,bottom] = profiles[drivers[0].model] || profiles.priora;
    const view = camera(w,h,statuses.map(s=>s.distance),(bottom-top+(drivers[0].style?.spoiler?20:0))/(right-left));
    skyline(c,w,h,view.scroll,sky);
    road(c,w,h,view,texture);
    for(const i of [1,0]) {
      const status = statuses[i];
      drawCar(c,atlases,drivers[i],
        view.x(status.distance),h*(i ? .68 : .93),view.size*(i ? .94 : 1),
        status,i?'#ff446e':'#9660ff');
      // Keep the lane identifiable when both drivers own the same model.
      const offset = h*(i ? .60 : .85);
      const color = i ? '#ff6587' : '#b28aff';
      c.font='italic 900 '+Math.max(11,Math.floor(h*.038))+'px "Segoe UI",sans-serif';
      const tag = i ? (drivers[i].player===null?'БОТ':'VS') : 'ВЫ';
      if (view.x(status.distance)-view.size > 66) {
        rect(c,'#0c0d1bcc',0,offset-12,54,24);
        rect(c,color,51,offset-12,3,24);
        c.textAlign='center';
        c.fillStyle=color;
        c.fillText(tag,25,offset+5);
      }
    }
  };
}
function rim(c,x,y,r,level) {
  const spokes = [0,5,7,10,12,6][level];
  const metal = ['','#dedfe7','#d4945f','#ffd467','#515868','#ffffff'][level];
  c.save();
  c.translate(x,y);
  function circle(radius,fill) {
    c.beginPath();
    c.arc(0,0,radius,0,Math.PI*2);
    c.fillStyle=fill;
    c.fill();
  }
  circle(r,'#14141e');
  const alloy = gradient(c,-r,2*r,[metal,'#fff',metal,'#443634',metal]);
  circle(r-1,alloy);
  circle(r-2.8,'#11131d');
  circle(r*.70,gradient(c,-r,2*r,['#a0a5b0','#1b1b20','#787d89']));
  circle(r*.55,'#252531');
  rect(c,'#bf2931',r*.51,-6,5,12);
  for(let i=0;i<spokes;i++) {
    c.rotate(Math.PI*2/spokes);
    const surface = c.createLinearGradient(-3,0,3,0);
    surface.addColorStop(0,'#1b1924');
    surface.addColorStop(.38,metal);
    surface.addColorStop(.56,level===1?'#ffffff':metal);
    surface.addColorStop(1,'#4e4845');
    c.fillStyle=surface;
    c.beginPath();
    c.moveTo(-2,0);
    c.lineTo(-3,-r+2);
    c.lineTo(1,-r+2);
    c.lineTo(3,0);
    c.fill();
  }
  circle(5,metal);
  circle(3,'#22212b');
  circle(1.7,'#ccc');
  c.restore();
}

function livery(c,ax,bx,base,level,color,uid) {
  c.save();
  c.translate(ax+40,base-34);
  c.transform(1,0,-.45,1,0,0);
  const width=bx-ax-94;
  rect(c,'#090d1ddd',12,13,width,12);
  rect(c,color,12,25,width,3);
  if(level>1) {
    for(let i=0;i<3;i++) {
      rect(c,'#0e1223',28+i*17,-1,16,36);
      rect(c,color,28+i*17,-1,11,36);
    }
  }
  if(level>2) {
    rect(c,'#f3f5ff',width-41,-6,42,37);
    c.fillStyle='#131422';
    c.font='900 23px Arial';
    c.textAlign='center';
    c.fillText(String((uid || 0)%100).padStart(2,'0'),width-20,21);
  }
  c.restore();
}
