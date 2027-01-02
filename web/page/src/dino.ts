// The character in its states: drawn by code, one still picture for each.
// The dinosaur as parts that can move. fig(state, props): 0 talking over plans, 1 building, 2 checking, 3 waiting for the person, 4 done. props=0 keeps the headphones and drops the other things it holds.
const D='var(--mascot)',DK='var(--main)',CR='var(--cream)',Y='var(--mascot-yellow)',O='var(--mascot-orange)',I='var(--mascot-ink)',W='var(--white)',BL='var(--cheek)'
const line=(d:any,c:any,w:any)=>`<path d="${d}" fill="none" stroke="${c}" stroke-width="${w}" stroke-linecap="round" stroke-linejoin="round"/>`
const P=(d:any,c:any)=>`<path d="${d}" fill="${c}"/>`,dot=(x:any,y:any,r:any,c:any,k='')=>`<circle cx="${x}" cy="${y}" r="${r}" fill="${c}" ${k}/>`,el=(x:any,y:any,a:any,b:any,c:any)=>`<ellipse cx="${x}" cy="${y}" rx="${a}" ry="${b}" fill="${c}"/>`
const g=(k:any,s:any)=>`<g class="${k}">${s}</g>`
const note=(x:any,y:any,c:any,n:any)=>`<g transform="translate(${x} ${y})"><g class="nt n${n}">${el(0,0,4.6,3.6,c)}${line('M4-1V-15q1 4 6 5',c,2.8)}</g></g>`
const back=[[70,5,9],[52,8,10],[37,18,10.5],[29,33,10],[30,50,9],[38,65,8.5],[43,79,7]].map(([x,y,r],i)=>dot(x,y,r,i%2?Y:O,`class="cr" style="animation-delay:${i*.13-1}s"`))
const face=(s:any)=>g('eye',s===4?line('M62 34q4-6 8.500 0M86 32q4-6 8.500 0',I,3.4):dot(67,33,5,I)+dot(91,31,4.6,I)+dot(68.600,31,1.600,W)+dot(92.500,29.200,1.500,W))+dot(97,41,1.3,DK)+dot(103,40,1.3,DK)
 +(s===4||s===0?`<path class="mo" d="M80 51Q92 54 104 49Q102 63 91 63Q82 62 80 51z" fill="${I}"/>`:s===3?line('M80 53Q91 61 104 51',I,2.8):line('M86 55q6 2 12-1',I,2.8))+el(60,48,5.5,3.8,BL)
const phones=line('M44 34C43 14 58 4 80 7',DK,6)+el(44,40,10,13.5,DK)+el(42.5,40,5,8.5,Y)
const guitar=`<g transform="translate(70 95) rotate(-22)">${line('M8 0H42',DK,5)+line('M40 0H47',I,8)+el(-8,0,13,12,O)+el(7,0,10,9,O)+dot(0,0,4.5,I)}</g>`
const desk=line('M92 100H138',DK,5)+line('M99 101V121M132 101V121',DK,4)+line('M100 96H122',I,4)+line('M122 95L130 74',I,4.5)
const sheet=(x:any,y:any,on:any)=>`<g transform="translate(${x} ${y})"><rect width="30" height="38" rx="5" fill="${W}" stroke="${DK}" stroke-width="3"/>${on?line('M8 19l5 6 9-12',O,4.5):[10,19,28].map((v:any,i:any)=>g('ck c'+i,line(`M6 ${v}l2 2 3-4`,O,2.6))+line(`M15 ${v}h9`,'var(--off)',2.6)).join('')}</g>`
const lens=line('M106 92L113 82',DK,5)+`<circle cx="118" cy="75" r="9.500" fill="var(--mint)" fill-opacity=".55" stroke="${DK}" stroke-width="4"/>`
function held(s:number,p:number){
 if(s===0)return p?guitar+line('M84 80q10 2 14-1',D,8)+g('strum',line('M54 78q-7 9 6 15',D,8)):g('talk',line('M82 80q12 1 18-9',D,8))
 if(s===1)return p?desk+g('ty a',line('M82 80q8 9 21 12',D,8))+g('ty b',line('M76 84q10 11 22 10',D,8)):g('beat',line('M82 82q10 4 15 6',D,8))
 if(s===2)return p?sheet(110,60,0)+g('scan',lens+line('M82 82q12 12 24 9',D,8)):line('M82 84q14 3 13-12',D,8)
 if(s===3)return g('show',(p?sheet(98,66,1):'')+line(p?'M82 82q8 9 18 6':'M82 80q12-3 19-13',D,8))
 return line('M83 80q12-3 17-14',D,8)}
