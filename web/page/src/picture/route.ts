// Where the lines of a <jam-map> run. The parts stand in rows, so between two rows there is always an open strip, and beside them an open margin; a line only ever runs there.
// Both ends stand on the edge of their part, no two lines share a stretch, and none runs beside a frame.
export type Box={x:number;y:number;w:number;h:number;row:number;col:number;area:number}
export type Link={from:number;to:number}
/** What the rows need before they are drawn: how many lines run in the strip under each row (strip 0 is above the first), and how many run up each side, inside each frame (by its number) and outside all of them (-1). */
export type Plan={lanes:number[];sides:Map<number,[number,number]>;ways:Way[]}
type Way={link:number;up:number;down:number;kind:'beside'|'near'|'under'|'far';strip:number;lane:number;strip2:number;lane2:number;side:number;slot:number;area:number}
export function plan(at:{row:number;col:number;of:number;area:number}[],rows:number,links:Link[]):Plan{
 const lanes=Array(rows+1).fill(0),sides=new Map<number,[number,number]>(),ways=links.map((l,i):Way=>{let up=l.from,down=l.to;if(at[up].row>at[down].row||at[up].row===at[down].row&&at[up].col>at[down].col)[up,down]=[down,up]
  const a=at[up],b=at[down],w:Way={link:i,up,down,kind:'near',strip:a.row+1,lane:0,strip2:b.row,lane2:0,side:0,slot:0,area:-1}
  if(a.row===b.row){if(b.col-a.col===1)w.kind='beside';else{w.kind='under';w.lane=lanes[w.strip]++}}
  else if(b.row-a.row===1)w.lane=lanes[w.strip]++
  else{w.kind='far';w.side=(a.col+.5)/a.of+(b.col+.5)/b.of>1?1:0;w.area=a.area===b.area?a.area:-1;const n=sides.get(w.area)??[0,0];w.slot=n[w.side]++;sides.set(w.area,n);w.lane=lanes[w.strip]++;w.lane2=lanes[w.strip2]++}
  return w})
 return{lanes,sides,ways}}
export const LANE=11,SLOT=10
/** The height of a strip that `n` lines run through. */
export const gap=(n:number)=>Math.max(34,24+n*LANE)
/** The corners of each line, from its start to its end, once the parts have their places. `strips` are the top and bottom of the open strips, `edges` the left and right end of the open margins, of each frame and of the whole. */
export function route(p:Plan,b:Box[],links:Link[],strips:[number,number][],edges:Map<number,[number,number]>):number[][][]{
 // The places on the upper and lower edge of each part where a line stands, side by side in the order of where they lead.
 const ends:{part:number;low:boolean;way:number;toward:number;x:number}[]=[],mid=(i:number)=>b[i].x+b[i].w/2,sideX=(w:Way)=>{const e=edges.get(w.area)!;return w.side?e[1]-9-w.slot*SLOT:e[0]+9+w.slot*SLOT}
 p.ways.forEach((w,i)=>{if(w.kind==='beside')return;const far=w.kind==='far';ends.push({part:w.up,low:true,way:i,toward:far?sideX(w):mid(w.down),x:0},{part:w.down,low:w.kind==='under',way:i,toward:far?sideX(w):mid(w.up),x:0})})
 for(const part of b.keys())for(const low of[true,false]){const l=ends.filter(e=>e.part===part&&e.low===low).sort((q,r)=>q.toward-r.toward),{x,w}=b[part];l.forEach((e,i)=>e.x=x+w*(i+1)/(l.length+1))}
 const end=(way:number,part:number)=>ends.find(e=>e.way===way&&e.part===part)!
 // Two parts one above the other are joined by a straight line where both can use the same place. It then moves as one.
 const E=12,low=(e:typeof ends[0])=>b[e.part].x+E,high=(e:typeof ends[0])=>b[e.part].x+b[e.part].w-E,strip=(e:typeof ends[0])=>b[e.part].row+(e.low?1:0)
 const spots=strips.map(():{ends:typeof ends;x:number;min:number;max:number}[]=>[])
 p.ways.forEach((w,i)=>{if(w.kind==='beside')return;const u=end(i,w.up),d=end(i,w.down),min=Math.max(low(u),low(d)),max=Math.min(high(u),high(d)),x=(u.x+d.x)/2
  if(w.kind==='near'&&Math.abs(u.x-d.x)<40&&x>=min&&x<=max)spots[w.strip].push({ends:[u,d],x,min,max});else for(const e of[u,d])spots[strip(e)].push({ends:[e],x:e.x,min:low(e),max:high(e)})})
 // No two lines stand at the same place of a strip: they are moved apart, first to the right, then to the left where there is no more room.
 for(const l of spots){l.sort((q,r)=>q.x-r.x);const near=Math.min(SLOT,l.length>9?6:SLOT);for(let i=1;i<l.length;i++)l[i].x=Math.min(l[i].max,Math.max(l[i].x,l[i-1].x+near));for(let i=l.length-2;i>=0;i--)l[i].x=Math.max(l[i].min,Math.min(l[i].x,l[i+1].x-near));for(let i=1;i<l.length;i++)l[i].x=Math.min(l[i].max,Math.max(l[i].x,l[i-1].x+near));for(const q of l)for(const e of q.ends)e.x=q.x}
 const lane=(s:number,n:number)=>{const[t,u]=strips[s],k=p.lanes[s];return k<2?(t+u)/2:t+13+(u-t-26)*n/(k-1)}
 return p.ways.map((w,i)=>{const A=b[w.up],B=b[w.down];let l:number[][]
  if(w.kind==='beside'){const both=p.ways.filter(o=>o.kind==='beside'&&o.up===w.up&&o.down===w.down),n=both.indexOf(w),top=Math.max(A.y,B.y),low=Math.min(A.y+A.h,B.y+B.h),y=top+(low-top)*(n+1)/(both.length+1);l=[[A.x+A.w,y],[B.x,y]]}
  else{const u=end(i,w.up),d=end(i,w.down),y=lane(w.strip,w.lane),from=[u.x,A.y+A.h],to=[d.x,w.kind==='under'?B.y+B.h:B.y]
   if(w.kind==='far'){const x=sideX(w),z=lane(w.strip2,w.lane2);l=[from,[u.x,y],[x,y],[x,z],[d.x,z],to]}
   else l=Math.abs(u.x-d.x)<1?[from,to]:[from,[u.x,y],[d.x,y],to]}
  return links[w.link].from===w.up?l:l.reverse()})}
