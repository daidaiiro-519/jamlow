// What the six words of the principles look like: one thing each, in the colours of the character. `mv` moves only where the character moves too.
const D='var(--mascot)',DK='var(--main)',CR='var(--cream)',Y='var(--mascot-yellow)',O='var(--mascot-orange)',I='var(--mascot-ink)',W='var(--white)'
const line=(d:string,c:string,w:number)=>`<path d="${d}" fill="none" stroke="${c}" stroke-width="${w}" stroke-linecap="round" stroke-linejoin="round"/>`
const dot=(x:number,y:number,r:number,c:string)=>`<circle cx="${x}" cy="${y}" r="${r}" fill="${c}"/>`,mv=(k:string,s:string,at='')=>`<g class="wa ${k}" style="${at}">${s}</g>`
const note=(x:number,y:number,c:string)=>`<g transform="translate(${x} ${y})"><ellipse rx="4" ry="3.200" fill="${c}"/>${line('M3.500-1V-13q1 4 5 4.500',c,2.4)}</g>`
const record=(x:number,y:number,r:number,c:string)=>dot(x,y,r,I)+`<circle cx="${x}" cy="${y}" r="${r*.68}" fill="none" stroke="${D}" stroke-width="1.500"/>`+dot(x,y,r*.38,c)+dot(x,y,1.6,W)
/** Each picture stands on y=60 of a field of 120 by 66. */
const THINGS:Record<string,string>={
 // playing together: two instruments and their notes
 jam:`<g transform="translate(46 40) rotate(-38)">${line('M8 0H38',DK,5)+line('M36 0H43',I,8)}<ellipse cx="-9" rx="14" ry="13" fill="${O}"/><ellipse cx="7" rx="11" ry="9.500" fill="${O}"/>${dot(0,0,4.5,I)}</g><rect x="72" y="38" width="30" height="21" rx="4" fill="${Y}" stroke="${DK}" stroke-width="3"/>${line('M73 47l9 8 9-8 9 8',DK,2)}<ellipse cx="87" cy="38" rx="15" ry="4.500" fill="${W}" stroke="${DK}" stroke-width="3"/>${mv('up',line('M80 35L69 21',I,3)+line('M94 35L105 21',I,3))}${mv('up',note(26,20,O),'animation-delay:-.3s')}`,
 // a mixing desk
 mix:`<rect x="24" y="20" width="72" height="39" rx="8" fill="${DK}"/>${[38,52,66,80].map((x,i)=>line(`M${x} 28V51`,'var(--hill)',3)+mv('fade',`<rect x="${x-5}" y="${[34,42,30,38][i]}" width="10" height="7" rx="2.500" fill="${i%2?O:Y}"/>`,`animation-delay:${-i*.55}s`)).join('')}`,
 // headphones and a record that turns: listening to nothing else
 flow:`${mv('turn',record(60,38,19,Y)+line('M60 24a14 14 0 0 1 12 7',CR,2),'transform-origin:60px 38px')}${line('M36 42C34 6 86 6 84 42',DK,6)}<rect x="28" y="34" width="13" height="22" rx="6" fill="${O}"/><rect x="79" y="34" width="13" height="22" rx="6" fill="${O}"/>`,
 // looking for a record in the box
 dig:`${record(47,32,15,O)}${mv('up',record(72,24,16,Y))}<rect x="27" y="35" width="66" height="25" rx="5" fill="var(--back)"/>${line('M29 47H91','var(--wood)',2.5)}<rect x="50" y="40" width="20" height="6" rx="3" fill="${CR}"/>`,
 // a microphone in the light
 live:`<path d="M60 0L92 60H28Z" fill="${Y}" opacity=".45"/>${line('M60 34V57M49 59H71',DK,4)}<rect x="51" y="8" width="18" height="29" rx="9" fill="${I}"/>${line('M53 18H67M53 24H67',D,2.5)}${line('M45 26c0 20 30 20 30 0',DK,3.5)}${mv('beat',line('M38 14q-5 8 0 16M82 14q5 8 0 16',O,3.5))}`,
 // the needle of a tuner
 tune:`<rect x="25" y="14" width="70" height="45" rx="9" fill="${DK}"/><path d="M34 45a26 26 0 0 1 52 0z" fill="${CR}"/>${line('M40 40l3 2M46 31l2.500 3M74 31l-2.500 3M80 40l-3 2',D,2.5)}${line('M60 25v4',O,3.5)}${mv('needle',line('M60 45V29',O,3))}${dot(60,45,4,I)}${dot(40,52,2.5,Y)}${dot(80,52,2.5,Y)}`}
export const thing=(id:string)=>`<svg viewBox="0 0 120 66" aria-hidden="true">${THINGS[id]??''}</svg>`