export function fig(s:number,p=1,w=''){const on=s===0&&p?'':phones
 return `<svg class="dn s${s}" viewBox="-4 -20 148 148" ${w} aria-hidden="true"><ellipse class="sh" cx="60" cy="121" rx="42" ry="4.500" fill="var(--mascot-ink)" opacity=".13"/><g class="jump">${g('tail',P('M76 110C50 123 20 117 11 97C6 85 9 73 15 64C19 76 23 85 33 90C43 94 49 90 50 80Z',D))}${s===4?line('M54 80q-14-3-19-15',D,8):''}${back[5]+back[6]}${g('sway',P('M48 62H84Q90 78 88 94Q86 112 68 112Q48 112 48 92Z',D)+P('M64 72H86Q87 96 80 105Q66 107 64 92Z',CR))}${g('foot',el(58,115,10,6,D))+el(80,115,10,6,D)}${g('head',back.slice(0,5).join('')+P('M30 40C30 17 45 5 64 5C82 5 93 15 97 29C109 32 114 41 112 51C109 64 95 70 78 71C52 73 30 66 30 40Z',D)+P('M76 47C84 40 101 34 110 40C115 52 106 64 90 67C76 68 70 56 76 47Z',CR)+face(s)+on)}${held(s,p)}</g>${s===0||s===4?note(118,10,O,0)+note(16,14,Y,1):s===1?note(118,16,O,0):''}</svg>`}
export const css=`.dn{display:block;overflow:visible}.dn *{transform-box:view-box}
.dn g,.dn circle,.dn .sh{animation-timing-function:ease-in-out;animation-iteration-count:infinite}
@keyframes tail{50%{transform:rotate(5deg)}}.dn .tail{transform-origin:62px 104px;animation-name:tail;animation-duration:1.6s}
@keyframes blink{0%,94%,100%{transform:none}97%{transform:scaleY(.1)}}.dn .eye{transform-origin:80px 33px;animation:blink 4s infinite}.s4 .eye{animation:none}
@keyframes nod{50%{transform:rotate(5deg) translateY(2px)}}@keyframes rock{0%,100%{transform:rotate(-4deg)}50%{transform:rotate(4deg)}}
.dn .head{transform-origin:62px 72px}.s0 .head{animation-name:rock;animation-duration:1.2s}.s1 .head{animation-name:nod;animation-duration:.6s}.s3 .head{animation-name:rock;animation-duration:2.4s}
@keyframes look{0%,100%{transform:none}50%{transform:rotate(7deg)}}.s2 .head{animation-name:look;animation-duration:2.4s}
@keyframes flow{0%,100%{fill:var(--mascot-yellow)}30%{fill:var(--flame)}}.s1 .cr{animation-name:flow;animation-duration:1.3s}
@keyframes strum{50%{transform:translate(3px,7px)}}.dn .strum{animation-name:strum;animation-duration:.4s}
@keyframes sing{50%{transform:scaleY(.55)}}.dn .mo{transform-origin:92px 51px;animation:sing .6s ease-in-out infinite}
@keyframes type{50%{transform:translateY(-4px)}}.dn .ty{animation-name:type;animation-duration:.3s}.dn .b{animation-delay:-.15s}
@keyframes tap{50%{transform:rotate(-14deg)}}.s0 .foot,.s1 .foot{transform-origin:66px 118px;animation-name:tap;animation-duration:.6s}
@keyframes scan{0%,100%{transform:translateY(-3px)}50%{transform:translateY(17px)}}.dn .scan{animation-name:scan;animation-duration:2.4s}
@keyframes ck{0%,15%{opacity:0}30%,100%{opacity:1}}.dn .ck{animation:ck 2.4s infinite}.dn .c1{animation-delay:.35s}.dn .c2{animation-delay:.7s}
@keyframes show{50%{transform:translateY(-6px)}}.dn .show,.dn .talk,.dn .beat{animation-name:show;animation-duration:1.2s}.dn .beat{animation-duration:.6s}
@keyframes jump{0%,100%{transform:scale(1.04,.94)}20%,80%{transform:none}50%{transform:translateY(-13px)}}.s4 .jump{transform-origin:62px 120px;animation-name:jump;animation-duration:.8s}
@keyframes shade{50%{transform:scaleX(.75)}}.s4 .sh{transform-origin:60px 121px;animation-name:shade;animation-duration:.8s}
@keyframes nt{0%{opacity:0;transform:translate(0,8px)}30%{opacity:1}100%{opacity:0;transform:translate(6px,-12px)}}.dn .nt{animation-name:nt;animation-duration:1.8s}.dn .n1{animation-delay:-.9s}
@media(prefers-reduced-motion:reduce){.dn *{animation:none!important}}.still .dn *{animation:none!important}`
