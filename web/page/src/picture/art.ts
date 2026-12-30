// The small figures a part of a diagram can wear.
import {fig} from '../dino'
import {people} from '../people'
/** What the mascot is doing, by the names used in a picture. */
export const WORK=['talk','build','check','show','done']
export const work=(n:string|null)=>Math.max(0,WORK.indexOf(n??''))
const box=(s:string)=>`<svg class="art" viewBox="-28 -52 56 56" aria-hidden="true">${s}</svg>`
const FIGURES:{[name:string]:string}={
 person:people[0],claude:people[1],
 phone:'<rect x="-17" y="-50" width="34" height="50" rx="7" fill="var(--area)"/><rect x="-13" y="-46" width="26" height="42" rx="4" fill="var(--blank)"/><path d="M-13-17Q-6-24 2-18T13-20V-3H-13Z" fill="var(--sand)"/><path d="M-13-11Q-3-17 5-11T13-12V-3H-13Z" fill="var(--hill)"/><rect x="-9" y="-41" width="18" height="6" rx="3" fill="var(--main)"/>',
 data:'<path d="M-20-40V-8Q-20 0 0 0T20-8V-40Z" fill="var(--mint-deep)" stroke="var(--main)" stroke-width="3"/><ellipse cy="-40" rx="20" ry="8" fill="var(--mint)" stroke="var(--main)" stroke-width="3"/><path d="M-20-24Q-20-16 0-16T20-24" fill="none" stroke="var(--main)" stroke-width="3"/>',
 file:'<path d="M-17-48H7L18-37V0H-17Z" fill="var(--blank)" stroke="var(--main)" stroke-width="3" stroke-linejoin="round"/><path d="M-9-30H9M-9-20H9M-9-10H3" stroke="var(--outline)" stroke-width="3.500" stroke-linecap="round"/>',
 server:'<rect x="-21" y="-46" width="42" height="19" rx="5" fill="var(--mint)" stroke="var(--main)" stroke-width="3"/><rect x="-21" y="-22" width="42" height="19" rx="5" fill="var(--mint)" stroke="var(--main)" stroke-width="3"/><path d="M-12-36.500h.1M-12-12.500h.1M-3-36.500H12M-3-12.500H12" stroke="var(--main)" stroke-width="4" stroke-linecap="round"/>'}
export const ARTS=[...Object.keys(FIGURES),'dino']
export const art=(name:string|null)=>{if(!name)return'';if(!ARTS.includes(name.split(':')[0]))console.error(`art="${name}" は使えない。使える名前：${ARTS.join('、')}`);return name.startsWith('dino')?fig(work(name.split(':')[1]??null),1,'class="art dn"').replace(/class="dn s(\d)" (viewBox="[^"]*") class="art dn"/,'class="art dn s$1" $2'):FIGURES[name]?box(FIGURES[name]):''}
