// Empty fields inherit the visual effects of performance upgrades. Explicit zero disables them.
export const styles = {
  paint:   {name:'Цвет кузова', price:350},
  rims:    {name:'Диски', price:400, choices:['Завод','Хром','Бронза','Золото','Графит','Белые']},
  tint:    {name:'Тонировка', price:150, choices:['Завод','35%','65%','95%']},
  spoiler: {name:'Спойлер', price:300, choices:['Завод','Лип','Спорт','GT']},
  kit:     {name:'Обвес', price:500, choices:['Завод','Стрит','Карбон','Расширение']},
  neon:    {name:'Подсветка', price:250},
};
export const glowColors = [null,'#43f4ed','#b17aff','#ffac38'];
export function appearance({mods={},style={}}) {
  return {
    paint:style.paint,
    rims:style.rims ?? mods.tires ?? 0,
    tint:style.tint || 0,
    spoiler:style.spoiler || 0,
    kit:style.kit || 0,
    neon:style.neon===0 ? null : style.neon || glowColors[mods.gearbox||0],
  };
}

export function validStyle(style) {
  if (!style || typeof style!=='object' || Array.isArray(style)) return false;
  return Object.entries(style).every(([key,v])=>{
    if (!Object.hasOwn(styles,key)) return false;
    const {choices} = styles[key];
    if (choices) return Number.isInteger(v) && v>=0 && v<choices.length;
    return (key==='neon' && v===0) || (typeof v==='string' && /^#[0-9a-f]{6}$/.test(v));
  });
}

export function quote(car,draft) {
  const unlock = Object.keys(styles).filter(key=>draft[key] && !car.unlocked?.includes(key));
  const price = unlock.reduce((n,key)=>n+styles[key].price,0);
  const changed = Object.keys(styles).some(key=>draft[key]!==car.style?.[key]);
  return {unlock,price,changed};
}
