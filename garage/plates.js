import { specials } from './catalog.js';

export const letters = 'АВЕКМНОРСТУХ';
export const regions = ['77','93','193','23','50','97','78','99','777'];
export const tiers = [
  { title:'Обычный', color:'#b6c4d6', weight:6000, sample:'К482МТ77' },
  { title:'Необычный', color:'#5be29a', weight:2300, sample:'В550ОР93' },
  { title:'Зеркальный', color:'#52adff', weight:1100, sample:'А707МР77' },
  { title:'Эпический', color:'#bc86ff', weight:450, sample:'Х007ОР23' },
  { title:'Легендарный', color:'#ffc155', weight:125, sample:'А777ВК97' },
  { title:'Мифический', color:'#ff648a', weight:23, sample:'А777АА777' },
  { title:'Стример', color:'#44f5ee', weight:2, sample:'Личная серия' },
];
export const conditions = [
  {limit:700, title:'С завода'},
  {limit:2200, title:'Почти новый'},
  {limit:5000, title:'С пробегом'},
  {limit:8000, title:'Поношенный'},
  {limit:10000, title:'Сильно изношенный'},
];

function classify(digits, mono) {
  const [a,b,c] = digits;
  if (a===b && b===c) return mono ? 5 : 4;
  if (mono || digits.startsWith('00') || ['123','321','789'].includes(digits)) return 3;
  if (a===c) return 2;
  if (a===b || b===c) return 1;
  return 0;
}

const personal = specials.filter(s=>s.plate);
export function tierOf(plate) {
  if (personal.some(s=>s.plate===plate)) return tiers[6];
  return tiers[classify(plate.slice(1,4), plate[0]===plate[4] && plate[4]===plate[5])];
}

export function conditionOf(item) {
  // Stable fallback for items issued before wear was introduced.
  let wear = item.wear;
  if (wear == null) {
    wear = 0;
    for (const ch of item.plate) wear = (wear*31 + ch.charCodeAt(0)) % 10000;
  }
  const level = conditions.findIndex(c=>wear<c.limit);
  return {wear, level, title:conditions[level].title};
}

// Index the digit and letter groups separately instead of storing millions of plates.
const series = [[],[]];
for (const a of letters) for (const b of letters) for (const c of letters)
  series[Number(a===b && b===c)].push(a+b+c);

const pools = tiers.map(()=>[]);
for (let mono=0;mono<=1;mono++) {
  const groups = tiers.map(()=>[]);
  for (let n=1;n<=999;n++) {
    const digits = String(n).padStart(3,'0');
    groups[classify(digits,mono)].push(digits);
  }
  groups.forEach((digits,i)=>{
    if (digits.length) pools[i].push({digits, names:series[mono], count:digits.length*series[mono].length*regions.length});
  });
}
const sizes = pools.map(pool=>pool.reduce((n,g)=>n+g.count,0));

function plateAt(pool,index) {
  for (const {digits,names,count} of pool) {
    if (index >= count) { index-=count; continue; }
    const region = regions[index % regions.length];
    index = Math.floor(index/regions.length);
    const name = names[index % names.length];
    return name[0]+digits[Math.floor(index/names.length)]+name.slice(1)+region;
  }
}

export function availability(items) {
  const issued = new Set(items.filter(i=>i.plate).map(i=>i.plate));
  const remaining = personal.filter(s=>!issued.has(s.plate));
  const used = new Set([...issued,...personal.map(s=>s.plate)]);
  const free = [...sizes];
  free[6] = remaining.length;
  for (const plate of used) {
    if (regions.includes(plate.slice(6))) free[classify(plate.slice(1,4),plate[0]===plate[4] && plate[4]===plate[5])]--;
  }
  const weights = tiers.map((t,i)=>free[i]>0?t.weight:0);
  const fallback = weights.findIndex(w=>w>0);
  if (fallback>=0) weights[fallback]+=10000-weights.reduce((a,b)=>a+b,0);
  return {weights, remaining, used};
}

export function spinPlate(items,rand) {
  const {weights, remaining, used} = availability(items);
  let roll = rand(10000);
  const tier = weights.findIndex(weight=>(roll-=weight)<0);
  if (tier===6) return remaining[rand(remaining.length)];
  if (tier>=0) {
    const size = sizes[tier];
    const start = rand(size);
    for(let i=0;i<size;i++) {
      const plate = plateAt(pools[tier],(start+i)%size);
      if(!used.has(plate)) return {plate};
    }
  }
  throw new Error('В этой серии не осталось свободных номеров');
}
